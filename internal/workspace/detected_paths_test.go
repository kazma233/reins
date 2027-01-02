package workspace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"reins/internal/agents"
	"reins/internal/support"
)

func TestSyncDetectedSkillPathsAddsOnlyExistingGlobalDirs(t *testing.T) {
	store, dir := newTestStore(t, "sync-detected-skill-paths")
	home := filepath.Join(dir, "home")
	grokRoot := filepath.Join(dir, "grok-home")
	if err := os.MkdirAll(grokRoot, 0o777); err != nil {
		t.Fatalf("mkdir grok root: %v", err)
	}
	t.Setenv("GROK_HOME", grokRoot)
	store = store.WithEnv(envOf(t))

	// 磁盘上存在的全局技能目录。
	codexDir := filepath.Join(home, ".agents", "skills")
	claudeDir := filepath.Join(home, ".claude", "skills")
	opencodeDir := filepath.Join(home, ".config", "opencode", "skills")
	grokDir := filepath.Join(grokRoot, "skills")
	for _, target := range []string{codexDir, claudeDir, opencodeDir, grokDir} {
		if err := os.MkdirAll(target, 0o777); err != nil {
			t.Fatalf("mkdir %s: %v", target, err)
		}
	}
	// 同名路径类型不对（文件）不应被识别为技能目录。
	writeFileT(t, filepath.Join(home, ".zcode", "skills"), "not a directory")

	keepDir := filepath.Join(dir, "keep-skills")
	claudeCustomDir := filepath.Join(dir, "claude-custom")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_paths:
  custom-codex:
    dir: %s
  Claude Code:
    dir: %s
  keep:
    dir: %s
skill_sources: []
mcps: []
`, codexDir, claudeCustomDir, keepDir))

	result, err := SyncDetectedSkillPathsInner(store)
	if err != nil {
		t.Fatalf("sync detected skill paths: %v", err)
	}
	wantAdded := []string{"OpenCode", "Grok Build"}
	if !reflect.DeepEqual(result.Added, wantAdded) {
		t.Fatalf("added = %v, want %v", result.Added, wantAdded)
	}
	wantUpdated := []string{support.DisplayPath(store.ConfigPath())}
	if !reflect.DeepEqual(result.UpdatedPaths, wantUpdated) {
		t.Fatalf("updatedPaths = %v, want %v", result.UpdatedPaths, wantUpdated)
	}

	document, err := store.LoadDocument()
	if err != nil {
		t.Fatalf("load document: %v", err)
	}
	paths := map[string]string{}
	for _, path := range document.Config.SkillPaths {
		paths[path.Name] = path.Dir
	}
	if paths["OpenCode"] != support.DisplayPath(opencodeDir) || paths["Grok Build"] != support.DisplayPath(grokDir) {
		t.Fatalf("new paths = %+v", paths)
	}
	if paths["custom-codex"] != support.DisplayPath(codexDir) || paths["Claude Code"] != support.DisplayPath(claudeCustomDir) || paths["keep"] != support.DisplayPath(keepDir) {
		t.Fatalf("existing entries must stay untouched: %+v", paths)
	}
	for _, unexpected := range []string{"Codex", "ZCode", "Pi", "DeepSeek Harness", "HermesAgent"} {
		if _, exists := paths[unexpected]; exists {
			t.Fatalf("unexpected auto-added skill path: %s (%+v)", unexpected, paths)
		}
	}
	if len(paths) != 5 {
		t.Fatalf("skill path count = %d: %+v", len(paths), paths)
	}

	rawBefore := readFileT(t, store.ConfigPath())
	second, err := SyncDetectedSkillPathsInner(store)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if len(second.Added) != 0 || len(second.UpdatedPaths) != 0 {
		t.Fatalf("idempotent sync should add nothing: %+v", second)
	}
	if rawAfter := readFileT(t, store.ConfigPath()); rawAfter != rawBefore {
		t.Fatalf("no-op sync must not rewrite config:\n%s", rawAfter)
	}
}

func TestSyncDetectedMcpPathsAddsOnlyExistingGlobalConfigFiles(t *testing.T) {
	store, dir := newTestStore(t, "sync-detected-mcp-paths")
	home := filepath.Join(dir, "home")
	grokRoot := filepath.Join(dir, "grok-home")
	if err := os.MkdirAll(grokRoot, 0o777); err != nil {
		t.Fatalf("mkdir grok root: %v", err)
	}
	t.Setenv("GROK_HOME", grokRoot)
	store = store.WithEnv(envOf(t))

	codexConfig := filepath.Join(home, ".codex", "config.toml")
	claudeConfig := filepath.Join(home, ".claude.json")
	opencodeConfig := filepath.Join(home, ".config", "opencode", "opencode.json")
	grokConfig := filepath.Join(grokRoot, "config.toml")
	piConfig := filepath.Join(home, ".pi", "agent", "mcp.json")
	// 旧全局 DSH patch 存在也不再自动登记；DSH 只检测各 profile patch 文件。
	dshGlobalConfig := filepath.Join(home, ".dsh", "cordis.patch.yml")
	dshDesktopConfig := filepath.Join(home, ".dsh", "profiles", "desktop", "cordis.patch.yml")
	dshWebConfig := filepath.Join(home, ".dsh", "profiles", "web", "cordis.patch.yml")
	// Hermes 的全局配置目录按平台分叉（Windows 为 %LOCALAPPDATA%\hermes），夹具必须落在生产检测的默认目录。
	hermesConfig := filepath.Join(home, hermesHomeDefaultDir(), "config.yaml")
	for _, target := range []string{codexConfig, claudeConfig, opencodeConfig, grokConfig, piConfig, dshGlobalConfig, dshDesktopConfig, dshWebConfig, hermesConfig} {
		writeFileT(t, target, "{}\n")
	}
	// ZCode 的全局 MCP 落点是目录而不是文件：不应识别。
	if err := os.MkdirAll(filepath.Join(home, ".zcode", "cli", "config.json"), 0o777); err != nil {
		t.Fatalf("mkdir fake zcode dir: %v", err)
	}

	keepConfig := filepath.Join(dir, "keep-mcp.json")
	codexCustomConfig := filepath.Join(dir, "codex-custom.toml")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_paths: {}
mcp_paths:
  my-claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
  Codex:
    config_path: %s
    config_prefix: mcp_servers
    config_type: common
  keep:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
skill_sources: []
mcps: []
`, claudeConfig, codexCustomConfig, keepConfig))

	result, err := SyncDetectedMcpPathsInner(store)
	if err != nil {
		t.Fatalf("sync detected mcp paths: %v", err)
	}
	wantAdded := []string{"OpenCode", "Grok Build", "Pi", "DeepSeek Harness · desktop", "DeepSeek Harness · web", "HermesAgent"}
	if !reflect.DeepEqual(result.Added, wantAdded) {
		t.Fatalf("added = %v, want %v", result.Added, wantAdded)
	}
	wantUpdated := []string{support.DisplayPath(store.ConfigPath())}
	if !reflect.DeepEqual(result.UpdatedPaths, wantUpdated) {
		t.Fatalf("updatedPaths = %v, want %v", result.UpdatedPaths, wantUpdated)
	}

	config, err := store.Parse()
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	pathByName := func(name string) *ResolvedMcpPath {
		path := config.McpPaths[name]
		if path == nil {
			t.Fatalf("missing MCP path %s: %+v", name, config.McpPaths)
		}
		return path
	}
	if p := pathByName("OpenCode"); p.ConfigPath != support.DisplayPath(opencodeConfig) || p.MCPConfigPrefix != "mcp.servers" || p.MCPConfigType != agents.McpConfigOpenCode {
		t.Fatalf("opencode path = %+v", p)
	}
	if p := pathByName("Grok Build"); p.ConfigPath != support.DisplayPath(grokConfig) || p.MCPConfigPrefix != "mcp_servers" || p.MCPConfigType != agents.McpConfigGrokBuild {
		t.Fatalf("grok path = %+v", p)
	}
	if p := pathByName("Pi"); p.ConfigPath != support.DisplayPath(piConfig) || p.MCPConfigPrefix != "mcpServers" || p.MCPConfigType != agents.McpConfigCommon {
		t.Fatalf("pi path = %+v", p)
	}
	if config.McpPaths["DeepSeek Harness"] != nil {
		t.Fatal("legacy global dsh patch must not be detected")
	}
	if p := pathByName("DeepSeek Harness · desktop"); p.ConfigPath != support.DisplayPath(dshDesktopConfig) || p.MCPConfigPrefix != "" || p.MCPConfigType != agents.McpConfigDsh {
		t.Fatalf("dsh desktop path = %+v", p)
	}
	if p := pathByName("DeepSeek Harness · web"); p.ConfigPath != support.DisplayPath(dshWebConfig) || p.MCPConfigPrefix != "" || p.MCPConfigType != agents.McpConfigDsh {
		t.Fatalf("dsh web path = %+v", p)
	}
	if p := pathByName("HermesAgent"); p.ConfigPath != support.DisplayPath(hermesConfig) || p.MCPConfigPrefix != "mcp_servers" || p.MCPConfigType != agents.McpConfigCommon {
		t.Fatalf("hermes path = %+v", p)
	}
	if p := pathByName("my-claude"); p.ConfigPath != support.DisplayPath(claudeConfig) {
		t.Fatalf("existing my-claude path must stay untouched: %+v", p)
	}
	if p := pathByName("Codex"); p.ConfigPath != support.DisplayPath(codexCustomConfig) {
		t.Fatalf("existing Codex path must stay untouched: %+v", p)
	}
	if p := pathByName("keep"); p.ConfigPath != support.DisplayPath(keepConfig) {
		t.Fatalf("existing keep path must stay untouched: %+v", p)
	}
	for _, unexpected := range []string{"Claude Code", "ZCode"} {
		if config.McpPaths[unexpected] != nil {
			t.Fatalf("unexpected auto-added MCP path: %s (%+v)", unexpected, config.McpPaths[unexpected])
		}
	}
	if len(config.McpPaths) != 9 {
		t.Fatalf("mcp path count = %d: %+v", len(config.McpPaths), config.McpPaths)
	}

	rawBefore := readFileT(t, store.ConfigPath())
	second, err := SyncDetectedMcpPathsInner(store)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if len(second.Added) != 0 || len(second.UpdatedPaths) != 0 {
		t.Fatalf("idempotent sync should add nothing: %+v", second)
	}
	if rawAfter := readFileT(t, store.ConfigPath()); rawAfter != rawBefore {
		t.Fatalf("no-op sync must not rewrite config:\n%s", rawAfter)
	}
}

func TestSyncDetectedMcpPathsIgnoresDshGlobalWithoutProfiles(t *testing.T) {
	store, dir := newTestStore(t, "sync-detected-dsh-global-only")
	home := filepath.Join(dir, "home")
	writeFileT(t, filepath.Join(home, ".dsh", "cordis.patch.yml"), "[]\n")
	writeFileT(t, store.ConfigPath(), "skill_paths: {}\nmcp_paths: {}\nskill_sources: []\nmcps: []\n")
	rawBefore := readFileT(t, store.ConfigPath())

	result, err := SyncDetectedMcpPathsInner(store)
	if err != nil {
		t.Fatalf("sync detected mcp paths: %v", err)
	}
	if len(result.Added) != 0 || len(result.UpdatedPaths) != 0 {
		t.Fatalf("global dsh patch must not be detected without profile files: %+v", result)
	}
	if rawAfter := readFileT(t, store.ConfigPath()); rawAfter != rawBefore {
		t.Fatalf("no-op sync must not rewrite config: %s", rawAfter)
	}
}

func TestSyncDetectedMcpPathsKeepsLegacyDshGlobalAndAddsProfiles(t *testing.T) {
	store, dir := newTestStore(t, "sync-detected-dsh-legacy")
	home := filepath.Join(dir, "home")
	dshGlobal := filepath.Join(home, ".dsh", "cordis.patch.yml")
	dshWeb := filepath.Join(home, ".dsh", "profiles", "web", "cordis.patch.yml")
	writeFileT(t, dshGlobal, "[]\n")
	writeFileT(t, dshWeb, "[]\n")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_paths: {}
mcp_paths:
  DeepSeek Harness:
    config_path: %s
    config_type: dsh
skill_sources: []
mcps: []
`, dshGlobal))

	result, err := SyncDetectedMcpPathsInner(store)
	if err != nil {
		t.Fatalf("sync detected mcp paths: %v", err)
	}
	if !reflect.DeepEqual(result.Added, []string{"DeepSeek Harness · web"}) {
		t.Fatalf("added = %v", result.Added)
	}
	config, err := store.Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	legacy := config.mcpPathByName("DeepSeek Harness")
	if legacy == nil || legacy.ConfigPath != support.DisplayPath(dshGlobal) || legacy.MCPConfigType != agents.McpConfigDsh {
		t.Fatalf("legacy global entry must stay untouched: %+v", legacy)
	}
	profile := config.mcpPathByName("DeepSeek Harness · web")
	if profile == nil || profile.ConfigPath != support.DisplayPath(dshWeb) || profile.MCPConfigType != agents.McpConfigDsh {
		t.Fatalf("profile path = %+v", profile)
	}
}

func TestDetectedPathSyncResultWireShape(t *testing.T) {
	result := DetectedPathSyncResult{Added: []string{"OpenCode"}, UpdatedPaths: []string{"/tmp/config.yaml"}}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"added":["OpenCode"],"updatedPaths":["/tmp/config.yaml"]}`
	if string(encoded) != want {
		t.Fatalf("wire shape drift:\n got: %s\nwant: %s", encoded, want)
	}
	empty := DetectedPathSyncResult{Added: []string{}, UpdatedPaths: []string{}}
	encoded, err = json.Marshal(empty)
	if err != nil {
		t.Fatalf("marshal empty: %v", err)
	}
	want = `{"added":[],"updatedPaths":[]}`
	if string(encoded) != want {
		t.Fatalf("empty wire shape drift:\n got: %s\nwant: %s", encoded, want)
	}
}
