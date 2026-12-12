// WorkspaceConfigStore：config.yaml 的唯一磁盘交互入口——路径解析、
// read-modify-write 互斥、原子写。对齐 Rust 版 workspace/config.rs：
// 单实例由应用层管理，测试经 NewWorkspaceConfigStoreAt 构造隔离实例；
// WithEnv 返回共享同一份路径的新实例（Rust Arc clone + 新锁语义）。
package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"reins/internal/agents"
	"reins/internal/support"
)

const defaultConfigName = "config.yaml"

// storeInner 是共享本体：clone 语义下多个句柄指向同一份锁与路径。
type storeInner struct {
	appDir     string
	configPath string
	// env：路径解析用的环境视图（工具目录重定向 + HOME）。生产在应用层读
	// 进程环境；测试用 WithEnv 注入，不依赖进程环境。
	env  *support.Environment
	lock sync.Mutex
}

// WorkspaceConfigStore 是 storeInner 的共享句柄（Rust Arc<StoreInner>）。
type WorkspaceConfigStore struct {
	inner *storeInner
}

// NewWorkspaceConfigStoreAt：测试/注入构造。全部内容（config.yaml、git
// cache）都解析在 appDir 下，不触碰真实用户目录。
func NewWorkspaceConfigStoreAt(appDir string) *WorkspaceConfigStore {
	return &WorkspaceConfigStore{inner: &storeInner{
		appDir:     appDir,
		configPath: filepath.Join(appDir, defaultConfigName),
		env:        &support.Environment{},
	}}
}

// NewWorkspaceConfigStore：生产构造——系统 config dir 下的 reins 目录（目录
// 推导单点在 support.ConfigDirInApp），环境视图读进程环境。
func NewWorkspaceConfigStore() *WorkspaceConfigStore {
	store := NewWorkspaceConfigStoreAt(support.ConfigDirInApp())
	store.inner.env = support.FromEnv(agents.Redirects())
	return store
}

// WithEnv 注入路径解析环境（测试夹具：home 指向临时目录 + 重定向变量）。
// 与 Rust with_env 一致：新实例、新锁，路径共享。
func (s *WorkspaceConfigStore) WithEnv(env *support.Environment) *WorkspaceConfigStore {
	return &WorkspaceConfigStore{inner: &storeInner{
		appDir:     s.inner.appDir,
		configPath: s.inner.configPath,
		env:        env,
	}}
}

// Env 返回路径解析环境视图。
func (s *WorkspaceConfigStore) Env() *support.Environment { return s.inner.env }

// ConfigPath 返回 config.yaml 的绝对路径。
func (s *WorkspaceConfigStore) ConfigPath() string { return s.inner.configPath }

// GitCacheRoot：git 缓存根（app_dir/git）。
func (s *WorkspaceConfigStore) GitCacheRoot() string {
	return filepath.Join(s.inner.appDir, "git")
}

// GitCacheDirForRepo 按 owner/repo 分目录。缓存身份在 import/sync/delete
// 之间必须稳定，所以坏 repo 串直接报错而不是悄悄落到别处。
func (s *WorkspaceConfigStore) GitCacheDirForRepo(repo string) (string, error) {
	owner, name, ok := parseGitOwnerRepo(repo)
	if !ok {
		return "", fmt.Errorf("无法解析 git 仓库 owner/repo：%s", repo)
	}
	return filepath.Join(s.GitCacheRoot(), owner, name), nil
}

// ReadRaw 读 config.yaml 原文；文件不存在是明确错误。
func (s *WorkspaceConfigStore) ReadRaw() (string, error) {
	configPath := s.ConfigPath()
	if _, err := os.Stat(configPath); err == nil {
		content, err := os.ReadFile(configPath)
		if err != nil {
			return "", fmt.Errorf("Failed to read config file %s: %w", configPath, err)
		}
		return string(content), nil
	}
	return "", fmt.Errorf("配置文件不存在：%s", configPath)
}

// Parse 用 store 自带的环境解析配置：配置里写死的绝对路径与清单派生的
// 默认值必须落在同一个 home 口径上。严格解析：有问题条目就整份拒绝（盘面
// 操作的入口；配置视图、巡检与删除走 openConfigDocument）。
func (s *WorkspaceConfigStore) Parse() (*ResolvedManagerConfig, error) {
	rawContent, err := s.ReadRaw()
	if err != nil {
		return nil, err
	}
	return parseManagerConfig(rawContent, s.ConfigPath(), s.inner.env)
}

// LoadDocument 读给前端的配置文档；首次启动落默认模板，让用户有东西可编辑。
// 两条路径产出的都是「存在」的文档：文件缺失时先落模板再解析，不存在
// 「缺失文档」的分支。
func (s *WorkspaceConfigStore) LoadDocument() (*WorkspaceConfigDocument, error) {
	configPath := s.ConfigPath()
	rawContent := ""
	if _, err := os.Stat(configPath); err == nil {
		content, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("Failed to read config file %s: %w", configPath, err)
		}
		rawContent = string(content)
	} else {
		rawContent = DefaultConfigTemplate()
		if err := support.WriteAtomic(configPath, rawContent); err != nil {
			return nil, err
		}
	}

	return documentFromContent(s, configPath, rawContent), nil
}

// Locked 把整段 read-modify-write 串行在 store 锁内，并发命令才不会互相
// 覆盖写入。交给 body 的 ConfigLock 是持锁期间写配置文件的唯一合法通道。
// body 返回的错误原样透传；没有 Rust 的锁中毒问题（Go 无此概念）。
func (s *WorkspaceConfigStore) Locked(body func(lock *ConfigLock) error) error {
	s.inner.lock.Lock()
	defer s.inner.lock.Unlock()
	return body(&ConfigLock{store: s})
}

// ConfigLock：锁作用域内的读写句柄。它只负责打开文档；读到的内容、变更与
// 提交都在文档上。
type ConfigLock struct {
	store *WorkspaceConfigStore
}

// ConfigPath 返回 config.yaml 路径（持锁期间）。
func (l *ConfigLock) ConfigPath() string { return l.store.ConfigPath() }

// Env 返回路径解析环境（持锁期间）。
func (l *ConfigLock) Env() *support.Environment { return l.store.Env() }

// Document 读并打开 config.yaml 文档（持锁期间）。
func (l *ConfigLock) Document() (*configDocument, error) {
	rawContent, err := l.store.ReadRaw()
	if err != nil {
		return nil, err
	}
	document, err := openConfigDocument(rawContent, l.ConfigPath(), l.Env())
	if err != nil {
		return nil, err
	}
	document.lock = l
	return document, nil
}

// configDocument：一次读取得到的 config.yaml 文档。raw 与解析形态出自同一份
// 原文，不存在两支镜头各自读、各自解析后再对齐的问题。变更只改 raw，经
// Commit 落盘；解析形态按条目各自成立，解析不了的条目记在 problems（决策
// 记录 2026-12-12-config-entry-problems.md）。
type configDocument struct {
	// lock 只在 store 锁内打开时有值；提交经它落盘。
	lock     *ConfigLock
	raw      *RawManagerConfig
	config   *ResolvedManagerConfig
	problems []ConfigProblem
}

// openConfigDocument：读出的 config.yaml 原文 → 文档。只有 YAML 读不出来才
// 报错——那时没有可逐条判断的文档。
func openConfigDocument(
	rawContent string,
	configPath string,
	env *support.Environment,
) (*configDocument, error) {
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(rawContent, &raw); err != nil {
		// Rust anyhow 的顶层 context 是「YAML 解析失败：路径」；Go 版把根因
		// 一并带上（同一条错误链，信息只增不减）。
		return nil, fmt.Errorf("YAML 解析失败：%s：%v", configPath, err)
	}
	config, problems := resolveManagerConfig(&raw, configPath, env)
	return &configDocument{
		raw:      &raw,
		config:   config,
		problems: problems,
	}, nil
}

// Raw：raw 文档。变更只改它，不直接落盘。
func (d *configDocument) Raw() *RawManagerConfig { return d.raw }

// Config：解析形态，只含解析得了的条目。盘面清理用它：清不到的路径正是
// 问题条目，已作为问题列在界面上。
func (d *configDocument) Config() *ResolvedManagerConfig { return d.config }

// Problems：解析不了的问题条目，按解析顺序排列。
func (d *configDocument) Problems() []ConfigProblem { return d.problems }

// Problem：某一条目解析不了的原因；它解析得了时返回 nil。
func (d *configDocument) Problem(kind ConfigEntryKind, id string) *ConfigProblem {
	for i := range d.problems {
		if d.problems[i].Kind == kind && d.problems[i].ID == id {
			return &d.problems[i]
		}
	}
	return nil
}

// StrictConfig：盘面操作的入口。有任何问题条目就整份拒绝，报第一条：带着
// 没解析出来的条目去动盘面，只会把问题藏起来。
func (d *configDocument) StrictConfig() (*ResolvedManagerConfig, error) {
	if len(d.problems) > 0 {
		return nil, errors.New(d.problems[0].Message)
	}
	return d.config, nil
}

// Commit 把 raw 文档原子落盘。
func (d *configDocument) Commit() error {
	serialized, err := marshalRawManagerConfig(d.raw)
	if err != nil {
		return err
	}
	configPath := d.lock.ConfigPath()
	if err := support.WriteAtomic(configPath, serialized); err != nil {
		return fmt.Errorf("Failed to write config file %s: %w", configPath, err)
	}
	return nil
}

// marshalRawManagerConfig：先归一 nil 集合（否则落盘成 null 而不是
// {} / []），再以 serde_yaml 的 2 空格缩进序列化。
func marshalRawManagerConfig(config *RawManagerConfig) (string, error) {
	normalized := normalizeRawManagerConfig(config)
	var builder strings.Builder
	encoder := yaml.NewEncoder(&builder)
	// serde_yaml 缺省缩进 2 空格；yaml.v3 缺省 4，显式对齐落盘形态。
	encoder.SetIndent(2)
	if err := encoder.Encode(normalized); err != nil {
		return "", err
	}
	if err := encoder.Close(); err != nil {
		return "", err
	}
	return builder.String(), nil
}
