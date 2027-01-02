// providers 业务测试夹具：虚拟 HOME 隔离 + providers.yaml 存储桩，对齐
// Rust 版 tests/providers.rs 的 Isolated。它带 providers 域语义
// （store/env 的组合方式即产品装配方式），不进 internal/testsupport。
package providers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"

	"reins/internal/agents"
	"reins/internal/support"
	"reins/internal/testsupport"
)

// mustNotExist：断言文件不存在（首次写入前不应创建配置文件等）。
func mustNotExist(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("%s 不应存在", path)
	}
}

type isolated struct {
	store   *ProviderConfigStore
	env     *support.Environment
	dataDir string
	homeDir string
}

func newIsolated(t *testing.T) *isolated {
	t.Helper()
	dataDir := testsupport.TestDir(t, "providers-data")
	homeDir := testsupport.TestDir(t, "providers-home")
	testsupport.SetHome(t, homeDir)
	// 既有 DSH 用例默认针对 desktop profile；夹具预置一个已存在 profile
	// 目录（与真实 DSH 初始化后一致），需要验证无 profile 的用例自行清空。
	if err := os.MkdirAll(filepath.Join(homeDir, ".dsh", "profiles", "desktop"), 0o755); err != nil {
		t.Fatalf("seed dsh desktop profile: %v", err)
	}
	return &isolated{
		store:   NewProviderConfigStoreAt(dataDir),
		env:     support.FromEnv(agents.Redirects()),
		dataDir: dataDir,
		homeDir: homeDir,
	}
}

// envWith：在夹具环境上覆盖一个重定向变量（对齐 Rust
// `Environment { claude_config_dir: Some(dir), ..env.clone() }`）。
func envWith(base *support.Environment, name string, value string) *support.Environment {
	return support.NewEnvironment(base.Home, map[string]string{name: value})
}

func (i *isolated) seedProvider(t *testing.T, id string, protocol ProviderProtocol, baseURL string) {
	t.Helper()
	if _, err := i.store.Upsert(providerInput(id, protocol, baseURL)); err != nil {
		t.Fatalf("seed provider %s: %v", id, err)
	}
}

func (i *isolated) seedModel(t *testing.T, providerID string, modelID string) {
	t.Helper()
	i.seedProviderWithModels(t, providerID, ProtocolOpenaiResponses,
		"https://"+providerID+".test/v1", []string{modelID})
}

func (i *isolated) seedProviderWithModels(t *testing.T, id string, protocol ProviderProtocol, baseURL string, models []string) {
	t.Helper()
	input := ProviderUpsertInput{
		ProviderID: id,
		Mode:       WriteModeUpsert,
		Label:      "Label " + id,
		Protocol:   protocol,
		BaseURL:    baseURL,
		APIKey:     "sk-test-secret",
	}
	for _, modelID := range models {
		input.Models = append(input.Models, fullModelInput(modelID))
	}
	if _, err := i.store.Upsert(input); err != nil {
		t.Fatalf("seed provider %s: %v", id, err)
	}
}

// fullModelInput：元数据齐全的模型夹具（窗口 200000 / 输出 64000 / 图像
// 输入 / 推理 + 三档）。
func fullModelInput(modelID string) ProviderModelInput {
	low, medium, high := ReasoningLow, ReasoningMedium, ReasoningHigh
	window := int64(200_000)
	output := int64(64_000)
	images := true
	reasoning := true
	return ProviderModelInput{
		ID:              modelID,
		Label:           "Label " + modelID,
		ContextWindow:   &window,
		MaxOutputTokens: &output,
		SupportsImages:  &images,
		Reasoning:       &reasoning,
		ReasoningLevels: []ReasoningLevel{low, medium, high},
	}
}

// clearKey：走产品同一条写路径：upsert 留空即清除已存 Key。因为 upsert 是
// 整条替换，这里用 providerInput 的单模型夹具重建输入，只适用于 seedModel
// 造出的平台。
func (i *isolated) clearKey(t *testing.T, providerID string) {
	t.Helper()
	providers, err := i.store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	provider, exists := providers[providerID]
	if !exists {
		t.Fatalf("平台应先 seed：%s", providerID)
	}
	input := providerInput(providerID, provider.Protocol, provider.BaseURL)
	input.APIKey = ""
	if _, err := i.store.Upsert(input); err != nil {
		t.Fatalf("clear key: %v", err)
	}
}

func (i *isolated) apply(t *testing.T, providerID string, app ProviderApp, models []string, defaultModel string, level *ReasoningLevel) {
	t.Helper()
	profile := ""
	if app == agentsDsh {
		profile = "desktop"
	}
	i.applyProfile(t, providerID, app, profile, models, defaultModel, level)
}

func (i *isolated) applyProfile(t *testing.T, providerID string, app ProviderApp, profile string, models []string, defaultModel string, level *ReasoningLevel) {
	t.Helper()
	if _, err := applyProviderInner(i.store, i.env, planWithProfile(providerID, app, profile, models, defaultModel, level)); err != nil {
		t.Fatalf("apply %s → %s/%s: %v", providerID, app, profile, err)
	}
}

func (i *isolated) removeFrom(t *testing.T, providerID string, app ProviderApp) error {
	t.Helper()
	profile := ""
	if app == agentsDsh {
		profile = "desktop"
	}
	return i.removeFromProfile(t, providerID, app, profile)
}

func (i *isolated) removeFromProfile(t *testing.T, providerID string, app ProviderApp, profile string) error {
	t.Helper()
	_, err := removeProviderFromAppInner(i.store, i.env, providerID, app, profile)
	return err
}

func (i *isolated) removeExternal(t *testing.T, app ProviderApp, entryKey string) error {
	t.Helper()
	profile := ""
	if app == agentsDsh {
		profile = "desktop"
	}
	return i.removeExternalProfile(t, app, profile, entryKey)
}

func (i *isolated) removeExternalProfile(t *testing.T, app ProviderApp, profile string, entryKey string) error {
	t.Helper()
	_, err := removeExternalEntryInner(i.env, app, profile, entryKey)
	return err
}

func (i *isolated) state(t *testing.T) *ProvidersState {
	t.Helper()
	result, err := providersStateInner(i.store, i.env)
	if err != nil {
		t.Fatalf("providers state: %v", err)
	}
	return result
}

func providerInput(id string, protocol ProviderProtocol, baseURL string) ProviderUpsertInput {
	return ProviderUpsertInput{
		ProviderID: id,
		Mode:       WriteModeUpsert,
		Label:      "Label " + id,
		Protocol:   protocol,
		BaseURL:    baseURL,
		APIKey:     "sk-test-secret",
		Models: []ProviderModelInput{
			{ID: "model-a", Label: "Model A"},
		},
	}
}

func plan(providerID string, app ProviderApp, models []string, defaultModel string, level *ReasoningLevel) *ApplyProviderInput {
	profile := ""
	if app == agents.ProviderDsh {
		profile = "desktop"
	}
	return planWithProfile(providerID, app, profile, models, defaultModel, level)
}

func planWithProfile(providerID string, app ProviderApp, profile string, models []string, defaultModel string, level *ReasoningLevel) *ApplyProviderInput {
	return &ApplyProviderInput{
		ProviderID:            providerID,
		App:                   app,
		Profile:               profile,
		ModelIDs:              models,
		DefaultModelID:        defaultModel,
		DefaultReasoningLevel: level,
	}
}

// ---------------------------------------------------------------------------
// 域内别名：测试正文用短名指代 7 个工具。
// ---------------------------------------------------------------------------

var (
	agentsCodex     = agents.ProviderCodex
	agentsClaude    = agents.ProviderClaude
	agentsOpencode  = agents.ProviderOpencode
	agentsPi        = agents.ProviderPi
	agentsGrokbuild = agents.ProviderGrokbuild
	agentsDsh       = agents.ProviderDsh
	agentsZcode     = agents.ProviderZcode
)

// ---------------------------------------------------------------------------
// 文件与断言小工具
// ---------------------------------------------------------------------------

func mustRead(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取 %s: %v", path, err)
	}
	return string(content)
}

func mustWrite(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("写入 %s: %v", path, err)
	}
}

func mustWriteTOML(t *testing.T, path string, value map[string]any) {
	t.Helper()
	serialized, err := toml.Marshal(value)
	if err != nil {
		t.Fatalf("序列化 TOML: %v", err)
	}
	mustWrite(t, path, string(serialized))
}

// findAppState：按工具键取状态卡片；带 profile 时精确匹配目标，否则取该
// 工具的第一条（供非 DSH 与预置 desktop profile 的旧 DSH 测试使用）。
func findAppState(t *testing.T, state *ProvidersState, app ProviderApp, profile ...string) *ProviderAppState {
	t.Helper()
	for i := range state.Apps {
		if state.Apps[i].App != app {
			continue
		}
		if len(profile) > 0 && state.Apps[i].Profile != profile[0] {
			continue
		}
		return &state.Apps[i]
	}
	t.Fatalf("状态里没有 %s/%v 卡片", app, profile)
	return nil
}

// mustXxxPath：路径解析失败即 Fatal 的测试入口（生产路径的两值形态保留）。
func mustCodexConfigPath(t *testing.T, env *support.Environment) string {
	t.Helper()
	path, err := codexConfigPath(env)
	if err != nil {
		t.Fatalf("codex 配置路径: %v", err)
	}
	return path
}

func mustCodexHome(t *testing.T, env *support.Environment) string {
	t.Helper()
	home, err := codexHomeDir(env)
	if err != nil {
		t.Fatalf("codex home: %v", err)
	}
	return home
}

func mustClaudeSettingsPath(t *testing.T, env *support.Environment) string {
	t.Helper()
	path, err := claudeSettingsPath(env)
	if err != nil {
		t.Fatalf("claude settings 路径: %v", err)
	}
	return path
}

func mustOpencodeCandidatePaths(t *testing.T, env *support.Environment) []string {
	t.Helper()
	paths, err := opencodeCandidatePaths(env)
	if err != nil {
		t.Fatalf("opencode 候选路径: %v", err)
	}
	return paths
}

func mustPiModelsPath(t *testing.T, env *support.Environment) string {
	t.Helper()
	path, err := piModelsPath(env)
	if err != nil {
		t.Fatalf("pi models 路径: %v", err)
	}
	return path
}

func mustPiSettingsPath(t *testing.T, env *support.Environment) string {
	t.Helper()
	path, err := piSettingsPath(env)
	if err != nil {
		t.Fatalf("pi settings 路径: %v", err)
	}
	return path
}

func mustGrokConfigPath(t *testing.T, env *support.Environment) string {
	t.Helper()
	path, err := grokConfigPath(env)
	if err != nil {
		t.Fatalf("grok 配置路径: %v", err)
	}
	return path
}

func mustZcodeProviderConfigPath(t *testing.T, env *support.Environment) string {
	t.Helper()
	path, err := zcodeProviderConfigPath(env)
	if err != nil {
		t.Fatalf("zcode 配置路径: %v", err)
	}
	return path
}

// mustWriteJSON：序列化 JSON 树并落盘（与生产 serializeJSON 同形：排序键）。
func mustWriteJSON(t *testing.T, path string, value map[string]any) {
	t.Helper()
	content, err := serializeJSON(value)
	if err != nil {
		t.Fatalf("序列化 JSON: %v", err)
	}
	mustWrite(t, path, content)
}

// reflectDeepEqual：结构体深比较；指针字段按指向值比较（两份独立构建的
// 状态各自分配指针，格式化比较会因地址不同误判）。
func reflectDeepEqual(a any, b any) bool {
	return reflect.DeepEqual(a, b)
}

// ---------------------------------------------------------------------------
// 结构化读取辅助：测试断言按解析后的树取值，不按文本形态。
// ---------------------------------------------------------------------------

func mustJSON(t *testing.T, text string) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("解析 JSON: %v\n%s", err, text)
	}
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("JSON 顶层不是对象：%s", text)
	}
	return object
}

func mustYAML(t *testing.T, text string) any {
	t.Helper()
	var value any
	if err := yaml.Unmarshal([]byte(text), &value); err != nil {
		t.Fatalf("解析 YAML: %v\n%s", err, text)
	}
	return value
}

func mustTOML(t *testing.T, text string) map[string]any {
	t.Helper()
	var root map[string]any
	if err := toml.Unmarshal([]byte(text), &root); err != nil {
		t.Fatalf("解析 TOML: %v\n%s", err, text)
	}
	return root
}

// jpath：按段取 JSON 树的值；任何一段缺失即 Fatal（路径打错立刻暴露）。
func jpath(t *testing.T, value any, path ...string) any {
	t.Helper()
	current := value
	for index, segment := range path {
		object, ok := current.(map[string]any)
		if !ok {
			t.Fatalf("JSON 路径 %v 在第 %d 段不是对象", path, index)
		}
		next, has := object[segment]
		if !has {
			t.Fatalf("JSON 路径 %v 缺少段 %q", path, segment)
		}
		current = next
	}
	return current
}

// jopt：路径缺失返回 nil 而不 Fatal（断言「字段不存在」时用）。
func jopt(value any, path ...string) any {
	current := value
	for _, segment := range path {
		object, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		next, has := object[segment]
		if !has {
			return nil
		}
		current = next
	}
	return current
}

func jstr(t *testing.T, value any, path ...string) string {
	t.Helper()
	text, ok := jpath(t, value, path...).(string)
	if !ok {
		t.Fatalf("JSON 路径 %v 不是字符串：%#v", path, jpath(t, value, path...))
	}
	return text
}

func jnum(t *testing.T, value any, path ...string) int64 {
	t.Helper()
	number, ok := jpath(t, value, path...).(json.Number)
	if !ok {
		t.Fatalf("JSON 路径 %v 不是数字：%#v", path, jpath(t, value, path...))
	}
	parsed, err := number.Int64()
	if err != nil {
		t.Fatalf("JSON 路径 %v 不是整数：%s", path, number)
	}
	return parsed
}

func jbool(t *testing.T, value any, path ...string) bool {
	t.Helper()
	flag, ok := jpath(t, value, path...).(bool)
	if !ok {
		t.Fatalf("JSON 路径 %v 不是布尔：%#v", path, jpath(t, value, path...))
	}
	return flag
}

// ypath / tpath：YAML / TOML 树的取值（解码产物同形：map + 标量）。
func ypath(t *testing.T, value any, path ...string) any {
	return jpath(t, value, path...)
}

func ystr(t *testing.T, value any, path ...string) string {
	return jstr(t, value, path...)
}

func ynum(t *testing.T, value any, path ...string) int64 {
	t.Helper()
	switch typed := jpath(t, value, path...).(type) {
	case int:
		return int64(typed)
	case int64:
		return typed
	}
	t.Fatalf("YAML 路径 %v 不是整数：%#v", path, jpath(t, value, path...))
	return 0
}

// assertOwnerOnly：敏感文件（dsh 凭据）必须 0600；非 unix 平台 applyMode
// 是 no-op，守卫跳过（对齐 Rust #[cfg(unix)] 断言）。
func assertOwnerOnly(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("credentials 必须是 owner-only，实际 %o", mode)
	}
}

func assertStringSlice(t *testing.T, got []string, expected ...string) {
	t.Helper()
	if len(got) != len(expected) {
		t.Fatalf("应为 %v：%v", expected, got)
	}
	for i := range expected {
		if got[i] != expected[i] {
			t.Fatalf("应为 %v：%v", expected, got)
		}
	}
}
