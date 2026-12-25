// skill_paths_test.go：路径优先读模型（卡片摘要/弹窗内容/单条移除）与来源侧
// 批量预演的边界。真实目录删除是新的破坏面，拒绝分支与直接子目录口径都在
// 这里钉住。
package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reins/internal/support"
	"reins/internal/testsupport"
)

func writeSkillPathsConfig(t *testing.T, store *WorkspaceConfigStore, content string) {
	t.Helper()
	writeFileT(t, store.ConfigPath(), content)
}

func overviewByName(t *testing.T, overviews []SkillPathOverview, name string) SkillPathOverview {
	t.Helper()
	for _, overview := range overviews {
		if overview.Name == name {
			return overview
		}
	}
	t.Fatalf("技能路径 %s 不在摘要里：%+v", name, overviews)
	return SkillPathOverview{}
}

func TestSkillPathOverviewCountsLinksAndExternalSkills(t *testing.T) {
	root := testsupport.TestDir(t, "skill-path-overview")
	sourceRoot := filepath.Join(root, "source")
	pathDir := filepath.Join(root, "target", "skills")
	aliasDir := filepath.Join(root, "alias", "skills")
	unmanagedRoot := filepath.Join(root, "unmanaged")

	writeTestSkill(t, sourceRoot, "linked")
	writeTestSkill(t, sourceRoot, "excluded")
	writeTestSkill(t, sourceRoot, "removed")
	writeTestSkill(t, unmanagedRoot, "external")
	writeTestSkill(t, pathDir, "manual", "---\ndescription: Manual skill\n---\n")
	if err := os.MkdirAll(filepath.Join(pathDir, "plain"), 0o777); err != nil {
		t.Fatalf("mkdir plain: %v", err)
	}
	writeFileT(t, filepath.Join(pathDir, "file.txt"), "x")
	if err := os.MkdirAll(filepath.Dir(aliasDir), 0o777); err != nil {
		t.Fatalf("mkdir alias parent: %v", err)
	}

	mustSymlink(t, filepath.Join(sourceRoot, "linked"), filepath.Join(pathDir, "linked"))
	mustSymlink(t, filepath.Join(sourceRoot, "excluded"), filepath.Join(pathDir, "excluded"))
	mustSymlink(t, filepath.Join(sourceRoot, "removed"), filepath.Join(pathDir, "removed"))
	mustSymlink(t, filepath.Join(unmanagedRoot, "external"), filepath.Join(pathDir, "external"))
	mustSymlink(t, pathDir, aliasDir)
	if err := os.RemoveAll(filepath.Join(sourceRoot, "removed")); err != nil {
		t.Fatalf("remove source skill: %v", err)
	}

	store, _ := newTestStore(t, "skill-path-overview-store")
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  codex:
    dir: %s
  alias:
    dir: %s
skill_sources:
  - id: src
    type: local
    root_path: %s
    include_name_patterns: ["linked"]
`, pathDir, aliasDir, sourceRoot))

	state, err := WorkspaceStateInner(store)
	if err != nil {
		t.Fatalf("WorkspaceStateInner: %v", err)
	}
	if state.SkillPathOverviewErr != "" {
		t.Fatalf("摘要扫描不应失败：%s", state.SkillPathOverviewErr)
	}
	overviews := state.SkillPathOverviews
	codex := overviewByName(t, overviews, "codex")
	if !codex.DirExists || codex.DirLinkTarget != nil || codex.LinkedPathID != nil {
		t.Fatalf("codex 元信息：%+v", codex)
	}
	if codex.InstalledCount != 1 || codex.PendingCleanupCount != 2 || codex.ExternalCount != 2 {
		t.Fatalf("codex 计数：installed=%d pending=%d external=%d", codex.InstalledCount, codex.PendingCleanupCount, codex.ExternalCount)
	}
	alias := overviewByName(t, overviews, "alias")
	if alias.DirLinkTarget == nil || alias.LinkedPathID == nil || *alias.LinkedPathID != "codex" {
		t.Fatalf("alias 归属：%+v", alias)
	}
	if alias.InstalledCount != 0 || alias.PendingCleanupCount != 0 || alias.ExternalCount != 0 {
		t.Fatalf("别名路径不应重复计数：%+v", alias)
	}
	// 来源关联计数与来源更新预演同口径：别名路径不参与，src 只计 codex 一条。
	if len(state.Document.Config.SkillSources) != 1 {
		t.Fatalf("来源视图：%+v", state.Document.Config.SkillSources)
	}
	count := state.Document.Config.SkillSources[0].AssociatedPathCount
	if count == nil || *count != 1 {
		t.Fatalf("别名路径不应计入来源关联计数：%+v", count)
	}
}

// 断链链接的目标带别名组件（解析出的原拼写与真实目录拼写不同）时，仍要按
// 规范化后的祖先认出归属：State=SourceMissed、SourcePath 是真实目录拼写。
// 守住枚举出口的那次断链回退规范化（决策记录
// 2026-12-25-link-resolution-normalize-once）。规范化是否穿透祖先由平台的
// EvalSymlinks 能力决定（macOS /var → /private/var 场景）；Windows 的
// junction 组件 EvalSymlinks 不重写，场景不可表达，探测后跳过。
func TestBrokenLinkThroughAliasAncestorClassifiesAsSourceMissed(t *testing.T) {
	root := testsupport.TestDir(t, "broken-link-alias-ancestor")
	realRoot := filepath.Join(root, "real")
	sourceRoot := filepath.Join(realRoot, "source")
	aliasRoot := filepath.Join(root, "alias")
	pathDir := filepath.Join(root, "target", "skills")

	writeTestSkill(t, sourceRoot, "alpha")
	if err := os.MkdirAll(filepath.Dir(pathDir), 0o777); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	mustSymlink(t, realRoot, aliasRoot)
	mustSymlink(t, filepath.Join(sourceRoot, "alpha"), filepath.Join(pathDir, "alpha"))
	// 断链：alias/source/gone 不存在（alias 本身是指向 real 的 junction）。
	mustSymlink(t, filepath.Join(aliasRoot, "source", "gone"), filepath.Join(pathDir, "gone"))

	resolvedAlias, err := support.Canonicalize(aliasRoot)
	if err != nil {
		t.Fatalf("canonicalize alias: %v", err)
	}
	if strings.EqualFold(resolvedAlias, aliasRoot) {
		t.Skipf("平台不解析该链接形态的祖先（resolved=%q），规范化穿透场景不可表达", resolvedAlias)
	}

	store, _ := newTestStore(t, "broken-link-alias-store")
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  codex:
    dir: %s
skill_sources:
  - id: src
    type: local
    root_path: %s
`, pathDir, sourceRoot))

	state, err := WorkspaceStateInner(store)
	if err != nil {
		t.Fatalf("WorkspaceStateInner: %v", err)
	}
	codex := overviewByName(t, state.SkillPathOverviews, "codex")
	if codex.InstalledCount != 1 || codex.PendingCleanupCount != 1 || codex.ExternalCount != 0 {
		t.Fatalf("存活链接计已装、断链接认归属计待清理：%+v", codex)
	}

	content, err := BuildSkillPathContent(store, "codex")
	if err != nil {
		t.Fatalf("BuildSkillPathContent: %v", err)
	}
	byName := map[string]SkillLinkAssociation{}
	for _, link := range content.Links {
		byName[link.SkillName] = link
	}
	gone, ok := byName["gone"]
	if !ok {
		t.Fatalf("断链应在内容里：%+v", content.Links)
	}
	if gone.State != LinkStateSourceMissed {
		t.Fatalf("断链应认出归属（SourceMissed）而不是未受管：%+v", gone)
	}
	if gone.SourcePath != support.DisplayPath(joinPath(joinPath(resolvedAlias, "source"), "gone")) {
		t.Fatalf("SourcePath 应是真实目录拼写：%+v", gone)
	}
}

func TestSkillPathContentReportsLinksAndExternalSkills(t *testing.T) {
	root := testsupport.TestDir(t, "skill-path-content")
	sourceRoot := filepath.Join(root, "source")
	pathDir := filepath.Join(root, "target", "skills")
	unmanagedRoot := filepath.Join(root, "unmanaged")
	writeTestSkill(t, sourceRoot, "linked")
	writeTestSkill(t, unmanagedRoot, "external")
	writeTestSkill(t, pathDir, "manual", "---\ndescription: Manual skill\n---\n")
	// 分类目录里的嵌套技能不算直接子目录外部技能：只读、不进入删除面。
	writeTestSkill(t, pathDir, filepath.Join("category", "nested"))
	if err := os.MkdirAll(filepath.Dir(pathDir), 0o777); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	mustSymlink(t, filepath.Join(sourceRoot, "linked"), filepath.Join(pathDir, "linked"))
	mustSymlink(t, filepath.Join(unmanagedRoot, "external"), filepath.Join(pathDir, "external"))

	store, _ := newTestStore(t, "skill-path-content-store")
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  codex:
    dir: %s
skill_sources:
  - id: src
    type: local
    root_path: %s
    include_name_patterns: ["linked"]
`, pathDir, sourceRoot))

	content, err := BuildSkillPathContent(store, "codex")
	if err != nil {
		t.Fatalf("BuildSkillPathContent: %v", err)
	}
	if content.Name != "codex" || !content.DirExists || content.DirLinkTarget != nil {
		t.Fatalf("内容元信息：%+v", content)
	}
	if len(content.Links) != 2 {
		t.Fatalf("链接数量：%+v", content.Links)
	}
	if len(content.ExternalSkills) != 1 || content.ExternalSkills[0].Name != "manual" {
		t.Fatalf("外部技能：%+v", content.ExternalSkills)
	}
	if content.ExternalSkills[0].Description == nil || *content.ExternalSkills[0].Description != "Manual skill" {
		t.Fatalf("外部技能描述：%+v", content.ExternalSkills[0])
	}
}

func TestRemoveSkillPathEntryRemovesLinkAndExternalSkill(t *testing.T) {
	root := testsupport.TestDir(t, "skill-path-remove-entry")
	sourceRoot := filepath.Join(root, "source")
	pathDir := filepath.Join(root, "target", "skills")
	otherDir := filepath.Join(pathDir, "guarded")
	writeTestSkill(t, sourceRoot, "alpha")
	writeTestSkill(t, pathDir, "manual")
	writeTestSkill(t, pathDir, "guarded")
	if err := os.MkdirAll(filepath.Join(pathDir, "plain"), 0o777); err != nil {
		t.Fatalf("mkdir plain: %v", err)
	}
	writeFileT(t, filepath.Join(pathDir, "file.txt"), "x")
	mustSymlink(t, filepath.Join(sourceRoot, "alpha"), filepath.Join(pathDir, "alpha"))

	store, _ := newTestStore(t, "skill-path-remove-entry-store")
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  codex:
    dir: %s
  other:
    dir: %s
skill_sources:
  - id: src
    type: local
    root_path: %s
`, pathDir, otherDir, sourceRoot))

	if _, err := RemoveSkillPathEntryInner(store, "codex", "alpha", SkillPathEntryLink); err != nil {
		t.Fatalf("移除链接：%v", err)
	}
	assertLinkMissing(t, filepath.Join(pathDir, "alpha"))
	if _, err := os.Stat(filepath.Join(sourceRoot, "alpha", "SKILL.md")); err != nil {
		t.Fatalf("来源内容应完好：%v", err)
	}

	if _, err := RemoveSkillPathEntryInner(store, "codex", "manual", SkillPathEntryExternalSkill); err != nil {
		t.Fatalf("移除外部技能：%v", err)
	}
	if _, err := os.Lstat(filepath.Join(pathDir, "manual")); !os.IsNotExist(err) {
		t.Fatalf("外部技能目录应删除：%v", err)
	}

	if _, err := RemoveSkillPathEntryInner(store, "codex", "plain", SkillPathEntryExternalSkill); err == nil {
		t.Fatal("普通目录必须被拒绝")
	}
	if info, err := os.Stat(filepath.Join(pathDir, "plain")); err != nil || !info.IsDir() {
		t.Fatalf("普通目录应完好：%v", err)
	}
	if _, err := RemoveSkillPathEntryInner(store, "codex", "file.txt", SkillPathEntryExternalSkill); err == nil {
		t.Fatal("普通文件必须被拒绝")
	}
	if _, err := RemoveSkillPathEntryInner(store, "codex", "../escape", SkillPathEntryLink); err == nil {
		t.Fatal("越界条目名必须被拒绝")
	}

	// guarded 同时是另一条技能路径的目录：删除它会让另一条路径消失。
	if _, err := RemoveSkillPathEntryInner(store, "codex", "guarded", SkillPathEntryExternalSkill); err == nil {
		t.Fatal("另一条技能路径的目录必须被拒绝")
	}
	if info, err := os.Stat(filepath.Join(pathDir, "guarded")); err != nil || !info.IsDir() {
		t.Fatalf("受保护目录应完好：%v", err)
	}
}

func TestRemoveExternalSkillRejectsNestedConfiguredPath(t *testing.T) {
	root := testsupport.TestDir(t, "skill-path-remove-nested")
	pathDir := filepath.Join(root, "target", "skills")
	nestedDir := filepath.Join(pathDir, "parent", "nested")
	writeTestSkill(t, pathDir, "parent")
	if err := os.MkdirAll(nestedDir, 0o777); err != nil {
		t.Fatalf("mkdir nested: %v", err)
	}

	store, _ := newTestStore(t, "skill-path-remove-nested-store")
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  codex:
    dir: %s
  nested:
    dir: %s
`, pathDir, nestedDir))

	if _, err := RemoveSkillPathEntryInner(store, "codex", "parent", SkillPathEntryExternalSkill); err == nil {
		t.Fatal("包含另一条技能路径的目录必须被拒绝")
	}
	if info, err := os.Stat(filepath.Join(pathDir, "parent")); err != nil || !info.IsDir() {
		t.Fatalf("父目录应完好：%v", err)
	}
}

func TestInspectSkillPathDirStates(t *testing.T) {
	root := testsupport.TestDir(t, "inspect-skill-path-dir-states")
	readyDir := filepath.Join(root, "ready")
	if err := os.MkdirAll(readyDir, 0o777); err != nil {
		t.Fatalf("mkdir ready: %v", err)
	}
	if state, _ := inspectSkillPathDir(readyDir, SkillDirLink{}); state != SkillPathDirReady {
		t.Fatalf("ready state：%s", state)
	}

	missingDir := filepath.Join(root, "missing")
	if state, _ := inspectSkillPathDir(missingDir, SkillDirLink{}); state != SkillPathDirMissing {
		t.Fatalf("missing state：%s", state)
	}

	filePath := filepath.Join(root, "not-a-dir")
	writeFileT(t, filePath, "x")
	if state, _ := inspectSkillPathDir(filePath, SkillDirLink{}); state != SkillPathDirNotDirectory {
		t.Fatalf("file state：%s", state)
	}

	aliasDir := filepath.Join(root, "alias")
	mustSymlink(t, readyDir, aliasDir)
	target, err := readDirectoryLinkTarget(aliasDir)
	if err != nil || target == nil {
		t.Fatalf("read alias target: %v", err)
	}
	aliasLink := SkillDirLink{IsLink: true, LinkTarget: *target}
	if state, _ := inspectSkillPathDir(aliasDir, aliasLink); state != SkillPathDirAlias {
		t.Fatalf("alias state：%s", state)
	}

	brokenDir := filepath.Join(root, "broken")
	mustSymlink(t, filepath.Join(root, "gone"), brokenDir)
	brokenTarget, err := readDirectoryLinkTarget(brokenDir)
	if err != nil || brokenTarget == nil {
		t.Fatalf("read broken alias target: %v", err)
	}
	brokenLink := SkillDirLink{IsLink: true, LinkTarget: *brokenTarget}
	if state, _ := inspectSkillPathDir(brokenDir, brokenLink); state != SkillPathDirBrokenLink {
		t.Fatalf("broken link state：%s", state)
	}
}

func TestRemoveSkillPathEntryRejectsAliasPath(t *testing.T) {
	root := testsupport.TestDir(t, "skill-path-remove-alias")
	sourceRoot := filepath.Join(root, "source")
	pathDir := filepath.Join(root, "target", "skills")
	aliasDir := filepath.Join(root, "alias", "skills")
	writeTestSkill(t, sourceRoot, "alpha")
	if err := os.MkdirAll(pathDir, 0o777); err != nil {
		t.Fatalf("mkdir path dir: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(aliasDir), 0o777); err != nil {
		t.Fatalf("mkdir alias parent: %v", err)
	}
	mustSymlink(t, filepath.Join(sourceRoot, "alpha"), filepath.Join(pathDir, "alpha"))
	mustSymlink(t, pathDir, aliasDir)

	store, _ := newTestStore(t, "skill-path-remove-alias-store")
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  codex:
    dir: %s
  alias:
    dir: %s
skill_sources:
  - id: src
    type: local
    root_path: %s
`, pathDir, aliasDir, sourceRoot))

	if _, err := RemoveSkillPathEntryInner(store, "alias", "alpha", SkillPathEntryLink); err == nil {
		t.Fatal("别名路径的移除必须被拒绝")
	}
	if _, err := os.Lstat(filepath.Join(pathDir, "alpha")); err != nil {
		t.Fatalf("链接应完好：%v", err)
	}
}

func TestPreviewSourceAssociatedRemovalListsLinksAndSkipsAlias(t *testing.T) {
	root := testsupport.TestDir(t, "source-associated-removal")
	sourceRoot := filepath.Join(root, "source")
	pathDir := filepath.Join(root, "target", "skills")
	aliasDir := filepath.Join(root, "alias", "skills")
	writeTestSkill(t, sourceRoot, "alpha")
	writeTestSkill(t, sourceRoot, "beta")
	if err := os.MkdirAll(pathDir, 0o777); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(aliasDir), 0o777); err != nil {
		t.Fatalf("mkdir alias parent: %v", err)
	}
	mustSymlink(t, filepath.Join(sourceRoot, "alpha"), filepath.Join(pathDir, "alpha"))
	mustSymlink(t, filepath.Join(sourceRoot, "beta"), filepath.Join(pathDir, "beta"))
	mustSymlink(t, pathDir, aliasDir)

	store, _ := newTestStore(t, "source-associated-removal-store")
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  codex:
    dir: %s
  alias:
    dir: %s
skill_sources:
  - id: src
    type: local
    root_path: %s
`, pathDir, aliasDir, sourceRoot))

	preview, err := PreviewSourceAssociatedRemovalInner(store, "src")
	if err != nil {
		t.Fatalf("PreviewSourceAssociatedRemovalInner: %v", err)
	}
	if len(preview.Paths) != 1 || preview.Paths[0].PathID != "codex" || len(preview.Paths[0].Links) != 2 {
		t.Fatalf("移除预演：%+v", preview.Paths)
	}
	if len(preview.Warnings) == 0 || !strings.Contains(strings.Join(preview.Warnings, "\n"), "alias") {
		t.Fatalf("别名警告：%+v", preview.Warnings)
	}
}
