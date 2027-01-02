package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reins/internal/agents"
	"reins/internal/support"
)

// DSH MCP 路径按 discovered profile 拆分：预设每个 profile 独立一条，路径
// 为各 profile 的 cordis.patch.yml；无可用目录时没有 DSH 预设；不再提供
// 单一全局 DSH 预设。
func TestDshMcpPathPresetsPerProfile(t *testing.T) {
	_, dir := newTestStore(t, "dsh-mcp-profile-presets")
	home := filepath.Join(dir, "home")
	for _, preset := range mustMcpPathPresets(t, envOf(t)) {
		if preset.ConfigType == string(agents.McpConfigDsh) {
			t.Fatalf("no profiles must yield no dsh preset: %+v", preset)
		}
	}

	// 目录读取失败（profiles 是普通文件）向上暴露，不静默当作空。
	profilesRoot := filepath.Join(home, ".dsh", "profiles")
	writeFileT(t, profilesRoot, "not a dir")
	if _, err := GetMcpPathPresetsInner(envOf(t)); err == nil ||
		!strings.Contains(err.Error(), "读取 DeepSeek Harness profile 目录失败") ||
		!strings.Contains(err.Error(), "不是目录") ||
		!errors.Is(err, support.ErrNotDirectory) {
		t.Fatalf("preset profile read error = %v", err)
	}
	if err := os.Remove(profilesRoot); err != nil {
		t.Fatal(err)
	}
	for _, profile := range []string{"web", "desktop", "custom", ".hidden", ".web.staging-1", "node_modules"} {
		if err := os.MkdirAll(filepath.Join(home, ".dsh", "profiles", profile), 0o755); err != nil {
			t.Fatalf("mkdir profile %s: %v", profile, err)
		}
	}
	writeFileT(t, filepath.Join(home, ".dsh", "profiles", "plain-file"), "not a dir")

	presets := mustMcpPathPresets(t, envOf(t))
	dshPresets := make([]McpPathPreset, 0)
	for _, preset := range presets {
		if preset.ConfigType == string(agents.McpConfigDsh) {
			dshPresets = append(dshPresets, preset)
		}
	}
	if len(dshPresets) != 3 {
		t.Fatalf("dsh profile presets = %+v", dshPresets)
	}
	wantNames := []string{"DeepSeek Harness · custom", "DeepSeek Harness · desktop", "DeepSeek Harness · web"}
	for i, wantName := range wantNames {
		preset := dshPresets[i]
		if preset.Name != wantName || preset.AgentKey != "dsh" {
			t.Fatalf("preset[%d] = %+v, want name %q agent dsh", i, preset, wantName)
		}
		profile := []string{"custom", "desktop", "web"}[i]
		wantPath := filepath.Join(home, ".dsh", "profiles", profile, "cordis.patch.yml")
		if preset.ConfigPath != support.DisplayPath(wantPath) {
			t.Fatalf("preset[%d].ConfigPath = %q, want %q", i, preset.ConfigPath, support.DisplayPath(wantPath))
		}
		if preset.ConfigPrefix != "" || preset.ConfigType != string(agents.McpConfigDsh) || preset.FormatDescription == "" {
			t.Fatalf("preset[%d] fields = %+v", i, preset)
		}
	}
	for _, preset := range presets {
		if preset.Name == "DeepSeek Harness" || preset.ConfigPath == support.DisplayPath(filepath.Join(home, ".dsh", "cordis.patch.yml")) {
			t.Fatalf("legacy global dsh preset must be removed: %+v", preset)
		}
	}
}

// 两个 profile 路径在同步矩阵中是独立列：同时勾选分别写入各自 patch，
// 只勾一个时另一个未勾的已装条目被移除而保留自己的内容。
func TestDshProfileMcpPathsIndependentSync(t *testing.T) {
	store, dir := newTestStore(t, "dsh-profile-mcp-sync")
	home := filepath.Join(dir, "home")
	desktopPatch := filepath.Join(home, ".dsh", "profiles", "desktop", "cordis.patch.yml")
	webPatch := filepath.Join(home, ".dsh", "profiles", "web", "cordis.patch.yml")
	desktopPathID := "DeepSeek Harness · desktop"
	webPathID := "DeepSeek Harness · web"
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_paths: {}
mcp_paths:
  %q:
    config_path: %s
    config_type: dsh
  %q:
    config_path: %s
    config_type: dsh
skill_sources: []
mcps:
- name: probe
  transport: stdio
  command: node
  args: [server.js]
`, desktopPathID, desktopPatch, webPathID, webPatch))

	result, err := SyncMcpsToPathsInner(store, McpSyncInput{Cells: []McpSyncCell{
		{ServerName: "probe", PathID: desktopPathID},
		{ServerName: "probe", PathID: webPathID},
	}})
	if err != nil {
		t.Fatalf("sync both: %v", err)
	}
	if len(result.Failed) != 0 || len(result.Applied) != 2 {
		t.Fatalf("sync both result = %+v", result)
	}
	if claimedConfigT(t, parseOpsT(t, desktopPatch), "probe") == nil ||
		claimedConfigT(t, parseOpsT(t, webPatch), "probe") == nil {
		t.Fatal("both profile patches should contain probe")
	}

	// 只保留 web 期望态：desktop 收敛为移除，web 纯刷新。
	result, err = SyncMcpsToPathsInner(store, McpSyncInput{Cells: []McpSyncCell{
		{ServerName: "probe", PathID: webPathID},
	}})
	if err != nil {
		t.Fatalf("sync web only: %v", err)
	}
	if len(result.Failed) != 0 || len(result.Removed) != 1 || result.Removed[0].PathID != desktopPathID {
		t.Fatalf("sync web only result = %+v", result)
	}
	if claimedConfigT(t, parseOpsT(t, desktopPatch), "probe") != nil {
		t.Fatal("desktop profile patch should no longer contain probe")
	}
	if claimedConfigT(t, parseOpsT(t, webPatch), "probe") == nil {
		t.Fatal("web profile patch should keep probe")
	}
}
