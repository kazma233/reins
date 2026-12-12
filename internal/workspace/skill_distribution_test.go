// skill_distribution_test.go：分发计划的接口测试。预演与执行共用同一份计算，
// 这里只从两条入口的命令面断言可观察行为：预演计数与执行回执对得上、冲突与
// 别名的跳过、失败单元不中断其余单元、同名竞争整份拒绝、执行不拉取。
package workspace

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// associatedFixture：来源侧更新的标准盘面。来源 src 匹配 alpha、gamma（beta 被
// include patterns 排除）：
//   - p1 已装 alpha、beta：刷新 1、净移除 1、新增 1；
//   - p2 已装 alpha，gamma 的位置是同名真实目录：整条冲突跳过；
//   - p3 只关联了别的来源：不在计划里；
//   - p4 已装 alpha：刷新 1、新增 1；
//   - alias 是 p1 的别名路径。
type associatedFixture struct {
	store      *WorkspaceConfigStore
	sourceRoot string
	p1Dir      string
	p2Dir      string
	p3Dir      string
	p4Dir      string
	aliasDir   string
}

func newAssociatedPathsFixture(t *testing.T) associatedFixture {
	t.Helper()
	root := testsupportTestDir(t, "source-associated")
	sourceRoot := filepath.Join(root, "source")
	otherRoot := filepath.Join(root, "other-source")
	fixture := associatedFixture{
		sourceRoot: sourceRoot,
		p1Dir:      filepath.Join(root, "p1", "skills"),
		p2Dir:      filepath.Join(root, "p2", "skills"),
		p3Dir:      filepath.Join(root, "p3", "skills"),
		p4Dir:      filepath.Join(root, "p4", "skills"),
		aliasDir:   filepath.Join(root, "alias", "skills"),
	}

	writeTestSkill(t, sourceRoot, "alpha")
	writeTestSkill(t, sourceRoot, "beta")
	writeTestSkill(t, sourceRoot, "gamma")
	writeTestSkill(t, otherRoot, "delta")
	for _, dir := range []string{fixture.p1Dir, fixture.p2Dir, fixture.p3Dir, fixture.p4Dir, filepath.Dir(fixture.aliasDir)} {
		if err := os.MkdirAll(dir, 0o777); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	mustSymlink(t, filepath.Join(sourceRoot, "alpha"), filepath.Join(fixture.p1Dir, "alpha"))
	mustSymlink(t, filepath.Join(sourceRoot, "beta"), filepath.Join(fixture.p1Dir, "beta"))
	mustSymlink(t, filepath.Join(sourceRoot, "alpha"), filepath.Join(fixture.p2Dir, "alpha"))
	writeTestSkill(t, fixture.p2Dir, "gamma")
	mustSymlink(t, filepath.Join(otherRoot, "delta"), filepath.Join(fixture.p3Dir, "delta"))
	mustSymlink(t, filepath.Join(sourceRoot, "alpha"), filepath.Join(fixture.p4Dir, "alpha"))
	mustSymlink(t, fixture.p1Dir, fixture.aliasDir)

	store, _ := newTestStore(t, "source-associated-store")
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  p1:
    dir: %s
  p2:
    dir: %s
  p3:
    dir: %s
  p4:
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
`, fixture.p1Dir, fixture.p2Dir, fixture.p3Dir, fixture.p4Dir, fixture.aliasDir, sourceRoot, otherRoot))
	fixture.store = store
	return fixture
}

func previewPathByID(t *testing.T, preview *SourceAssociatedUpdatePreview, pathID string) SourceAssociatedUpdatePath {
	t.Helper()
	for _, path := range preview.Paths {
		if path.PathID == pathID {
			return path
		}
	}
	t.Fatalf("预演里没有路径 %s：%+v", pathID, preview.Paths)
	return SourceAssociatedUpdatePath{}
}

func receiptByPath(t *testing.T, receipts []SkillDistributionReceipt, pathID string) SkillDistributionReceipt {
	t.Helper()
	for _, receipt := range receipts {
		if receipt.PathID == pathID {
			return receipt
		}
	}
	t.Fatalf("回执里没有路径 %s：%+v", pathID, receipts)
	return SkillDistributionReceipt{}
}

func assertSkillLink(t *testing.T, destination string, sourceDir string) {
	t.Helper()
	linked, err := readSkillDirLink(destination)
	if err != nil {
		t.Fatalf("readSkillDirLink(%s): %v", destination, err)
	}
	if linked == nil || *linked != linkTarget(t, sourceDir) {
		t.Fatalf("%s 应指向 %s：%+v", destination, sourceDir, linked)
	}
}

// 预演与执行是同一份分发计划：预演报的计数必须与执行回执对得上——写入数 =
// 新增 + 刷新，移除数 = 净移除 + 刷新；盘上结果与之一致。
func TestSourceUpdatePreviewCountsMatchExecution(t *testing.T) {
	fixture := newAssociatedPathsFixture(t)

	preview, err := PreviewSourceAssociatedUpdateInner(fixture.store, "src")
	if err != nil {
		t.Fatalf("PreviewSourceAssociatedUpdateInner: %v", err)
	}
	p1 := previewPathByID(t, preview, "p1")
	if p1.SkipReason != "" || p1.AddCount != 1 || p1.RemoveCount != 1 || p1.RefreshCount != 1 {
		t.Fatalf("p1 预演：%+v", p1)
	}

	receipts, err := UpdateSourceAssociatedInner(fixture.store, "src")
	if err != nil {
		t.Fatalf("UpdateSourceAssociatedInner: %v", err)
	}
	applied := receiptByPath(t, receipts, "p1")
	if applied.Status != SkillDistributionApplied {
		t.Fatalf("p1 应回执 applied：%+v", applied)
	}
	if len(applied.Applied) != p1.AddCount+p1.RefreshCount {
		t.Fatalf("写入数应等于 新增 + 刷新：%+v", applied)
	}
	if len(applied.Removed) != p1.RemoveCount+p1.RefreshCount {
		t.Fatalf("移除数应等于 净移除 + 刷新：%+v", applied)
	}

	assertSkillLink(t, filepath.Join(fixture.p1Dir, "alpha"), filepath.Join(fixture.sourceRoot, "alpha"))
	assertSkillLink(t, filepath.Join(fixture.p1Dir, "gamma"), filepath.Join(fixture.sourceRoot, "gamma"))
	assertLinkMissing(t, filepath.Join(fixture.p1Dir, "beta"))
}

func TestSourceUpdateSkipsConflictsAndAliases(t *testing.T) {
	fixture := newAssociatedPathsFixture(t)

	preview, err := PreviewSourceAssociatedUpdateInner(fixture.store, "src")
	if err != nil {
		t.Fatalf("PreviewSourceAssociatedUpdateInner: %v", err)
	}
	if len(preview.Paths) != 4 {
		t.Fatalf("只应包含关联路径：%+v", preview.Paths)
	}
	if _, ok := previewPathsByID(preview)["p3"]; ok {
		t.Fatalf("未关联路径不应出现：%+v", preview.Paths)
	}
	p2 := previewPathByID(t, preview, "p2")
	if p2.SkipReason != SourceAssociatedSkipConflict || len(p2.Conflicts) != 1 || p2.Conflicts[0].SkillName != "gamma" {
		t.Fatalf("p2 冲突预演：%+v", p2)
	}
	if alias := previewPathByID(t, preview, "alias"); alias.SkipReason != SourceAssociatedSkipAlias {
		t.Fatalf("alias 预演：%+v", alias)
	}
	if !strings.Contains(strings.Join(preview.Warnings, "\n"), "alias") {
		t.Fatalf("别名警告：%+v", preview.Warnings)
	}

	receipts, err := UpdateSourceAssociatedInner(fixture.store, "src")
	if err != nil {
		t.Fatalf("UpdateSourceAssociatedInner: %v", err)
	}
	conflicted := receiptByPath(t, receipts, "p2")
	if conflicted.Status != SkillDistributionSkipped || conflicted.SkipReason != SourceAssociatedSkipConflict {
		t.Fatalf("冲突路径应回执跳过：%+v", conflicted)
	}
	// 跳过的回执自带原因：执行与预演之间盘面漂移时，前端靠它说明这条没更新。
	if conflicted.Reason == "" || len(conflicted.Conflicts) != 1 {
		t.Fatalf("冲突跳过的回执应带原因与冲突：%+v", conflicted)
	}
	alias := receiptByPath(t, receipts, "alias")
	if alias.Status != SkillDistributionSkipped || alias.SkipReason != SourceAssociatedSkipAlias || !strings.Contains(alias.Reason, "软链接") {
		t.Fatalf("别名路径应回执跳过：%+v", alias)
	}
	// 跳过的路径一个链接都不能动：冲突位置的真实目录、其余已装链接原样保留。
	if _, err := os.Stat(filepath.Join(fixture.p2Dir, "gamma", "SKILL.md")); err != nil {
		t.Fatalf("冲突位置的真实目录应完好：%v", err)
	}
	assertSkillLink(t, filepath.Join(fixture.p2Dir, "alpha"), filepath.Join(fixture.sourceRoot, "alpha"))
	if receipt := receiptByPath(t, receipts, "p1"); receipt.Status != SkillDistributionApplied {
		t.Fatalf("p1 应照常更新：%+v", receipt)
	}
}

func previewPathsByID(preview *SourceAssociatedUpdatePreview) map[string]SourceAssociatedUpdatePath {
	byID := map[string]SourceAssociatedUpdatePath{}
	for _, path := range preview.Paths {
		byID[path.PathID] = path
	}
	return byID
}

// 某条路径落盘失败不中断其余路径：失败的路径回执 failed 并带原因，其余路径
// 照常收敛。
func TestSourceUpdateFailedPathDoesNotStopOthers(t *testing.T) {
	fixture := newAssociatedPathsFixture(t)
	realConverge := convergeSkillPath
	convergeSkillPath = func(unit *planUnit) ([]installItem, []installItem, error) {
		if unit.pathID == "p4" {
			return nil, nil, errors.New("磁盘已满")
		}
		return realConverge(unit)
	}
	t.Cleanup(func() { convergeSkillPath = realConverge })

	receipts, err := UpdateSourceAssociatedInner(fixture.store, "src")
	if err != nil {
		t.Fatalf("UpdateSourceAssociatedInner: %v", err)
	}
	failed := receiptByPath(t, receipts, "p4")
	if failed.Status != SkillDistributionFailed || failed.Reason != "磁盘已满" {
		t.Fatalf("p4 应回执失败与原因：%+v", failed)
	}
	if applied := receiptByPath(t, receipts, "p1"); applied.Status != SkillDistributionApplied {
		t.Fatalf("p1 应照常更新：%+v", applied)
	}
	assertSkillLink(t, filepath.Join(fixture.p1Dir, "gamma"), filepath.Join(fixture.sourceRoot, "gamma"))
	assertLinkMissing(t, filepath.Join(fixture.p1Dir, "beta"))
}

// 同名竞争整份拒绝：来源里两个相对路径不同的同名技能都命中匹配规则时，
// 更新会让它们互相覆盖，结果取决于顺序——预演与执行都不出计划，并列出
// 同名的技能与来源。
func TestSourceUpdateRejectsCompetingSkillNames(t *testing.T) {
	fixture := newAssociatedPathsFixture(t)
	writeTestSkill(t, fixture.sourceRoot, filepath.Join("tools", "gamma"))

	_, err := PreviewSourceAssociatedUpdateInner(fixture.store, "src")
	if err == nil || !strings.Contains(err.Error(), "同名技能冲突：gamma（src）") {
		t.Fatalf("预演应整份拒绝并列出同名技能：%v", err)
	}
	if _, err := UpdateSourceAssociatedInner(fixture.store, "src"); err == nil {
		t.Fatal("执行同样拒绝")
	}
	// 拒绝的含义是一个链接都不动。
	assertSkillLink(t, filepath.Join(fixture.p1Dir, "beta"), filepath.Join(fixture.sourceRoot, "beta"))
	assertLinkMissing(t, filepath.Join(fixture.p1Dir, "gamma"))
}

// 来源的本地内容不可读时整份拒绝。扫描对读不到的根目录返回空集合，放行的
// 话计划会把已装链接全判成净移除——预演与执行都必须报错，一个链接都不动。
func TestSourceUpdateRejectsUnreadableSourceContent(t *testing.T) {
	fixture := newAssociatedPathsFixture(t)
	if err := os.RemoveAll(fixture.sourceRoot); err != nil {
		t.Fatalf("remove source root: %v", err)
	}

	if _, err := PreviewSourceAssociatedUpdateInner(fixture.store, "src"); err == nil || !strings.Contains(err.Error(), "读取来源的本地内容失败") {
		t.Fatalf("预演应报来源不可读：%v", err)
	}
	if _, err := UpdateSourceAssociatedInner(fixture.store, "src"); err == nil {
		t.Fatal("执行同样拒绝")
	}
	for _, name := range []string{"alpha", "beta"} {
		if _, err := os.Lstat(filepath.Join(fixture.p1Dir, name)); err != nil {
			t.Fatalf("拒绝后链接 %s 应原样保留：%v", name, err)
		}
	}
}

// 执行不拉取：git 来源的缓存标记已过期时，执行仍用现有缓存——reins-last-fetch
// 不被改写，远端新提交的技能不会出现。对照：标记确实到期——预演带回 stale
// 但不拉取，拉取命令才把新提交带下来。
func TestSourceUpdateExecutionDoesNotFetch(t *testing.T) {
	_, root := newTestStore(t, "source-associated-git")
	remote := localGitRemote(t, root)
	pathDir := filepath.Join(root, "target", "skills")
	if err := os.MkdirAll(pathDir, 0o777); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = supportFromEnv(t)
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  codex:
    dir: %s
skill_sources:
  - id: git-src
    type: git
    repo: %s
`, pathDir, quoteYAML(remote)))

	if _, err := RefreshGitSkillSourceInner(context.Background(), store, "git-src"); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	cacheDir := mustGitCacheDir(t, store, remote)
	mustSymlink(t, filepath.Join(cacheDir, "alpha"), filepath.Join(pathDir, "alpha"))

	writeTestSkill(t, remote, "beta")
	gitIn(t, remote, "add", ".")
	gitIn(t, remote, "commit", "-qm", "add beta")
	markerPath := refreshMarkerPath(t, store, remote)
	stale := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(markerPath, stale, stale); err != nil {
		t.Fatalf("age marker: %v", err)
	}
	markerBefore, err := os.Stat(markerPath)
	if err != nil {
		t.Fatalf("stat marker: %v", err)
	}

	receipts, err := UpdateSourceAssociatedInner(store, "git-src")
	if err != nil {
		t.Fatalf("UpdateSourceAssociatedInner: %v", err)
	}
	if got := receiptSkillNames(receiptByPath(t, receipts, "codex").Applied); len(got) != 1 || got[0] != "alpha" {
		t.Fatalf("执行只该按现有缓存收敛：%v", got)
	}
	markerAfter, err := os.Stat(markerPath)
	if err != nil {
		t.Fatalf("stat marker: %v", err)
	}
	if !markerAfter.ModTime().Equal(markerBefore.ModTime()) {
		t.Fatalf("执行不该改写刷新标记：%v -> %v", markerBefore.ModTime(), markerAfter.ModTime())
	}
	if _, err := os.Lstat(filepath.Join(pathDir, "beta")); !os.IsNotExist(err) {
		t.Fatalf("远端新提交的技能不该在执行里出现：%v", err)
	}

	// 对照：标记确实到期了——预演如实带回 stale，但同样不拉取；把远端的新
	// 提交带下来的是拉取命令。
	preview, err := PreviewSourceAssociatedUpdateInner(store, "git-src")
	if err != nil {
		t.Fatalf("PreviewSourceAssociatedUpdateInner: %v", err)
	}
	if preview.CacheState != SkillSourceCacheStale {
		t.Fatalf("缓存已过期，预演应带回 stale：%q", preview.CacheState)
	}
	if pathExistsFollow(filepath.Join(cacheDir, "beta")) {
		t.Fatal("预演不该拉取")
	}
	if _, err := RefreshGitSkillSourceInner(context.Background(), store, "git-src"); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if !pathExistsFollow(filepath.Join(cacheDir, "beta")) {
		t.Fatal("拉取后应出现远端新提交的技能")
	}
}

// 预演只读本地缓存、不碰远端，并把缓存新鲜度带回：还没有缓存、已过期、是新
// 的三种状态下远端不可达都照常返回。打开弹窗因此不等网络，是否拉取由前端按
// 新鲜度决定。
func TestSourceAssociatedPreviewReadsLocalCacheOnly(t *testing.T) {
	_, root := newTestStore(t, "source-associated-freshness")
	remote := localGitRemote(t, root)
	pathDir := filepath.Join(root, "target", "skills")
	if err := os.MkdirAll(pathDir, 0o777); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = supportFromEnv(t)
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  codex:
    dir: %s
skill_sources:
  - id: git-src
    type: git
    repo: %s
`, pathDir, quoteYAML(remote)))

	hidden := remote + ".hidden"
	hideRemote := func() {
		t.Helper()
		if err := os.Rename(remote, hidden); err != nil {
			t.Fatalf("hide remote: %v", err)
		}
	}
	showRemote := func() {
		t.Helper()
		if err := os.Rename(hidden, remote); err != nil {
			t.Fatalf("show remote: %v", err)
		}
	}
	previewWithRemoteHidden := func(want SkillSourceCacheState) *SourceAssociatedUpdatePreview {
		t.Helper()
		hideRemote()
		defer showRemote()
		preview, err := PreviewSourceAssociatedUpdateInner(store, "git-src")
		if err != nil {
			t.Fatalf("缓存「%s」时预演不应碰远端：%v", want, err)
		}
		if preview.CacheState != want {
			t.Fatalf("缓存新鲜度：得到 %q，应为 %q（%+v）", preview.CacheState, want, preview)
		}
		return preview
	}
	cacheGitDir := func() string {
		t.Helper()
		return filepath.Join(mustGitCacheDir(t, store, remote), ".git")
	}

	// 还没有缓存：没有内容可预演，也不去 clone。
	if preview := previewWithRemoteHidden(SkillSourceCacheMissing); len(preview.Paths) != 0 {
		t.Fatalf("没有缓存时无可预演：%+v", preview.Paths)
	}
	if pathExistsFollow(cacheGitDir()) {
		t.Fatal("预演不该 clone")
	}

	if _, err := RefreshGitSkillSourceInner(context.Background(), store, "git-src"); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	mustSymlink(t, filepath.Join(mustGitCacheDir(t, store, remote), "alpha"), filepath.Join(pathDir, "alpha"))
	assertCachedPlan := func(preview *SourceAssociatedUpdatePreview) {
		t.Helper()
		if len(preview.Paths) != 1 || preview.Paths[0].PathID != "codex" || preview.Paths[0].RefreshCount != 1 {
			t.Fatalf("预演应按本地缓存给出计划：%+v", preview)
		}
	}
	assertCachedPlan(previewWithRemoteHidden(SkillSourceCacheFresh))

	// 已过期：照样按现有缓存出计划，只是带回 stale。
	stale := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(refreshMarkerPath(t, store, remote), stale, stale); err != nil {
		t.Fatalf("age marker: %v", err)
	}
	assertCachedPlan(previewWithRemoteHidden(SkillSourceCacheStale))
}

func receiptSkillNames(items []SkillSyncItem) []string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.SkillName)
	}
	return names
}

// ---------------------------------------------------------------------------
// 路径侧「管理技能」
// ---------------------------------------------------------------------------

// pathChangeFixture：路径侧的标准盘面。路径 codex 上：
//   - 来源 a：a1 已装，a2 未装；
//   - 来源 b：b1 的位置是同名真实目录（冲突），b2 已装；
//   - alias 是 codex 的别名路径；
//   - 两个来源各带一个与 a1 同名、相对路径不同的技能，用来制造同名竞争。
type pathChangeFixture struct {
	store       *WorkspaceConfigStore
	pathDir     string
	sourceARoot string
	sourceBRoot string
	aliasDir    string
}

func newPathChangeFixture(t *testing.T) pathChangeFixture {
	t.Helper()
	root := testsupportTestDir(t, "skill-path-changes")
	fixture := pathChangeFixture{
		pathDir:     filepath.Join(root, "codex", "skills"),
		sourceARoot: filepath.Join(root, "source-a"),
		sourceBRoot: filepath.Join(root, "source-b"),
		aliasDir:    filepath.Join(root, "alias", "skills"),
	}
	writeTestSkill(t, fixture.sourceARoot, "a1")
	writeTestSkill(t, fixture.sourceARoot, "a2")
	writeTestSkill(t, fixture.sourceARoot, filepath.Join("alt", "a1"))
	writeTestSkill(t, fixture.sourceBRoot, "b1")
	writeTestSkill(t, fixture.sourceBRoot, "b2")
	writeTestSkill(t, fixture.sourceBRoot, filepath.Join("dup", "a1"))
	writeTestSkill(t, fixture.sourceBRoot, filepath.Join("caps", "A1"))
	if err := os.MkdirAll(fixture.pathDir, 0o777); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	mustSymlink(t, filepath.Join(fixture.sourceARoot, "a1"), filepath.Join(fixture.pathDir, "a1"))
	writeTestSkill(t, fixture.pathDir, "b1")
	mustSymlink(t, filepath.Join(fixture.sourceBRoot, "b2"), filepath.Join(fixture.pathDir, "b2"))
	if err := os.MkdirAll(filepath.Dir(fixture.aliasDir), 0o777); err != nil {
		t.Fatalf("mkdir alias parent: %v", err)
	}
	mustSymlink(t, fixture.pathDir, fixture.aliasDir)

	store, _ := newTestStore(t, "skill-path-changes-store")
	writeSkillPathsConfig(t, store, fmt.Sprintf(`skill_paths:
  codex:
    dir: %s
  alias:
    dir: %s
skill_sources:
  - id: a
    type: local
    root_path: %s
  - id: b
    type: local
    root_path: %s
`, fixture.pathDir, fixture.aliasDir, fixture.sourceARoot, fixture.sourceBRoot))
	fixture.store = store
	return fixture
}

func pathChanges(sources ...SkillPathChangeSelection) SkillPathChangeInput {
	return SkillPathChangeInput{PathID: "codex", Sources: sources}
}

func selection(sourceID string, relativePaths ...string) SkillPathChangeSelection {
	return SkillPathChangeSelection{SourceID: sourceID, RelativePaths: relativePaths}
}

func receiptBySource(t *testing.T, receipts []SkillDistributionReceipt, sourceID string) SkillDistributionReceipt {
	t.Helper()
	for _, receipt := range receipts {
		if receipt.SourceID == sourceID {
			return receipt
		}
	}
	t.Fatalf("回执里没有来源 %s：%+v", sourceID, receipts)
	return SkillDistributionReceipt{}
}

// 路径侧预演：每个改动来源一个单元，计数与执行回执同口径（写入数 = 新增 +
// 刷新，移除数 = 净移除 + 刷新）。a 只勾 a2 = 净移除 a1、新增 a2；b 勾已装
// 的 b2 = 刷新。
func TestPathChangesPreviewCountsMatchExecution(t *testing.T) {
	fixture := newPathChangeFixture(t)
	input := pathChanges(selection("a", "a2"), selection("b", "b2"))

	preview, err := PreviewSkillPathChangesInner(fixture.store, input)
	if err != nil {
		t.Fatalf("PreviewSkillPathChangesInner: %v", err)
	}
	wantCounts := [][]int{{1, 1, 0}, {0, 0, 1}}
	if len(preview.Sources) != len(wantCounts) {
		t.Fatalf("预演应逐来源给出：%+v", preview.Sources)
	}
	for i, predicted := range preview.Sources {
		if len(predicted.Conflicts) != 0 || predicted.AddCount != wantCounts[i][0] || predicted.RemoveCount != wantCounts[i][1] || predicted.RefreshCount != wantCounts[i][2] {
			t.Fatalf("来源 %s 预演：%+v", predicted.SourceID, predicted)
		}
	}

	receipts, err := ApplySkillPathChangesInner(fixture.store, input, nil)
	if err != nil {
		t.Fatalf("ApplySkillPathChangesInner: %v", err)
	}
	for i, predicted := range preview.Sources {
		receipt := receiptBySource(t, receipts, predicted.SourceID)
		if receipt.Status != SkillDistributionApplied {
			t.Fatalf("%s 应回执 applied：%+v", predicted.SourceID, receipt)
		}
		if len(receipt.Applied) != wantCounts[i][0]+wantCounts[i][2] {
			t.Fatalf("写入数应等于 新增 + 刷新：%+v", receipt)
		}
		if len(receipt.Removed) != wantCounts[i][1]+wantCounts[i][2] {
			t.Fatalf("移除数应等于 净移除 + 刷新：%+v", receipt)
		}
	}
	assertLinkMissing(t, filepath.Join(fixture.pathDir, "a1"))
	assertSkillLink(t, filepath.Join(fixture.pathDir, "a2"), filepath.Join(fixture.sourceARoot, "a2"))
}

// 路径侧预演：冲突按来源聚合，供前端一次性确认。
func TestPathChangesPreviewAggregatesConflictsPerSource(t *testing.T) {
	fixture := newPathChangeFixture(t)

	preview, err := PreviewSkillPathChangesInner(fixture.store, pathChanges(selection("a", "a1"), selection("b", "b1", "b2")))
	if err != nil {
		t.Fatalf("PreviewSkillPathChangesInner: %v", err)
	}
	if conflicts := preview.Sources[0].Conflicts; len(conflicts) != 0 {
		t.Fatalf("来源 a 不该有冲突：%+v", conflicts)
	}
	conflicted := preview.Sources[1]
	if len(conflicted.Conflicts) != 1 || conflicted.Conflicts[0].SkillName != "b1" || conflicted.Conflicts[0].PathID != "codex" {
		t.Fatalf("来源 b 的冲突应聚合在它的单元上：%+v", conflicted)
	}
}

// 计划不成立整份拒绝：跨来源、同来源不同相对路径的同名都算，拒绝时列出技能
// 与来源；勾选的相对路径越界或已不存在、同一来源出现两次同样整份拒绝。拒绝
// 的含义是一个链接都不动。
func TestPathChangesRejectInvalidPlans(t *testing.T) {
	fixture := newPathChangeFixture(t)
	cases := []struct {
		name    string
		sources []SkillPathChangeSelection
		want    string
	}{
		{"跨来源同名", []SkillPathChangeSelection{selection("a", "a1"), selection("b", "dup/a1")}, "同名技能冲突：a1（a、b）"},
		{"同名只差大小写", []SkillPathChangeSelection{selection("a", "a1"), selection("b", "caps/A1")}, "同名技能冲突：a1（a、b）"},
		{"同来源不同相对路径同名", []SkillPathChangeSelection{selection("a", "a1", "alt/a1")}, "同名技能冲突：a1（a）"},
		{"相对路径越界", []SkillPathChangeSelection{selection("a", "a1"), selection("b", "../source-a/a1")}, "不能越过来源根目录"},
		{"相对路径已不存在", []SkillPathChangeSelection{selection("a", "a1"), selection("b", "gone")}, "skill 来源目录不存在"},
		// 后一个单元会把前一个刚装好的链接当成「不再要」清掉，两条回执却都报成功。
		{"同一来源出现两次", []SkillPathChangeSelection{selection("a", "a1"), selection("a", "a2")}, "来源重复：a"},
	}
	for _, testCase := range cases {
		input := pathChanges(testCase.sources...)
		if _, err := PreviewSkillPathChangesInner(fixture.store, input); err == nil || !strings.Contains(err.Error(), testCase.want) {
			t.Fatalf("%s：预演应拒绝（%s）：%v", testCase.name, testCase.want, err)
		}
		if _, err := ApplySkillPathChangesInner(fixture.store, input, []string{"a", "b"}); err == nil {
			t.Fatalf("%s：执行同样拒绝", testCase.name)
		}
	}
	assertSkillLink(t, filepath.Join(fixture.pathDir, "a1"), filepath.Join(fixture.sourceARoot, "a1"))
	assertLinkMissing(t, filepath.Join(fixture.pathDir, "a2"))
}

// 别名路径的内容属于链接另一端，路径侧的预演与执行都拒绝。
func TestPathChangesRejectAliasPath(t *testing.T) {
	fixture := newPathChangeFixture(t)
	input := SkillPathChangeInput{PathID: "alias", Sources: []SkillPathChangeSelection{selection("a", "a2")}}

	if _, err := PreviewSkillPathChangesInner(fixture.store, input); err == nil {
		t.Fatal("别名路径的预演必须被拒绝")
	}
	if _, err := ApplySkillPathChangesInner(fixture.store, input, nil); err == nil {
		t.Fatal("别名路径的执行必须被拒绝")
	}
	assertLinkMissing(t, filepath.Join(fixture.pathDir, "a2"))
}

// 路径侧执行：未确认覆盖的来源有冲突则该来源失败、其余照常，失败来源整段
// 不落盘；确认覆盖的来源整段覆盖。
func TestPathChangesApplyRespectsOverwriteConfirmation(t *testing.T) {
	fixture := newPathChangeFixture(t)
	input := pathChanges(selection("a", "a1", "a2"), selection("b", "b1", "b2"))

	receipts, err := ApplySkillPathChangesInner(fixture.store, input, nil)
	if err != nil {
		t.Fatalf("ApplySkillPathChangesInner: %v", err)
	}
	if applied := receiptBySource(t, receipts, "a"); applied.Status != SkillDistributionApplied {
		t.Fatalf("a 应照常应用：%+v", applied)
	}
	assertSkillLink(t, filepath.Join(fixture.pathDir, "a2"), filepath.Join(fixture.sourceARoot, "a2"))
	conflicted := receiptBySource(t, receipts, "b")
	if conflicted.Status != SkillDistributionFailed || conflicted.Reason == "" {
		t.Fatalf("未确认覆盖的冲突来源应回执失败：%+v", conflicted)
	}
	if len(conflicted.Conflicts) != 1 || conflicted.Conflicts[0].SkillName != "b1" {
		t.Fatalf("失败回执应带冲突：%+v", conflicted)
	}
	// 失败来源整段不落盘：冲突位置的真实目录与已装链接都原样。
	if _, err := os.Stat(filepath.Join(fixture.pathDir, "b1", "SKILL.md")); err != nil {
		t.Fatalf("未确认覆盖时真实目录应完好：%v", err)
	}
	assertSkillLink(t, filepath.Join(fixture.pathDir, "b2"), filepath.Join(fixture.sourceBRoot, "b2"))

	receipts, err = ApplySkillPathChangesInner(fixture.store, input, []string{"b"})
	if err != nil {
		t.Fatalf("ApplySkillPathChangesInner: %v", err)
	}
	if overwritten := receiptBySource(t, receipts, "b"); overwritten.Status != SkillDistributionApplied {
		t.Fatalf("确认覆盖后应整段应用：%+v", overwritten)
	}
	assertSkillLink(t, filepath.Join(fixture.pathDir, "b1"), filepath.Join(fixture.sourceBRoot, "b1"))
	assertSkillLink(t, filepath.Join(fixture.pathDir, "b2"), filepath.Join(fixture.sourceBRoot, "b2"))
}
