// workspace_mcp_sync_test.go：MCP 矩阵同步的行为分区——聚合预演只列变化、
// 收敛语义按列走（勾选写入/已装未勾移除/手工条目不碰）、失败逐格收集、
// 坏路径整条跳过、改名收敛在登记写入前完成；登记名只在新建与改名的新名上
// 收字符集门，存量名寻址、原地编辑与删除照常（决策记录
// 2026-12-21-mcp-name-charset.md）。
package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// syncTestConfig：两条 common JSON 路径（claude / zcode）+ 两个 server
// （alpha stdio / beta http）的公共夹具；路径文件内容由用例自写。
func syncTestConfig(t *testing.T, store *WorkspaceConfigStore, root string) (claudeConfig string, zcodeConfig string) {
	t.Helper()
	claudeConfig = filepath.Join(root, "claude.json")
	zcodeConfig = filepath.Join(root, "zcode.json")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
  zcode:
    config_path: %s
    config_prefix: mcp.servers
    config_type: common
mcps:
- name: alpha
  transport: stdio
  command: node
  args:
  - server.js
- name: beta
  transport: http
  url: https://example.com/mcp
`, claudeConfig, zcodeConfig))
	return claudeConfig, zcodeConfig
}

func TestMcpSyncPreviewListsOnlyStateChanges(t *testing.T) {
	store, root := newTestStore(t, "mcp-sync-preview")
	claudeConfig, zcodeConfig := syncTestConfig(t, store, root)
	writeFileT(t, claudeConfig, `{"mcpServers": {"alpha": {"type": "stdio", "command": "old"}}}`)
	writeFileT(t, zcodeConfig, `{"mcp": {"servers": {"beta": {"type": "http", "url": "https://old.example.com/mcp"}}}}`)

	input := McpSyncInput{Cells: []McpSyncCell{
		{ServerName: "alpha", PathID: "claude"},
		{ServerName: "alpha", PathID: "zcode"},
	}}

	preview, err := PreviewMcpSyncInner(store, input)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(preview.Warnings) != 0 {
		t.Fatalf("warnings：%+v", preview.Warnings)
	}
	// alpha→claude 已装且勾选（纯刷新）与 beta（未装未勾）都不进清单。
	if len(preview.Items) != 2 {
		t.Fatalf("应只列两个变化格子：%+v", preview.Items)
	}
	creates := filterSyncPreviewItems(preview.Items, McpSyncActionCreate)
	removes := filterSyncPreviewItems(preview.Items, McpSyncActionRemove)
	if len(creates) != 1 || creates[0].ServerName != "alpha" || creates[0].PathID != "zcode" {
		t.Fatalf("create 项应为 alpha→zcode：%+v", creates)
	}
	if creates[0].Format == nil || *creates[0].Format != "json" || creates[0].Content == nil || *creates[0].Content == "" {
		t.Fatalf("create 项应携带序列化内容：%+v", creates[0])
	}
	if len(removes) != 1 || removes[0].ServerName != "beta" || removes[0].PathID != "zcode" {
		t.Fatalf("remove 项应为 beta→zcode：%+v", removes)
	}
	if removes[0].Content != nil || removes[0].Format != nil {
		t.Fatalf("remove 项不携带内容：%+v", removes[0])
	}

	// 纯刷新（全部已装格子勾选、无新增）清单为空——默认动作不需要确认。
	preview, err = PreviewMcpSyncInner(store, McpSyncInput{Cells: []McpSyncCell{
		{ServerName: "alpha", PathID: "claude"},
		{ServerName: "beta", PathID: "zcode"},
	}})
	if err != nil {
		t.Fatalf("preview refresh: %v", err)
	}
	if len(preview.Items) != 0 {
		t.Fatalf("纯刷新不该有确认清单：%+v", preview.Items)
	}
}

func TestMcpSyncConvergesCheckedSetPerPath(t *testing.T) {
	store, root := newTestStore(t, "mcp-sync-converge")
	claudeConfig, zcodeConfig := syncTestConfig(t, store, root)
	writeFileT(t, claudeConfig, `{"mcpServers": {"alpha": {"type": "stdio", "command": "old"}, "manual-server": {"type": "stdio", "command": "keep"}}}`)
	writeFileT(t, zcodeConfig, `{"mcp": {"servers": {"beta": {"type": "http", "url": "https://old.example.com/mcp"}}}}`)

	input := McpSyncInput{Cells: []McpSyncCell{
		{ServerName: "alpha", PathID: "claude"},
		{ServerName: "alpha", PathID: "zcode"},
	}}

	result, err := SyncMcpsToPathsInner(store, input)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Failed) != 0 {
		t.Fatalf("不该有失败格子：%+v", result.Failed)
	}
	if len(result.Applied) != 2 {
		t.Fatalf("应写入两格：%+v", result.Applied)
	}
	if len(result.Removed) != 1 || result.Removed[0].ServerName != "beta" || result.Removed[0].PathID != "zcode" {
		t.Fatalf("应移除 beta→zcode：%+v", result.Removed)
	}

	claude := parseJSONT(t, readFileT(t, claudeConfig))["mcpServers"].(map[string]any)
	if _, ok := claude["manual-server"]; !ok {
		t.Fatal("用户手工条目不该被碰")
	}
	alphaEntry, ok := claude["alpha"].(map[string]any)
	if !ok || alphaEntry["command"] != "node" {
		t.Fatalf("已装格子应刷新为登记内容：%+v", claude["alpha"])
	}
	if _, hasBeta := claude["beta"]; hasBeta {
		t.Fatal("未勾选的已装条目应被移除")
	}

	zcode := parseJSONT(t, readFileT(t, zcodeConfig))["mcp"].(map[string]any)["servers"].(map[string]any)
	if _, ok := zcode["alpha"]; !ok {
		t.Fatal("勾选的未装格子应被写入")
	}
	if _, hasBeta := zcode["beta"]; hasBeta {
		t.Fatal("未勾选的已装条目应被移除（zcode）")
	}
}

func TestMcpSyncCollectsFailuresWithoutInterrupting(t *testing.T) {
	store, root := newTestStore(t, "mcp-sync-partial")
	claudeConfig := filepath.Join(root, "claude.json")
	grokConfig := filepath.Join(root, "grok.toml")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
  grokbuild:
    config_path: %s
    config_prefix: mcp_servers
    config_type: grokbuild
mcps:
- name: probe
  transport: stdio
  command: node
  timeout: 1500
`, claudeConfig, grokConfig))

	input := McpSyncInput{Cells: []McpSyncCell{
		{ServerName: "probe", PathID: "claude"},
		{ServerName: "probe", PathID: "grokbuild"},
	}}

	// 构造失败的创建项不进确认清单，单独走 failedCreates 通道（只告知不
	// 参与，执行集合由前端剔除对应格子）。
	preview, err := PreviewMcpSyncInner(store, input)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(preview.Items) != 1 || preview.Items[0].PathID != "claude" {
		t.Fatalf("确认清单应只含构造成功的 claude 格子：%+v", preview.Items)
	}
	if len(preview.FailedCreates) != 1 || preview.FailedCreates[0].PathID != "grokbuild" {
		t.Fatalf("失败的创建项应单独下发：%+v", preview.FailedCreates)
	}
	if !strings.Contains(preview.FailedCreates[0].Detail, "整秒") {
		t.Fatalf("失败创建项的 Detail 应说明原因：%+v", preview.FailedCreates[0].Detail)
	}

	result, err := SyncMcpsToPathsInner(store, input)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Failed) != 1 || result.Failed[0].PathID != "grokbuild" {
		t.Fatalf("失败应只收集 grokbuild 格子：%+v", result.Failed)
	}
	if len(result.Applied) != 1 || result.Applied[0].PathID != "claude" {
		t.Fatalf("claude 格子不该被失败中断：%+v", result.Applied)
	}
	if !strings.Contains(readFileT(t, claudeConfig), "probe") {
		t.Fatal("claude 条目应已写入")
	}
}

func TestMcpSyncSkipsUnreadablePathWithWarning(t *testing.T) {
	store, root := newTestStore(t, "mcp-sync-broken")
	claudeConfig := filepath.Join(root, "claude.json")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
mcps:
- name: alpha
  transport: stdio
  command: node
`, claudeConfig))
	broken := `{"mcpServers": {`
	writeFileT(t, claudeConfig, broken)

	input := McpSyncInput{Cells: []McpSyncCell{{ServerName: "alpha", PathID: "claude"}}}

	preview, err := PreviewMcpSyncInner(store, input)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(preview.Items) != 0 || len(preview.Warnings) != 1 || !strings.Contains(preview.Warnings[0], "读取失败") {
		t.Fatalf("坏路径应整条跳过并给原因：%+v", preview)
	}

	result, err := SyncMcpsToPathsInner(store, input)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Applied) != 0 || len(result.Failed) != 0 || len(result.Warnings) != 1 {
		t.Fatalf("执行侧同口径跳过：%+v", result)
	}
	if readFileT(t, claudeConfig) != broken {
		t.Fatal("坏路径文件不该被改动")
	}
}

func TestMcpSyncWarnsUnknownCells(t *testing.T) {
	store, root := newTestStore(t, "mcp-sync-unknown")
	claudeConfig, _ := syncTestConfig(t, store, root)

	result, err := SyncMcpsToPathsInner(store, McpSyncInput{Cells: []McpSyncCell{
		{ServerName: "ghost", PathID: "claude"},
		{ServerName: "alpha", PathID: "ghost"},
		{ServerName: "  ", PathID: "claude"},
	}})
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Warnings) != 3 {
		t.Fatalf("未知格子应逐条 warning：%+v", result.Warnings)
	}
	if _, err := os.Stat(claudeConfig); err == nil {
		t.Fatal("没有任何可执行格子时不该创建路径文件")
	}
}

func TestResolveMcpCellAction(t *testing.T) {
	cases := []struct {
		checked bool
		present bool
		want    mcpCellAction
	}{
		{true, false, mcpCellCreate},
		{true, true, mcpCellRefresh},
		{false, true, mcpCellRemove},
		{false, false, mcpCellNone},
	}
	for _, tc := range cases {
		if got := resolveMcpCellAction(tc.checked, tc.present); got != tc.want {
			t.Fatalf("checked=%v present=%v: got %v, want %v", tc.checked, tc.present, got, tc.want)
		}
	}
}

// TestMcpSyncPreviewAndExecuteShareCellActions：同一份格子，预演清单与执行
// 回执逐格对应——收敛判定只此一份，两处消费不能漂移（预演只列 create /
// remove；create + refresh 全落 Applied，remove 落 Removed）。
func TestMcpSyncPreviewAndExecuteShareCellActions(t *testing.T) {
	store, root := newTestStore(t, "mcp-sync-cell-actions")
	claudeConfig, zcodeConfig := syncTestConfig(t, store, root)
	// claude：alpha 已装且勾选（refresh，不进预演清单）；beta 未装未勾（不动）。
	writeFileT(t, claudeConfig, `{"mcpServers": {"alpha": {"type": "stdio", "command": "old"}}}`)
	// zcode：beta 已装未勾（remove）。
	writeFileT(t, zcodeConfig, `{"mcp": {"servers": {"beta": {"type": "http", "url": "https://old.example.com/mcp"}}}}`)

	input := McpSyncInput{Cells: []McpSyncCell{
		{ServerName: "alpha", PathID: "claude"},
		{ServerName: "alpha", PathID: "zcode"},
	}}

	preview, err := PreviewMcpSyncInner(store, input)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	result, err := SyncMcpsToPathsInner(store, input)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}

	creates := filterSyncPreviewItems(preview.Items, McpSyncActionCreate)
	removes := filterSyncPreviewItems(preview.Items, McpSyncActionRemove)
	if len(creates) != 1 || creates[0].ServerName != "alpha" || creates[0].PathID != "zcode" {
		t.Fatalf("create 预演应为 alpha→zcode：%+v", creates)
	}
	if len(removes) != 1 || removes[0].ServerName != "beta" || removes[0].PathID != "zcode" {
		t.Fatalf("remove 预演应为 beta→zcode：%+v", removes)
	}

	if len(result.Applied) != 2 {
		t.Fatalf("create + refresh 应都落 Applied：%+v", result.Applied)
	}
	applied := map[string]bool{}
	for _, item := range result.Applied {
		applied[item.ServerName+"→"+item.PathID] = true
	}
	if !applied["alpha→claude"] || !applied["alpha→zcode"] {
		t.Fatalf("Applied 应含 alpha→claude（refresh）与 alpha→zcode（create）：%+v", result.Applied)
	}
	if len(result.Removed) != 1 || result.Removed[0].ServerName != "beta" || result.Removed[0].PathID != "zcode" {
		t.Fatalf("remove 应落 Removed：%+v", result.Removed)
	}
}

func TestUpdateWorkspaceMCPInnerRenameRewritesInstalledPaths(t *testing.T) {
	store, root := newTestStore(t, "mcp-rename-sync")
	claudeConfig := filepath.Join(root, "claude.json")
	zcodeConfig := filepath.Join(root, "zcode.json")
	freshConfig := filepath.Join(root, "fresh.json")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
  zcode:
    config_path: %s
    config_prefix: mcp.servers
    config_type: common
  fresh:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
mcps:
- name: old-name
  transport: stdio
  command: node
  args:
  - a.js
`, claudeConfig, zcodeConfig, freshConfig))
	writeFileT(t, claudeConfig, `{"mcpServers": {"old-name": {"type": "stdio", "command": "node", "args": ["a.js"]}}}`)
	writeFileT(t, zcodeConfig, `{"mcp": {"servers": {"old-name": {"type": "stdio", "command": "node", "args": ["a.js"]}}}}`)
	writeFileT(t, freshConfig, `{}`)

	result, err := UpdateWorkspaceMCPInner(store, "old-name", RawMcpConfig{
		Name:      "new-name",
		Transport: TransportStdio,
		Command:   strPtr("node"),
		Args:      []string{"b.js"},
	})
	if err != nil {
		t.Fatalf("rename: %v", err)
	}
	if result.ServerName != "new-name" {
		t.Fatalf("server_name：%s", result.ServerName)
	}

	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse raw: %v", err)
	}
	if len(raw.Mcps) != 1 || raw.Mcps[0].Name != "new-name" {
		t.Fatalf("登记应已改名：%+v", raw.Mcps)
	}

	claude := parseJSONT(t, readFileT(t, claudeConfig))["mcpServers"].(map[string]any)
	newEntry, ok := claude["new-name"].(map[string]any)
	if !ok {
		t.Fatalf("已装路径应写入新名条目：%+v", claude)
	}
	if args, _ := newEntry["args"].([]any); len(args) != 1 || args[0] != "b.js" {
		t.Fatalf("新条目应携带新内容：%+v", newEntry)
	}
	if _, hasOld := claude["old-name"]; hasOld {
		t.Fatal("旧名条目应被移除")
	}
	zcode := parseJSONT(t, readFileT(t, zcodeConfig))["mcp"].(map[string]any)["servers"].(map[string]any)
	if _, ok := zcode["new-name"]; !ok {
		t.Fatalf("zcode 应同步改名：%+v", zcode)
	}
	if _, hasOld := zcode["old-name"]; hasOld {
		t.Fatal("zcode 旧名条目应被移除")
	}
	fresh := parseJSONT(t, readFileT(t, freshConfig))["mcpServers"]
	if fresh != nil {
		t.Fatalf("未安装的路径不该被写入：%+v", fresh)
	}
}

func TestUpdateWorkspaceMCPInnerRenameStaysRetryableWhenPathFails(t *testing.T) {
	store, root := newTestStore(t, "mcp-rename-retry")
	claudeConfig := filepath.Join(root, "claude.json")
	grokConfig := filepath.Join(root, "grok.toml")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
  grokbuild:
    config_path: %s
    config_prefix: mcp_servers
    config_type: grokbuild
mcps:
- name: old-name
  transport: stdio
  command: node
`, claudeConfig, grokConfig))
	writeFileT(t, claudeConfig, `{"mcpServers": {"old-name": {"type": "stdio", "command": "node"}}}`)
	writeFileT(t, grokConfig, "[mcp_servers.old-name]\ncommand = \"node\"\n")

	// grok 的 timeout 约束让 apply 必败：登记必须保持旧名，整个改名可重试。
	_, err := UpdateWorkspaceMCPInner(store, "old-name", RawMcpConfig{
		Name:      "new-name",
		Transport: TransportStdio,
		Command:   strPtr("node"),
		Timeout:   ptrUint64(1500),
	})
	if err == nil {
		t.Fatal("路径手术失败应报错")
	}
	var rawRetry RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &rawRetry); err != nil {
		t.Fatalf("parse raw: %v", err)
	}
	if len(rawRetry.Mcps) != 1 || rawRetry.Mcps[0].Name != "old-name" {
		t.Fatalf("登记应保持旧名：%+v", rawRetry.Mcps)
	}
}

func TestUpdateWorkspaceMCPInnerRenameToExistingNameRejected(t *testing.T) {
	store, root := newTestStore(t, "mcp-rename-clash")
	claudeConfig := filepath.Join(root, "claude.json")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
mcps:
- name: alpha
  transport: stdio
  command: node
- name: beta
  transport: stdio
  command: node
`, claudeConfig))

	_, err := UpdateWorkspaceMCPInner(store, "alpha", RawMcpConfig{
		Name:      "beta",
		Transport: TransportStdio,
		Command:   strPtr("node"),
	})
	if err == nil || !strings.Contains(err.Error(), "已存在") {
		t.Fatalf("改名撞名应拒绝：%v", err)
	}
}

func TestCreateWorkspaceMCPInnerRejectsNonIdentifierName(t *testing.T) {
	store, _ := newTestStore(t, "mcp-create-bad-charset")
	writeFileT(t, store.ConfigPath(), "mcps:\n")

	_, err := CreateWorkspaceMCPInner(store, RawMcpConfig{
		Name:      "my server",
		Transport: TransportStdio,
		Command:   strPtr("node"),
	})
	if err == nil || !strings.Contains(err.Error(), "只能包含") {
		t.Fatalf("非法字符名应被拒绝：%v", err)
	}
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse raw: %v", err)
	}
	if len(raw.Mcps) != 0 {
		t.Fatalf("拒绝时不该落盘：%+v", raw.Mcps)
	}
}

func TestUpdateWorkspaceMCPInnerRenameRejectsNonIdentifierNewName(t *testing.T) {
	store, root := newTestStore(t, "mcp-rename-bad-charset")
	claudeConfig := filepath.Join(root, "claude.json")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
mcps:
- name: old-name
  transport: stdio
  command: node
`, claudeConfig))
	claudeContent := `{"mcpServers": {"old-name": {"type": "stdio", "command": "node"}}}`
	writeFileT(t, claudeConfig, claudeContent)

	// 空格、点号、非 ASCII 各取一例：字符集门在路径手术之前，盘面不动。
	for _, bad := range []string{"new name", "new.name", "新名字"} {
		_, err := UpdateWorkspaceMCPInner(store, "old-name", RawMcpConfig{
			Name:      bad,
			Transport: TransportStdio,
			Command:   strPtr("node"),
		})
		if err == nil || !strings.Contains(err.Error(), "只能包含") {
			t.Fatalf("新名 %q 应被字符集门拒绝：%v", bad, err)
		}
	}
	if content := readFileT(t, claudeConfig); content != claudeContent {
		t.Fatalf("拒绝改名不该动盘面：%s", content)
	}
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse raw: %v", err)
	}
	if len(raw.Mcps) != 1 || raw.Mcps[0].Name != "old-name" {
		t.Fatalf("登记应保持旧名：%+v", raw.Mcps)
	}
}

func TestUpdateWorkspaceMCPInnerLegacyNameEditableWithoutRename(t *testing.T) {
	store, root := newTestStore(t, "mcp-legacy-edit")
	claudeConfig := filepath.Join(root, "claude.json")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
mcps:
- name: my server
  transport: stdio
  command: node
`, claudeConfig))
	writeFileT(t, claudeConfig, `{"mcpServers": {"my server": {"type": "stdio", "command": "node"}}}`)

	// 历史数据不管：存量名不改就编辑其余字段，宽口径放行、不触发路径手术。
	result, err := UpdateWorkspaceMCPInner(store, "my server", RawMcpConfig{
		Name:      "my server",
		Transport: TransportStdio,
		Command:   strPtr("node2"),
	})
	if err != nil {
		t.Fatalf("存量名原地编辑应放行：%v", err)
	}
	if result.ServerName != "my server" {
		t.Fatalf("server_name：%s", result.ServerName)
	}
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(readFileT(t, store.ConfigPath()), &raw); err != nil {
		t.Fatalf("parse raw: %v", err)
	}
	if len(raw.Mcps) != 1 || raw.Mcps[0].Name != "my server" || *raw.Mcps[0].Command != "node2" {
		t.Fatalf("登记应更新内容并保留旧名：%+v", raw.Mcps)
	}
}

func TestDeleteWorkspaceMCPInnerAcceptsLegacyName(t *testing.T) {
	store, root := newTestStore(t, "mcp-legacy-delete")
	claudeConfig := filepath.Join(root, "claude.json")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
mcps:
- name: my server
  transport: stdio
  command: node
`, claudeConfig))
	writeFileT(t, claudeConfig, `{"mcpServers": {"my server": {"type": "stdio", "command": "node"}}}`)

	if _, err := DeleteWorkspaceMCPInner(store, "my server"); err != nil {
		t.Fatalf("存量名的删除应照常工作：%v", err)
	}
	claude := parseJSONT(t, readFileT(t, claudeConfig))["mcpServers"].(map[string]any)
	if len(claude) != 0 {
		t.Fatalf("盘上条目应一并清理：%+v", claude)
	}
}

func filterSyncPreviewItems(items []McpSyncPreviewItem, action McpSyncAction) []McpSyncPreviewItem {
	kept := make([]McpSyncPreviewItem, 0, len(items))
	for i := range items {
		if items[i].Action == action {
			kept = append(kept, items[i])
		}
	}
	return kept
}

func TestInspectionMCPPathListsManagedAndUnmanagedEntries(t *testing.T) {
	store, root := newTestStore(t, "mcp-path-inspection")
	claudeConfig, _ := syncTestConfig(t, store, root)
	writeFileT(t, claudeConfig, `{"mcpServers": {"alpha": {"type": "stdio", "command": "npx"}, "manual-sse": {"type": "sse", "url": "https://manual.example.com"}}}`)

	state, err := WorkspaceStateInner(store)
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	if state.Inspection == nil || len(state.Inspection.McpPaths) == 0 {
		t.Fatal("inspection.mcpPaths missing")
	}
	var claude *McpPathInspection
	for i := range state.Inspection.McpPaths {
		if state.Inspection.McpPaths[i].PathID == "claude" {
			claude = &state.Inspection.McpPaths[i]
		}
	}
	if claude == nil || claude.State != PathStatePresent {
		t.Fatalf("claude path inspection = %+v", claude)
	}
	if len(claude.Entries) != 2 {
		t.Fatalf("entries = %+v", claude.Entries)
	}
	byName := map[string]McpPathEntryInspection{}
	for _, entry := range claude.Entries {
		byName[entry.Name] = entry
	}
	if !byName["alpha"].Managed || byName["alpha"].Detail == "" {
		t.Fatalf("alpha should be managed: %+v", byName["alpha"])
	}
	if byName["manual-sse"].Managed || byName["manual-sse"].Detail != "该条目不在 Reins 登记里，非受管。" {
		t.Fatalf("manual-sse should be unmanaged: %+v", byName["manual-sse"])
	}
	if byName["alpha"].Prefill != nil {
		t.Fatalf("managed entry must not carry prefill: %+v", byName["alpha"].Prefill)
	}
	prefill := byName["manual-sse"].Prefill
	if prefill == nil || prefill.Transport != TransportSSE || prefill.URL == nil || *prefill.URL != "https://manual.example.com" {
		t.Fatalf("unmanaged entry should carry decoded prefill: %+v", prefill)
	}
	if _, missing := byName["beta"]; missing {
		t.Fatal("beta is not written and must not be listed in path entries")
	}
}

func TestInspectionMCPPathRecordsReadError(t *testing.T) {
	store, root := newTestStore(t, "mcp-path-inspection-error")
	claudeConfig, _ := syncTestConfig(t, store, root)
	writeFileT(t, claudeConfig, `{not-json`)

	state, err := WorkspaceStateInner(store)
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	var claude *McpPathInspection
	for i := range state.Inspection.McpPaths {
		if state.Inspection.McpPaths[i].PathID == "claude" {
			claude = &state.Inspection.McpPaths[i]
		}
	}
	if claude == nil || claude.State != PathStateError || claude.Detail == "" || len(claude.Entries) != 0 {
		t.Fatalf("broken path inspection = %+v", claude)
	}
}
