// workspace_config_test.go：config.yaml 存储层测试（对齐 tests/workspace_config.rs）：
// 删除来源的单/批语义与回滚、target CRUD 的派生与保留规则、并发写互斥、
// 原子写、首启模板落盘。
package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"reins/internal/agents"
	"reins/internal/support"
	"reins/internal/testsupport"
)

// storeWithLocalSources：带若干 local 来源的隔离 store。local 来源让测试不碰
// 网络与真实 git 缓存目录。
func storeWithLocalSources(t *testing.T, root string, sourceIDs ...string) *WorkspaceConfigStore {
	t.Helper()
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	var sources strings.Builder
	for _, id := range sourceIDs {
		fmt.Fprintf(&sources, "  - id: %s\n    type: local\n    root_path: %s\n",
			id, filepath.Join(root, "sources", id))
	}
	writeFileT(t, store.ConfigPath(), fmt.Sprintf("skill_sources:\n%s", sources.String()))
	if err := os.MkdirAll(filepath.Join(root, "sources"), 0o777); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	return store
}

func readConfigSources(t *testing.T, store *WorkspaceConfigStore) []string {
	t.Helper()
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	ids := make([]string, 0, len(raw.SkillSources))
	for _, source := range raw.SkillSources {
		ids = append(ids, source.ID)
	}
	return ids
}

func TestConfigViewPreservesSkillSourceCreationOrder(t *testing.T) {
	root := testsupport.TestDir(t, "config-source-order")
	store := storeWithLocalSources(t, root, "source-z", "source-a")

	state, err := WorkspaceStateInner(store)
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	if state.Document == nil || state.Document.Config == nil {
		t.Fatal("state carries document")
	}
	ids := make([]string, 0, len(state.Document.Config.SkillSources))
	for _, source := range state.Document.Config.SkillSources {
		ids = append(ids, source.ID)
	}
	if !equalStrings(ids, []string{"source-z", "source-a"}) {
		t.Fatalf("来源应按创建顺序而非 id 字节序：%v", ids)
	}
}

func TestDeleteSkillSourceInnerRemovesEntryFromConfigFile(t *testing.T) {
	_, root := newTestStore(t, "config-delete-single")
	store := storeWithLocalSources(t, root, "source-a", "source-b")

	state, err := DeleteSkillSourceInner(store, "source-a")
	if err != nil {
		t.Fatalf("delete: %v", err)
	}

	if got := readConfigSources(t, store); !equalStrings(got, []string{"source-b"}) {
		t.Fatalf("sources：%v", got)
	}
	if state.Document == nil || state.Document.Config == nil {
		t.Fatal("state carries document")
	}
	if len(state.Document.Config.SkillSources) != 1 {
		t.Fatalf("config view sources：%d", len(state.Document.Config.SkillSources))
	}
	if strings.Contains(readFileT(t, store.ConfigPath()), "source-a") {
		t.Fatal("deleted id must be gone from the file on disk")
	}
}

func TestDeleteSkillSourceInnerRejectsUnknownID(t *testing.T) {
	_, root := newTestStore(t, "config-delete-unknown")
	store := storeWithLocalSources(t, root, "source-a")

	_, err := DeleteSkillSourceInner(store, "ghost")
	if err == nil {
		t.Fatal("unknown source id must fail")
	}
	if !strings.Contains(err.Error(), "未找到来源：ghost") {
		t.Fatalf("error message must stay stable, got: %v", err)
	}
	if got := readConfigSources(t, store); !equalStrings(got, []string{"source-a"}) {
		t.Fatalf("failed delete must not touch the file：%v", got)
	}
}

func TestDeleteSkillSourcesInnerBatchRemovesAllInOneWrite(t *testing.T) {
	_, root := newTestStore(t, "config-delete-batch")
	store := storeWithLocalSources(t, root, "a", "b", "c")

	if err := DeleteSkillSourcesInner(store, []string{"a", "c"}); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if got := readConfigSources(t, store); !equalStrings(got, []string{"b"}) {
		t.Fatalf("sources：%v", got)
	}
}

func TestDeleteSkillSourcesInnerRequiresKnownIDs(t *testing.T) {
	_, root := newTestStore(t, "config-delete-batch-unknown")
	store := storeWithLocalSources(t, root, "a")

	if err := DeleteSkillSourcesInner(store, []string{"a", "ghost"}); err == nil {
		t.Fatal("batch with unknown id must fail")
	}

	if got := readConfigSources(t, store); !equalStrings(got, []string{"a"}) {
		t.Fatalf("single write-at-end means a failing batch is rolled back：%v", got)
	}
}

func TestDeleteSkillSourcesInnerRejectsEmptyInput(t *testing.T) {
	_, root := newTestStore(t, "config-delete-empty")
	store := storeWithLocalSources(t, root, "a")

	err := DeleteSkillSourcesInner(store, nil)
	if err == nil {
		t.Fatal("empty batch must fail")
	}
	if !strings.Contains(err.Error(), "source_ids 不能为空") {
		t.Fatalf("error：%v", err)
	}
}

func TestCreateSkillPathInnerWritesEntryToConfig(t *testing.T) {
	_, root := newTestStore(t, "config-create-skill-path")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), "skill_paths: {}\nmcp_paths: {}\nskill_sources: []\nmcps: []\n")

	result, err := CreateSkillPathInner(store, RawSkillPathInput{
		Name: "codex",
		Dir:  filepath.Join(root, "codex-skills"),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if result.PathID != "codex" {
		t.Fatalf("path_id：%s", result.PathID)
	}
	if want := []string{store.ConfigPath()}; !equalStrings(result.UpdatedPaths, want) {
		t.Fatalf("updated_paths：%v", result.UpdatedPaths)
	}

	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	path, ok := raw.SkillPaths["codex"]
	if !ok {
		t.Fatal("codex skill path exists")
	}
	if !strings.Contains(path.Dir, "codex-skills") {
		t.Fatalf("dir：%s", path.Dir)
	}
}

func TestCreateSkillPathInnerRejectsBlankDirAndDuplicateName(t *testing.T) {
	_, root := newTestStore(t, "config-create-skill-path-invalid")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), "skill_paths:\n  codex:\n    dir: codex/skills\nskill_sources: []\nmcps: []\n")

	if _, err := CreateSkillPathInner(store, RawSkillPathInput{Name: "codex", Dir: "another"}); err == nil {
		t.Fatal("重复条目名必须报错")
	}
	if _, err := CreateSkillPathInner(store, RawSkillPathInput{Name: "other", Dir: "  "}); err == nil {
		t.Fatal("空目录必须报错")
	}
	if _, err := CreateSkillPathInner(store, RawSkillPathInput{Name: "  ", Dir: "x"}); err == nil {
		t.Fatal("空条目名必须报错")
	}
}

// 预设名字的 MCP 路径：prefix 省略时按名字回落内置 defaults，落盘后
// config_path + config_prefix 配套。
func TestCreateMcpPathInnerDerivesPrefixFromDefaults(t *testing.T) {
	_, root := newTestStore(t, "config-create-mcp-path-defaults")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), "skill_paths: {}\nmcp_paths: {}\nskill_sources: []\nmcps: []\n")

	if _, err := CreateMcpPathInner(store, RawMcpPathInput{
		Name:       "codex",
		ConfigPath: "~/.codex/config.toml",
	}); err != nil {
		t.Fatalf("create: %v", err)
	}

	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	path := raw.McpPaths["codex"]
	if path == nil || path.ConfigPrefix == nil || *path.ConfigPrefix != "mcp_servers" {
		t.Fatalf("codex prefix 应为 mcp_servers：%+v", path)
	}
	if path == nil || path.ConfigType == nil || *path.ConfigType != agents.McpConfigCommon {
		t.Fatalf("codex config_type 应为 common：%+v", path)
	}
}

// 自定义名字的 MCP 路径：config_type 由创建时显式给定；prefix_required 的
// 格式缺 prefix 报错，dsh/hermes 这类按结构定位的格式允许空 prefix。
func TestCreateMcpPathInnerPrefixRulesFollowWriterContract(t *testing.T) {
	_, root := newTestStore(t, "config-create-mcp-path-prefix")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), "skill_paths: {}\nmcp_paths: {}\nskill_sources: []\nmcps: []\n")

	if _, err := CreateMcpPathInner(store, RawMcpPathInput{
		Name:       "my-gateway",
		ConfigPath: "gateway/config.json",
		ConfigType: "common",
	}); err == nil {
		t.Fatal("common 格式缺 prefix 必须报错")
	}

	if _, err := CreateMcpPathInner(store, RawMcpPathInput{
		Name:         "my-gateway",
		ConfigPath:   "gateway/config.json",
		ConfigType:   "common",
		ConfigPrefix: "mcpServers",
	}); err != nil {
		t.Fatalf("create common with prefix: %v", err)
	}

	// hermes 已并入 common（YAML 载体由扩展名决定）：空 prefix 同样报错。
	if _, err := CreateMcpPathInner(store, RawMcpPathInput{
		Name:       "my-hermes",
		ConfigPath: "hermes/config.yaml",
		ConfigType: "common",
	}); err == nil {
		t.Fatal("common 载体的空 prefix 必须报错")
	}

	if _, err := CreateMcpPathInner(store, RawMcpPathInput{
		Name:       "missing-type",
		ConfigPath: "x.json",
		ConfigType: "nope",
	}); err == nil {
		t.Fatal("未知 config_type 必须报错")
	}
}

// update 保留存量 config_type：格式知识是创建时选定的，更新不换格式。
func TestUpdateMcpPathInnerPreservesStoredConfigType(t *testing.T) {
	_, root := newTestStore(t, "config-update-mcp-path-keeps-type")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), `mcp_paths:
  custom-dsh:
    config_path: custom/patch.yml
    config_type: dsh
skill_sources: []
mcps: []
`)

	if _, err := UpdateMcpPathInner(store, "custom-dsh", RawMcpPathInput{
		Name:       "custom-dsh-2",
		ConfigPath: "custom/patch-v2.yml",
	}); err != nil {
		t.Fatalf("update: %v", err)
	}

	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	path, ok := raw.McpPaths["custom-dsh-2"]
	if !ok {
		t.Fatal("custom-dsh-2 exists")
	}
	if path.ConfigType == nil || *path.ConfigType != agents.McpConfigDsh {
		t.Fatalf("存量 config_type 必须原样保留：%+v", path.ConfigType)
	}
}

func TestUpdateSkillPathInnerRenamesEntry(t *testing.T) {
	_, root := newTestStore(t, "config-update-skill-path")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), "skill_paths:\n  old-name:\n    dir: old/skills\nskill_sources: []\nmcps: []\n")

	result, err := UpdateSkillPathInner(store, "old-name", RawSkillPathInput{
		Name: "new-name",
		Dir:  "new/skills",
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if result.PathID != "new-name" {
		t.Fatalf("path_id：%s", result.PathID)
	}

	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if _, ok := raw.SkillPaths["new-name"]; !ok {
		t.Fatal("new-name exists")
	}
	if _, ok := raw.SkillPaths["old-name"]; ok {
		t.Fatal("old-name 应已改名")
	}
}

// 删除技能路径只移除登记：指向受管技能源的目录链接与用户自己的目录都
// 原样保留（决策记录 2026-12-11-skill-path-delete-keeps-content.md）。
func TestDeleteSkillPathInnerKeepsManagedLinksAndForeignContent(t *testing.T) {
	_, root := newTestStore(t, "config-delete-skill-path")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_paths:
  mine:
    dir: %s
skill_sources:
  - id: src
    type: local
    root_path: %s
`, filepath.Join(root, "mine", "skills"), filepath.Join(root, "source")))
	writeTestSkill(t, filepath.Join(root, "source"), "alpha")
	if err := os.MkdirAll(filepath.Join(root, "mine", "skills", "user-skill"), 0o777); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	linkDestination := filepath.Join(root, "mine", "skills", "alpha")
	mustSymlink(t, filepath.Join(root, "source", "alpha"), linkDestination)

	if _, err := DeleteSkillPathInner(store, "mine"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(raw.SkillPaths) != 0 {
		t.Fatalf("条目应已删除：%+v", raw.SkillPaths)
	}
	// Lstat 而非 Stat：断言的是链接本身还在，不依赖链接目标是否可解析。
	if _, err := os.Lstat(linkDestination); err != nil {
		t.Fatalf("受管链接应原样保留：%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "mine", "skills", "user-skill")); err != nil {
		t.Fatalf("用户目录应原样保留：%v", err)
	}

	// 再删除一次：不存在的条目报稳定错误。
	if _, err := DeleteSkillPathInner(store, "mine"); err == nil ||
		!strings.Contains(err.Error(), "技能路径不存在：mine") {
		t.Fatalf("error：%v", err)
	}
}

func TestConcurrentMutationsDoNotLoseUpdates(t *testing.T) {
	_, root := newTestStore(t, "config-concurrent")
	store := storeWithLocalSources(t, root)

	// Mimic two overlapping run_blocking commands: each does its own full
	// read-modify-write, so without the store lock one write would clobber
	// the other.
	var wg sync.WaitGroup
	wg.Add(2)
	for _, id := range []string{"left", "right"} {
		go func(id string) {
			defer wg.Done()
			err := store.Locked(func(lock *ConfigLock) error {
				document, err := lock.Document()
				if err != nil {
					return err
				}
				document.Raw().SkillSources = append(document.Raw().SkillSources, &RawSkillSourceConfig{
					ID: id,
					Source: RawSkillSourceDefinition{
						Type:                rawSourceKindLocal,
						RootPath:            "/tmp/" + id,
						Description:         nil,
						IncludeNamePatterns: []string{},
						IncludePathPatterns: []string{},
					},
				})
				return document.Commit()
			})
			if err != nil {
				t.Errorf("locked(%s): %v", id, err)
			}
		}(id)
	}
	wg.Wait()

	sources := readConfigSources(t, store)
	hasLeft, hasRight := false, false
	for _, id := range sources {
		switch id {
		case "left":
			hasLeft = true
		case "right":
			hasRight = true
		}
	}
	if !hasLeft || !hasRight {
		t.Fatalf("both mutations must survive, got: %v", sources)
	}
}

func TestWriteAtomicLeavesNoTempFilesAndFullContent(t *testing.T) {
	root := testsupport.TestDir(t, "config-atomic")
	target := filepath.Join(root, "agent-config.json")

	if err := support.WriteAtomic(target, "{\n  \"first\": 1\n}\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := support.WriteAtomic(target, "{\n  \"first\": 1,\n  \"second\": 2\n}\n"); err != nil {
		t.Fatalf("write: %v", err)
	}

	if got := readFileT(t, target); got != "{\n  \"first\": 1,\n  \"second\": 2\n}\n" {
		t.Fatalf("second write must fully replace the first：%q", got)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	var leftovers []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".tmp") {
			leftovers = append(leftovers, entry.Name())
		}
	}
	if len(leftovers) != 0 {
		t.Fatalf("temp files must be gone: %v", leftovers)
	}
}

func TestFirstLoadBootstrapsTemplateThatParses(t *testing.T) {
	store, _ := newTestStore(t, "config-bootstrap")

	if _, err := os.Stat(store.ConfigPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("初始不应有 config.yaml：%v", err)
	}
	document, err := store.LoadDocument()
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if _, err := os.Stat(store.ConfigPath()); err != nil {
		t.Fatalf("template must be written on first load：%v", err)
	}
	// First load bootstraps the template and reports exists=true so callers
	// can parse it immediately — no need for a second load to surface config.
	if !document.Exists {
		t.Fatal("document.exists")
	}
	if !document.Validation.Valid {
		t.Fatalf("bootstrapped template must parse：%+v", document.Validation)
	}
	// 新装空开始：模板不预置任何条目（决策记录第 4 条）。
	if document.Config == nil || len(document.Config.SkillPaths) != 0 || len(document.Config.McpPaths) != 0 {
		t.Fatalf("template must start empty：%+v", document.Config)
	}

	again, err := store.LoadDocument()
	if err != nil {
		t.Fatalf("load again: %v", err)
	}
	if again.RawContent != document.RawContent {
		t.Fatal("二次读取内容应一致")
	}
	if !again.Exists || !again.Validation.Valid {
		t.Fatalf("二次读取应有效：%+v", again.Validation)
	}
	if again.Config == nil || len(again.Config.SkillPaths) != 0 || len(again.Config.McpPaths) != 0 {
		t.Fatalf("二次读取应保持空开始：%+v", again.Config)
	}
}

// 生产构造落点守卫：config.yaml 的 reins 段是存储契约（同
// TestProviderConfigStoreProductionLayout 的说明）。
func TestWorkspaceConfigStoreProductionLayout(t *testing.T) {
	home := t.TempDir()
	testsupport.SetHome(t, home)

	store := NewWorkspaceConfigStore()
	switch runtime.GOOS {
	case "windows":
		if !strings.HasSuffix(store.ConfigPath(), filepath.Join("reins", "config.yaml")) {
			t.Fatalf("ConfigPath() = %q, want suffix ...reins/config.yaml", store.ConfigPath())
		}
	default:
		want := filepath.Join(home, ".config", "reins", "config.yaml")
		if runtime.GOOS == "darwin" {
			want = filepath.Join(home, "Library", "Application Support", "reins", "config.yaml")
		}
		if store.ConfigPath() != want {
			t.Fatalf("ConfigPath() = %q, want %q", store.ConfigPath(), want)
		}
	}
}

// 绑定工具的技能路径：名称取自项目根目录文件夹名，落盘 agent，整条不可
// 修改；未绑定工具的旧条目保持手填名称、可自由编辑；重名判定带上工具，同
// 一目录不同工具可并存，同一工具内目录唯一。
func TestSkillPathAgentBindingLocksFolderName(t *testing.T) {
	_, root := newTestStore(t, "skill-path-agent-binding")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), `skill_paths:
  legacy:
    dir: legacy/skills
skill_sources: []
mcps: []
`)

	projectSkillDir := filepath.Join(root, "code", "my-app", ".claude", "skills")
	result, err := CreateSkillPathInner(store, RawSkillPathInput{
		Name:  "忽略的名字",
		Dir:   projectSkillDir,
		Agent: "claude",
	})
	if err != nil {
		t.Fatalf("create bound skill path: %v", err)
	}
	if result.PathID != "my-app" {
		t.Fatalf("绑定工具的路径名应取项目文件夹名：%s", result.PathID)
	}
	// 绑定工具的路径整条不可修改。
	if _, err := UpdateSkillPathInner(store, "my-app", RawSkillPathInput{Name: "renamed", Dir: projectSkillDir}); err == nil ||
		!strings.Contains(err.Error(), "不可修改") {
		t.Fatalf("绑定工具的路径应拒绝修改：%v", err)
	}
	// 同一项目目录、不同工具允许添加；存储键附加工具后缀避免冲突。
	codexDir := filepath.Join(root, "code", "my-app", ".agents", "skills")
	codexResult, err := CreateSkillPathInner(store, RawSkillPathInput{Dir: codexDir, Agent: "codex"})
	if err != nil {
		t.Fatalf("同一项目不同工具应允许添加：%v", err)
	}
	if codexResult.PathID != "my-app · codex" {
		t.Fatalf("同名不同工具的存储键应附加工具后缀：%s", codexResult.PathID)
	}
	// 同一工具内同一目录重复登记拒绝。
	if _, err := CreateSkillPathInner(store, RawSkillPathInput{Dir: projectSkillDir, Agent: "claude"}); err == nil {
		t.Fatal("同一工具内重复添加同一目录应报错")
	}
	// 同一工具内同名（同目录文件夹名）不同目录也拒绝。
	otherProjectSameName := filepath.Join(root, "other", "my-app", ".claude", "skills")
	if _, err := CreateSkillPathInner(store, RawSkillPathInput{Dir: otherProjectSameName, Agent: "claude"}); err == nil {
		t.Fatal("同一工具内同名路径应报错")
	}

	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	entry := findRawSkillPathByAgent(raw.SkillPaths, "claude")
	if entry == nil || entry.Dir != projectSkillDir {
		t.Fatalf("绑定工具应落盘 agent：%+v", entry)
	}
	if legacy := raw.SkillPaths["legacy"]; legacy == nil || legacy.Agent != "" {
		t.Fatalf("存量未绑定条目不应被绑定：%+v", legacy)
	}
	// 未绑定工具可自由命名、可编辑。
	if _, err := CreateSkillPathInner(store, RawSkillPathInput{Name: "custom", Dir: filepath.Join(root, "custom-skills")}); err != nil {
		t.Fatalf("create unbound: %v", err)
	}
	if _, err := UpdateSkillPathInner(store, "custom", RawSkillPathInput{Name: "custom2", Dir: filepath.Join(root, "custom-skills-2")}); err != nil {
		t.Fatalf("update unbound: %v", err)
	}
	// 匹配不到项目布局后缀时报错，而不是悄悄用其他名字。
	if _, err := CreateSkillPathInner(store, RawSkillPathInput{Name: "x", Dir: "/tmp/no-project-layout", Agent: "claude"}); err == nil {
		t.Fatal("没有项目布局后缀的绑定路径应报错")
	}
	// 没有项目布局的工具不能绑定创建。
	if _, err := CreateSkillPathInner(store, RawSkillPathInput{Name: "x", Dir: "/tmp/hermes", Agent: "hermes"}); err == nil {
		t.Fatal("没有项目布局的工具不应允许绑定")
	}
}

func findRawSkillPathByAgent(paths map[string]*RawSkillPathConfig, agent string) *RawSkillPathConfig {
	for _, path := range paths {
		if path != nil && path.Agent == agent {
			return path
		}
	}
	return nil
}

func findRawMcpPathByAgent(paths map[string]*RawMcpPathConfig, agent string) *RawMcpPathConfig {
	for _, path := range paths {
		if path != nil && path.Agent == agent {
			return path
		}
	}
	return nil
}

// 绑定工具的 MCP 路径同样按项目根目录文件夹名命名并落盘 agent，整条不可
// 修改；重复判定带上工具：(名称, 工具) 唯一且同工具内配置文件唯一。
func TestMcpPathAgentBindingLocksFolderName(t *testing.T) {
	_, root := newTestStore(t, "mcp-path-agent-binding")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), "skill_paths: {}\nmcp_paths: {}\nskill_sources: []\nmcps: []\n")

	configPath := filepath.Join(root, "code", "my-app", ".mcp.json")
	result, err := CreateMcpPathInner(store, RawMcpPathInput{
		Name:         "ignored",
		ConfigPath:   configPath,
		ConfigType:   "common",
		ConfigPrefix: "mcpServers",
		Agent:        "claude",
	})
	if err != nil {
		t.Fatalf("create bound mcp path: %v", err)
	}
	if result.PathID != "my-app" {
		t.Fatalf("绑定工具的 MCP 路径名应取项目文件夹名：%s", result.PathID)
	}
	if _, err := UpdateMcpPathInner(store, "my-app", RawMcpPathInput{
		Name:         "renamed",
		ConfigPath:   configPath,
		ConfigPrefix: "mcpServers",
	}); err == nil || !strings.Contains(err.Error(), "不可修改") {
		t.Fatalf("绑定工具的 MCP 路径应拒绝修改：%v", err)
	}
	// 同一项目不同工具可添加各自配置文件。
	codexConfig := filepath.Join(root, "code", "my-app", ".codex", "config.toml")
	if _, err := CreateMcpPathInner(store, RawMcpPathInput{
		ConfigPath:   codexConfig,
		ConfigType:   "common",
		ConfigPrefix: "mcp_servers",
		Agent:        "codex",
	}); err != nil {
		t.Fatalf("同一项目不同工具应允许添加：%v", err)
	}
	// 同一工具下同一配置文件重复添加拒绝。
	if _, err := CreateMcpPathInner(store, RawMcpPathInput{
		ConfigPath:   configPath,
		ConfigType:   "common",
		ConfigPrefix: "mcpServers",
		Agent:        "claude",
	}); err == nil {
		t.Fatal("同一工具内重复添加同一配置文件应报错")
	}
	// 同一工具下同名（同目录文件夹名）不同配置也拒绝。
	if _, err := CreateMcpPathInner(store, RawMcpPathInput{
		ConfigPath:   filepath.Join(root, "other", "my-app", ".mcp.json"),
		ConfigType:   "common",
		ConfigPrefix: "mcpServers",
		Agent:        "claude",
	}); err == nil {
		t.Fatal("同一工具内同名 MCP 路径应报错")
	}
	// 未绑定工具的自定义 MCP 路径可自由命名、可编辑。
	if _, err := CreateMcpPathInner(store, RawMcpPathInput{
		Name:         "custom",
		ConfigPath:   filepath.Join(root, "custom.json"),
		ConfigType:   "common",
		ConfigPrefix: "mcpServers",
	}); err != nil {
		t.Fatalf("create unbound mcp path: %v", err)
	}
	if _, err := UpdateMcpPathInner(store, "custom", RawMcpPathInput{
		Name:         "custom2",
		ConfigPath:   filepath.Join(root, "custom.json"),
		ConfigPrefix: "mcpServers",
	}); err != nil {
		t.Fatalf("update unbound mcp path: %v", err)
	}

	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	entry := findRawMcpPathByAgent(raw.McpPaths, "claude")
	if entry == nil || entry.ConfigPath == nil || *entry.ConfigPath != configPath {
		t.Fatalf("MCP 路径绑定应落盘 agent：%+v", entry)
	}
}

// 同一路径（同一项目/目录）被不同工具各登记一条时，存储键唯一但展示名
// 同为项目文件夹名；同名不同工具的重复判定互不干扰。
func TestPathDuplicateRulesIncludeAgent(t *testing.T) {
	_, root := newTestStore(t, "path-duplicate-agent")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), "skill_paths: {}\nmcp_paths: {}\nskill_sources: []\nmcps: []\n")

	// 同一目录（同一文件夹名 my-app）分别绑定 claude 与 codex。
	claudeDir := filepath.Join(root, "proj", "my-app", ".claude", "skills")
	codexDir := filepath.Join(root, "proj", "my-app", ".agents", "skills")
	r1, err := CreateSkillPathInner(store, RawSkillPathInput{Dir: claudeDir, Agent: "claude"})
	if err != nil {
		t.Fatalf("claude bound: %v", err)
	}
	r2, err := CreateSkillPathInner(store, RawSkillPathInput{Dir: codexDir, Agent: "codex"})
	if err != nil {
		t.Fatalf("codex bound: %v", err)
	}
	if r1.PathID == r2.PathID {
		t.Fatalf("不同工具的绑定路径存储键不应相同：%s", r1.PathID)
	}
	config, err := store.Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := config.SkillPaths[r1.PathID].Name; got != "my-app" {
		t.Fatalf("claude 展示名：%q", got)
	}
	if got := config.SkillPaths[r2.PathID].Name; got != "my-app" {
		t.Fatalf("codex 展示名：%q", got)
	}
	// 未绑定自定义路径：名称唯一（不受 agent 影响），目录唯一。
	if _, err := CreateSkillPathInner(store, RawSkillPathInput{Name: "custom", Dir: filepath.Join(root, "x")}); err != nil {
		t.Fatalf("custom: %v", err)
	}
	if _, err := CreateSkillPathInner(store, RawSkillPathInput{Name: "custom", Dir: filepath.Join(root, "y")}); err == nil {
		t.Fatal("未绑定路径同名应报错")
	}
	if _, err := CreateSkillPathInner(store, RawSkillPathInput{Name: "custom-2", Dir: filepath.Join(root, "x")}); err == nil {
		t.Fatal("未绑定路径同一目录应报错")
	}
}

// 未绑定条目与已有绑定条目同名时允许并存：未绑定条目使用带后缀的存储键，
// 不覆盖既有条目；编辑该未绑定条目且展示名不变时保留原存储键。
func TestUnboundPathWithBoundNameGetsUniqueStorageKey(t *testing.T) {
	_, root := newTestStore(t, "path-unbound-key-collision")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), "skill_paths: {}\nmcp_paths: {}\nskill_sources: []\nmcps: []\n")

	boundDir := filepath.Join(root, "proj", "my-app", ".claude", "skills")
	bound, err := CreateSkillPathInner(store, RawSkillPathInput{Dir: boundDir, Agent: "claude"})
	if err != nil {
		t.Fatalf("create bound skill path: %v", err)
	}
	if bound.PathID != "my-app" {
		t.Fatalf("bound key = %s", bound.PathID)
	}
	unboundDir := filepath.Join(root, "elsewhere", "my-app")
	unbound, err := CreateSkillPathInner(store, RawSkillPathInput{Name: "my-app", Dir: unboundDir})
	if err != nil {
		t.Fatalf("unbound with same display name should coexist: %v", err)
	}
	if unbound.PathID == bound.PathID || unbound.PathID != "my-app · 未绑定" {
		t.Fatalf("unbound key = %q, want suffixed unique key", unbound.PathID)
	}
	// 编辑未绑定条目（展示名不变）应保留存储键，而不是撞上已绑定的裸键。
	updatedDir := filepath.Join(root, "elsewhere", "my-app-2")
	if _, err := UpdateSkillPathInner(store, unbound.PathID, RawSkillPathInput{Name: "my-app", Dir: updatedDir}); err != nil {
		t.Fatalf("update unbound with same display name: %v", err)
	}
	config, err := store.Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if config.SkillPaths["my-app"] == nil || config.SkillPaths["my-app"].Agent != "claude" {
		t.Fatalf("bound entry must remain untouched: %+v", config.SkillPaths["my-app"])
	}
	if config.SkillPaths[unbound.PathID] == nil || config.SkillPaths[unbound.PathID].Dir != updatedDir {
		t.Fatalf("unbound entry should stay under its suffixed key: %+v", config.SkillPaths)
	}

	boundMcp, err := CreateMcpPathInner(store, RawMcpPathInput{
		ConfigPath: filepath.Join(root, "proj", "my-app", ".mcp.json"),
		ConfigType: "common", ConfigPrefix: "mcpServers", Agent: "claude",
	})
	if err != nil {
		t.Fatalf("create bound mcp path: %v", err)
	}
	if boundMcp.PathID != "my-app" {
		t.Fatalf("bound mcp key = %s", boundMcp.PathID)
	}
	unboundMcp, err := CreateMcpPathInner(store, RawMcpPathInput{
		Name: "my-app", ConfigPath: filepath.Join(root, "elsewhere", "mcp.json"),
		ConfigType: "common", ConfigPrefix: "mcpServers",
	})
	if err != nil {
		t.Fatalf("unbound mcp with same display name should coexist: %v", err)
	}
	if unboundMcp.PathID != "my-app · 未绑定" {
		t.Fatalf("unbound mcp key = %q", unboundMcp.PathID)
	}
	if _, err := UpdateMcpPathInner(store, unboundMcp.PathID, RawMcpPathInput{
		Name: "my-app", ConfigPath: filepath.Join(root, "elsewhere", "mcp-2.json"), ConfigPrefix: "mcpServers",
	}); err != nil {
		t.Fatalf("update unbound mcp with same display name: %v", err)
	}
	rawConfig, err := store.Parse()
	if err != nil {
		t.Fatalf("parse mcp: %v", err)
	}
	if rawConfig.McpPaths["my-app"] == nil || rawConfig.McpPaths["my-app"].Agent != "claude" {
		t.Fatalf("bound mcp entry must remain untouched: %+v", rawConfig.McpPaths["my-app"])
	}
	if rawConfig.McpPaths[unboundMcp.PathID] == nil ||
		rawConfig.McpPaths[unboundMcp.PathID].ConfigPath != filepath.Join(root, "elsewhere", "mcp-2.json") {
		t.Fatalf("unbound mcp entry should stay under its suffixed key: %+v", rawConfig.McpPaths)
	}
}

// 手写配置里带首尾空白的路径条目名按问题条目拒绝，避免 ID 与展示名口径分叉。
func TestPathKeysWithSurroundingWhitespaceBecomeProblems(t *testing.T) {
	_, root := newTestStore(t, "path-key-whitespace")
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = support.FromEnv(agents.Redirects())
	writeFileT(t, store.ConfigPath(), `skill_paths:
  " padded ":
    dir: padded/skills
mcp_paths:
  " padded-mcp ":
    config_path: padded.json
    config_prefix: mcpServers
skill_sources: []
mcps: []
`)
	document, err := store.LoadDocument()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if document.Config == nil || len(document.Config.SkillPaths) != 0 || len(document.Config.McpPaths) != 0 {
		t.Fatalf("whitespace keys must not resolve: %+v", document.Config)
	}
	var sawSkill, sawMcp bool
	for _, problem := range document.Validation.Problems {
		if problem.Kind == ConfigEntrySkillPath && problem.ID == " padded " {
			sawSkill = true
		}
		if problem.Kind == ConfigEntryMcpPath && problem.ID == " padded-mcp " {
			sawMcp = true
		}
	}
	if !sawSkill || !sawMcp {
		t.Fatalf("expected whitespace key problems, got %+v", document.Validation.Problems)
	}
}
