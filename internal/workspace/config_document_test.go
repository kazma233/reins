// config_document_test.go：config.yaml 按条目解析与「删除只看登记」的测试
// （决策记录 2026-12-12-config-entry-problems.md）：一条问题条目不连累其余
// 条目的显示、巡检与删除；带清理的删除只清理解析得了的路径；严格入口不变。
package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// storeWithBrokenSkillPath：配置里有一条解析不了的技能路径（broken，目录为
// 空），其余条目正常：good 技能路径、local 来源 src（含技能 alpha），good 里
// 装着指向 alpha 的链接。
func storeWithBrokenSkillPath(t *testing.T, prefix string) (*WorkspaceConfigStore, string) {
	t.Helper()
	store, root := newTestStore(t, prefix)
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_paths:
  good:
    dir: %s
  broken:
    dir: ""
skill_sources:
  - id: src
    type: local
    root_path: %s
`, filepath.Join(root, "good", "skills"), filepath.Join(root, "source")))
	writeTestSkill(t, filepath.Join(root, "source"), "alpha")
	if err := os.MkdirAll(filepath.Join(root, "good", "skills"), 0o777); err != nil {
		t.Fatalf("mkdir good skills: %v", err)
	}
	mustSymlink(t, filepath.Join(root, "source", "alpha"), filepath.Join(root, "good", "skills", "alpha"))
	return store, root
}

// stdioMcp：一条 stdio 类型的 MCP 登记。
func stdioMcp(name string, command string) string {
	return fmt.Sprintf("- name: %s\n  transport: stdio\n  command: %s\n", name, command)
}

func viewSkillPathNames(config *WorkspaceConfigView) []string {
	names := make([]string, 0, len(config.SkillPaths))
	for _, path := range config.SkillPaths {
		names = append(names, path.Name)
	}
	return names
}

func rawSkillPathNames(t *testing.T, store *WorkspaceConfigStore) []string {
	t.Helper()
	rawContent := readFileT(t, store.ConfigPath())
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(rawContent, &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	names := make([]string, 0, len(raw.SkillPaths))
	for name := range raw.SkillPaths {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func TestConfigDocumentListsProblemEntryAndKeepsTheRest(t *testing.T) {
	store, _ := storeWithBrokenSkillPath(t, "config-document-problems")

	document, err := store.LoadDocument()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if document.Config == nil {
		t.Fatal("一条问题条目不该让整份配置视图为空")
	}
	if got := viewSkillPathNames(document.Config); !equalStrings(got, []string{"good"}) {
		t.Fatalf("解析得了的条目应留在配置视图里：%v", got)
	}
	if document.Validation.Valid {
		t.Fatal("有问题条目的配置不该判为有效")
	}
	want := []ConfigProblem{{
		Kind:    ConfigEntrySkillPath,
		ID:      "broken",
		Message: "技能路径 broken 的 dir 不能为空。",
	}}
	if !reflect.DeepEqual(document.Validation.Problems, want) {
		t.Fatalf("问题条目：%+v", document.Validation.Problems)
	}
}

func TestWorkspaceStateInspectsValidEntriesWhenOneEntryIsInvalid(t *testing.T) {
	store, _ := storeWithBrokenSkillPath(t, "config-state-inspection")

	state, err := WorkspaceStateInner(store)
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	if state.Inspection == nil {
		t.Fatal("一条问题条目不该让整份巡检为空")
	}
	names := make([]string, 0, len(state.Inspection.SkillPaths))
	for _, path := range state.Inspection.SkillPaths {
		names = append(names, path.Name)
	}
	if !equalStrings(names, []string{"good"}) {
		t.Fatalf("巡检只覆盖解析得了的条目：%v", names)
	}
}

func TestDeleteSkillPathRemovesInvalidEntry(t *testing.T) {
	store, _ := storeWithBrokenSkillPath(t, "config-delete-broken-path")

	if _, err := DeleteSkillPathInner(store, "broken"); err != nil {
		t.Fatalf("问题条目本身应可删除：%v", err)
	}
	if got := rawSkillPathNames(t, store); !equalStrings(got, []string{"good"}) {
		t.Fatalf("技能路径：%v", got)
	}
	state, err := WorkspaceStateInner(store)
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	if !state.Document.Validation.Valid {
		t.Fatalf("删掉后配置应恢复有效：%+v", state.Document.Validation)
	}
}

func TestDeleteSkillPathIgnoresOtherInvalidEntries(t *testing.T) {
	store, _ := storeWithBrokenSkillPath(t, "config-delete-other-path")

	if _, err := DeleteSkillPathInner(store, "good"); err != nil {
		t.Fatalf("别的条目有问题不该挡住删除：%v", err)
	}
	if got := rawSkillPathNames(t, store); !equalStrings(got, []string{"broken"}) {
		t.Fatalf("技能路径：%v", got)
	}
}

func TestDeleteMcpPathWithoutCleanupIgnoresInvalidEntries(t *testing.T) {
	store, root := newTestStore(t, "config-delete-mcp-path")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
  broken:
    config_prefix: mcpServers
    config_type: common
`, filepath.Join(root, "claude.json")))

	if _, err := DeleteMcpPathInner(store, "claude", false); err != nil {
		t.Fatalf("不带清理的删除只看登记：%v", err)
	}
	rawContent := readFileT(t, store.ConfigPath())
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(rawContent, &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if _, exists := raw.McpPaths["claude"]; exists {
		t.Fatal("条目应已删除")
	}
	if _, exists := raw.McpPaths["broken"]; !exists {
		t.Fatal("问题条目应原样保留")
	}
}

func TestDeleteMcpPathCleanupOnlyNeedsItselfResolvable(t *testing.T) {
	store, root := newTestStore(t, "config-delete-mcp-path-cleanup")
	claudeConfig := filepath.Join(root, "claude.json")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
  broken:
    config_prefix: mcpServers
    config_type: common
mcps:
%s`, claudeConfig, stdioMcp("srv", "node")))
	writeFileT(t, claudeConfig, `{"mcpServers": {"srv": {"type": "stdio", "command": "node"}}}`)

	// 清的是这一条路径自己的配置文件：别的条目解析不了不影响清理预演与带清理的删除。
	preview, err := PreviewMcpPathCleanupInner(store, "claude")
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if !equalStrings(preview.ServerNames, []string{"srv"}) {
		t.Fatalf("清理预演：%v", preview.ServerNames)
	}
	if _, err := DeleteMcpPathInner(store, "claude", true); err != nil {
		t.Fatalf("delete with cleanup: %v", err)
	}
	if strings.Contains(readFileT(t, claudeConfig), "srv") {
		t.Fatalf("该路径配置文件里的条目应已清理：%s", readFileT(t, claudeConfig))
	}
	rawContent := readFileT(t, store.ConfigPath())
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(rawContent, &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if _, exists := raw.McpPaths["claude"]; exists {
		t.Fatal("条目应已删除")
	}
}

func TestDeleteMcpPathWithCleanupRejectsUnresolvableSelf(t *testing.T) {
	store, root := newTestStore(t, "config-delete-mcp-path-cleanup-self")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  broken:
    config_path: %s
    config_type: common
`, filepath.Join(root, "broken.json")))

	// 带清理清的是它自己，自己解析不了就如实报错；不带清理就能只删登记。
	_, err := DeleteMcpPathInner(store, "broken", true)
	if err == nil ||
		!strings.Contains(err.Error(), "不能清理它的配置文件") ||
		!strings.Contains(err.Error(), "config_prefix 不能为空") ||
		!strings.Contains(err.Error(), "只删除登记") {
		t.Fatalf("error：%v", err)
	}
	rawContent := readFileT(t, store.ConfigPath())
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(rawContent, &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if _, exists := raw.McpPaths["broken"]; !exists {
		t.Fatal("报错时登记应原样保留")
	}

	// 不带清理只删登记：它自己解析不了也删得掉。
	if _, err := DeleteMcpPathInner(store, "broken", false); err != nil {
		t.Fatalf("不带清理时问题条目本身应可删除：%v", err)
	}
}

func TestDeleteWorkspaceMCPCleansResolvablePathsOnly(t *testing.T) {
	store, root := newTestStore(t, "config-delete-mcp")
	claudeConfig := filepath.Join(root, "claude.json")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
  broken:
    config_prefix: mcpServers
    config_type: common
mcps:
%s`, claudeConfig, stdioMcp("srv", "node")))
	writeFileT(t, claudeConfig, `{"mcpServers": {"srv": {"type": "stdio", "command": "node"}}}`)

	result, err := DeleteWorkspaceMCPInner(store, "srv")
	if err != nil {
		t.Fatalf("解析不了的路径不该挡住删除：%v", err)
	}
	if strings.Contains(readFileT(t, claudeConfig), "srv") {
		t.Fatalf("解析得了的路径里的条目应已清理：%s", readFileT(t, claudeConfig))
	}
	rawContent := readFileT(t, store.ConfigPath())
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(rawContent, &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(raw.Mcps) != 0 {
		t.Fatalf("登记应已删除：%+v", raw.Mcps)
	}
	for _, updated := range result.UpdatedPaths {
		if strings.Contains(updated, "broken") {
			t.Fatalf("解析不了的路径不该出现在清理结果里：%v", result.UpdatedPaths)
		}
	}
}

func TestDeleteWorkspaceMCPRemovesInvalidEntry(t *testing.T) {
	store, root := newTestStore(t, "config-delete-broken-mcp")
	claudeConfig := filepath.Join(root, "claude.json")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
mcps:
- name: broken-server
  transport: stdio
`, claudeConfig))
	writeFileT(t, claudeConfig, `{"mcpServers": {"broken-server": {"type": "stdio"}}}`)

	if _, err := DeleteWorkspaceMCPInner(store, "broken-server"); err != nil {
		t.Fatalf("问题条目本身应可删除：%v", err)
	}
	if strings.Contains(readFileT(t, claudeConfig), "broken-server") {
		t.Fatalf("解析得了的路径里的条目应已清理：%s", readFileT(t, claudeConfig))
	}
	rawContent := readFileT(t, store.ConfigPath())
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(rawContent, &raw); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(raw.Mcps) != 0 {
		t.Fatalf("登记应已删除：%+v", raw.Mcps)
	}
}

func TestDeleteSkillSourceCleansResolvablePathsOnly(t *testing.T) {
	store, root := storeWithBrokenSkillPath(t, "config-delete-source")

	if _, err := DeleteSkillSourceInner(store, "src"); err != nil {
		t.Fatalf("解析不了的技能路径不该挡住删除来源：%v", err)
	}
	// Lstat 而非 Stat：断言的是链接本身已不在，不依赖链接目标是否可解析。
	if _, err := os.Lstat(filepath.Join(root, "good", "skills", "alpha")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("解析得了的路径上的链接应已移除：%v", err)
	}
	if got := readConfigSources(t, store); len(got) != 0 {
		t.Fatalf("sources：%v", got)
	}
}

// 枚举字段的取值在读 YAML 时就校验（不认识的取值必须报错，不能等到写入方
// 静默认错）：读不出可逐条判断的文档，也就没有可定位、可删除的条目。
func TestUnknownEnumeratedValueMakesDocumentUnreadable(t *testing.T) {
	assertUnreadable := func(t *testing.T, store *WorkspaceConfigStore, reason string) {
		t.Helper()
		document, err := store.LoadDocument()
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		if document.Config != nil {
			t.Fatal("读不出可逐条判断的文档时没有条目可显示")
		}
		if document.Validation.Valid || len(document.Validation.Problems) != 1 {
			t.Fatalf("应只报一条问题：%+v", document.Validation)
		}
		problem := document.Validation.Problems[0]
		if problem.Kind != "" || problem.ID != "" || !strings.Contains(problem.Message, reason) {
			t.Fatalf("问题应不属于任何条目并带上原因：%+v", problem)
		}
	}

	t.Run("来源类型", func(t *testing.T) {
		store, root := newTestStore(t, "config-unknown-source-type")
		writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_paths:
  good:
    dir: %s
skill_sources:
  - id: weird
    type: ftp
    root_path: %s
`, filepath.Join(root, "good", "skills"), filepath.Join(root, "weird")))
		assertUnreadable(t, store, "未知 skill source type：ftp")
	})

	t.Run("MCP 路径格式", func(t *testing.T) {
		store, root := newTestStore(t, "config-unknown-mcp-path-type")
		writeFileT(t, store.ConfigPath(), fmt.Sprintf(`mcp_paths:
  weird:
    config_path: %s
    config_prefix: mcpServers
    config_type: unknown-format
`, filepath.Join(root, "weird.json")))
		assertUnreadable(t, store, "未知 config_type：unknown-format")
	})
}

func TestDeleteSkillSourceRemovesInvalidEntry(t *testing.T) {
	store, root := newTestStore(t, "config-delete-broken-source")
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_paths:
  good:
    dir: %s
skill_sources:
  - id: good
    type: local
    root_path: %s
  - id: broken
    type: local
    root_path: ""
`, filepath.Join(root, "good", "skills"), filepath.Join(root, "source")))

	document, err := store.LoadDocument()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := []ConfigProblem{{Kind: ConfigEntrySkillSource, ID: "broken", Message: "路径不能为空。"}}
	if !reflect.DeepEqual(document.Validation.Problems, want) {
		t.Fatalf("问题条目：%+v", document.Validation.Problems)
	}

	// 它自己解析不了（没有可用的来源根）：不清理链接，登记照删。
	if _, err := DeleteSkillSourceInner(store, "broken"); err != nil {
		t.Fatalf("问题条目本身应可删除：%v", err)
	}
	if got := readConfigSources(t, store); !equalStrings(got, []string{"good"}) {
		t.Fatalf("sources：%v", got)
	}
}

func TestDeleteSkillSourcesBatchIgnoresInvalidEntries(t *testing.T) {
	store, _ := newTestStore(t, "config-delete-sources-batch")
	writeFileT(t, store.ConfigPath(), `skill_paths:
  broken:
    dir: ""
skill_sources:
  - id: a
    type: local
    root_path: /tmp/a
  - id: b
    type: local
    root_path: /tmp/b
  - id: keep
    type: local
    root_path: /tmp/keep
`)

	if err := DeleteSkillSourcesInner(store, []string{"a", "b"}); err != nil {
		t.Fatalf("批量删除不该被问题条目挡住：%v", err)
	}
	if got := readConfigSources(t, store); !equalStrings(got, []string{"keep"}) {
		t.Fatalf("sources：%v", got)
	}
}

// 重复的条目带名字，界面上可删：按名字删除时同名的登记一并移除，不留一条
// 继续重复。
func TestDeleteRemovesDuplicateRegistrationsTogether(t *testing.T) {
	t.Run("来源 id 重复", func(t *testing.T) {
		store, root := newTestStore(t, "config-delete-duplicate-source")
		writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_sources:
  - id: twin
    type: local
    root_path: %s
  - id: twin
    type: local
    root_path: %s
`, filepath.Join(root, "first"), filepath.Join(root, "second")))

		document, err := store.LoadDocument()
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		want := []ConfigProblem{{Kind: ConfigEntrySkillSource, ID: "twin", Message: "skill source id 重复：twin"}}
		if !reflect.DeepEqual(document.Validation.Problems, want) {
			t.Fatalf("问题条目：%+v", document.Validation.Problems)
		}

		if _, err := DeleteSkillSourceInner(store, "twin"); err != nil {
			t.Fatalf("按名字删除：%v", err)
		}
		if got := readConfigSources(t, store); len(got) != 0 {
			t.Fatalf("同名登记应一并移除：%v", got)
		}
	})

	t.Run("MCP 名字重复", func(t *testing.T) {
		store, _ := newTestStore(t, "config-delete-duplicate-mcp")
		writeFileT(t, store.ConfigPath(), "mcps:\n"+stdioMcp("twin", "node")+stdioMcp("twin", "node"))

		if _, err := DeleteWorkspaceMCPInner(store, "twin"); err != nil {
			t.Fatalf("按名字删除：%v", err)
		}
		rawContent := readFileT(t, store.ConfigPath())
		var raw RawManagerConfig
		if err := unmarshalRawManagerConfig(rawContent, &raw); err != nil {
			t.Fatalf("parse: %v", err)
		}
		if len(raw.Mcps) != 0 {
			t.Fatalf("同名登记应一并移除：%+v", raw.Mcps)
		}
	})
}

func TestUnreadableYamlYieldsSingleDocumentProblem(t *testing.T) {
	store, _ := newTestStore(t, "config-unreadable")
	writeFileT(t, store.ConfigPath(), "skill_paths: [oops\n")

	document, err := store.LoadDocument()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if document.Config != nil {
		t.Fatal("YAML 读不出来时没有条目可显示")
	}
	if document.Validation.Valid || len(document.Validation.Problems) != 1 {
		t.Fatalf("应只报一条问题：%+v", document.Validation)
	}
	problem := document.Validation.Problems[0]
	if problem.Kind != "" || problem.ID != "" || problem.Message == "" {
		t.Fatalf("读不出来的问题不属于任何条目：%+v", problem)
	}
}

func TestStrictReadsStillRejectInvalidEntries(t *testing.T) {
	store, _ := storeWithBrokenSkillPath(t, "config-strict-read")

	// 锁外的盘面读入口：照旧整份报错并点名第一条问题。
	_, err := store.Parse()
	if err == nil || !strings.Contains(err.Error(), "技能路径 broken 的 dir 不能为空。") {
		t.Fatalf("parse：%v", err)
	}

	// 锁内要动盘面的命令（MCP 改名要改各路径配置文件）同样报第一条问题。
	claudeConfig := filepath.Join(filepath.Dir(store.ConfigPath()), "claude.json")
	writeFileT(t, store.ConfigPath(), readFileT(t, store.ConfigPath())+fmt.Sprintf(`mcp_paths:
  claude:
    config_path: %s
    config_prefix: mcpServers
    config_type: common
mcps:
%s`, claudeConfig, stdioMcp("srv", "node")))
	_, err = UpdateWorkspaceMCPInner(store, "srv", RawMcpConfig{
		Name:      "renamed",
		Transport: TransportStdio,
		Command:   strPtr("node"),
	})
	if err == nil || !strings.Contains(err.Error(), "技能路径 broken 的 dir 不能为空。") {
		t.Fatalf("rename：%v", err)
	}

	// 只改登记、不动盘面的更新不需要解析，照常成立。
	if _, err := UpdateWorkspaceMCPInner(store, "srv", RawMcpConfig{
		Name:      "srv",
		Transport: TransportStdio,
		Command:   strPtr("node2"),
	}); err != nil {
		t.Fatalf("只改登记的更新不该被问题条目挡住：%v", err)
	}

	// MCP 同步要写各路径的配置文件：同样整份报错并点名。
	_, err = SyncMcpsToPathsInner(store, McpSyncInput{})
	if err == nil || !strings.Contains(err.Error(), "技能路径 broken 的 dir 不能为空。") {
		t.Fatalf("sync：%v", err)
	}
}
