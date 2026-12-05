// skill_paths_test.go：路径优先读模型（卡片摘要/弹窗内容/单条移除）与来源侧
// 批量预演的边界。真实目录删除是新的破坏面，拒绝分支与直接子目录口径都在
// 这里钉住。
package workspace

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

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

	overviews, err := BuildSkillPathOverview(store)
	if err != nil {
		t.Fatalf("BuildSkillPathOverview: %v", err)
	}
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

func TestPreviewSourceAssociatedUpdateSkipsConflictsAndAliases(t *testing.T) {
	root := testsupport.TestDir(t, "source-associated-update")
	sourceRoot := filepath.Join(root, "source")
	otherRoot := filepath.Join(root, "other-source")
	p1Dir := filepath.Join(root, "p1", "skills")
	p2Dir := filepath.Join(root, "p2", "skills")
	p3Dir := filepath.Join(root, "p3", "skills")
	aliasDir := filepath.Join(root, "alias", "skills")

	writeTestSkill(t, sourceRoot, "alpha")
	writeTestSkill(t, sourceRoot, "beta")
	writeTestSkill(t, sourceRoot, "gamma")
	writeTestSkill(t, otherRoot, "delta")
	if err := os.MkdirAll(p1Dir, 0o777); err != nil {
		t.Fatalf("mkdir p1: %v", err)
	}
	if err := os.MkdirAll(p2Dir, 0o777); err != nil {
		t.Fatalf("mkdir p2: %v", err)
	}
	if err := os.MkdirAll(p3Dir, 0o777); err != nil {
		t.Fatalf("mkdir p3: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(aliasDir), 0o777); err != nil {
		t.Fatalf("mkdir alias parent: %v", err)
	}
	mustSymlink(t, filepath.Join(sourceRoot, "alpha"), filepath.Join(p1Dir, "alpha"))
	mustSymlink(t, filepath.Join(sourceRoot, "beta"), filepath.Join(p1Dir, "beta"))
	mustSymlink(t, filepath.Join(sourceRoot, "alpha"), filepath.Join(p2Dir, "alpha"))
	writeTestSkill(t, p2Dir, "gamma") // 同名真实目录：gamma 的冲突
	mustSymlink(t, filepath.Join(otherRoot, "delta"), filepath.Join(p3Dir, "delta"))
	mustSymlink(t, p1Dir, aliasDir)

	store, _ := newTestStore(t, "source-associated-update-store")
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  p1:
    dir: %s
  p2:
    dir: %s
  p3:
    dir: %s
  alias:
    dir: %s
skill_sources:
  - id: src
    type: local
    root_path: %s
    include_name_patterns: ["alpha", "gamma"]
  - id: other
    type: local
    root_path: %s
`, p1Dir, p2Dir, p3Dir, aliasDir, sourceRoot, otherRoot))

	preview, err := PreviewSourceAssociatedUpdateInner(context.Background(), store, "src")
	if err != nil {
		t.Fatalf("PreviewSourceAssociatedUpdateInner: %v", err)
	}
	if len(preview.Skills) != 3 {
		t.Fatalf("技能快照：%+v", preview.Skills)
	}
	if len(preview.Paths) != 3 {
		t.Fatalf("只应包含关联路径：%+v", preview.Paths)
	}
	byID := map[string]SourceAssociatedUpdatePath{}
	for _, path := range preview.Paths {
		byID[path.PathID] = path
	}
	if _, ok := byID["p3"]; ok {
		t.Fatalf("未关联路径不应出现：%+v", byID)
	}
	p1 := byID["p1"]
	if p1.SkipReason != "" || p1.AddCount != 1 || p1.RemoveCount != 1 || p1.RefreshCount != 1 {
		t.Fatalf("p1 预演：%+v", p1)
	}
	p2 := byID["p2"]
	if p2.SkipReason != "conflict" || len(p2.Conflicts) != 1 || p2.Conflicts[0].SkillName != "gamma" {
		t.Fatalf("p2 冲突预演：%+v", p2)
	}
	alias := byID["alias"]
	if alias.SkipReason != "alias" {
		t.Fatalf("alias 预演：%+v", alias)
	}
	if len(preview.Warnings) == 0 || !strings.Contains(strings.Join(preview.Warnings, "\n"), "alias") {
		t.Fatalf("别名警告：%+v", preview.Warnings)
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
