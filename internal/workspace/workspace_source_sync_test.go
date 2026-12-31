// workspace_source_sync_test.go：git 来源浅克隆刷新（全局 12 小时策略、
// 单来源强制更新、发现/导入刷新标志、失败保留旧缓存）与通用 runCommand 取消行为。
package workspace

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	output, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v 失败：%v：%s", args, err, output)
	}
}

// localGitRemote：本地 git 远端：owner/repo 形态的路径保证缓存目录解析稳定
// 且各测试互不冲突。
func localGitRemote(t *testing.T, root string) string {
	t.Helper()
	return localGitRemoteNamed(t, root, "skills-repo")
}

func localGitRemoteNamed(t *testing.T, root, name string) string {
	t.Helper()
	remote := filepath.Join(root, "acme", name)
	writeTestSkill(t, remote, "alpha", "---\nname: alpha\ndescription: 本地远端\n---\n")
	// 测试显式使用 main，避免依赖本机 init.defaultBranch。
	gitIn(t, remote, "init", "-q", "-b", "main")
	gitIn(t, remote, "config", "user.email", "reins@test.local")
	gitIn(t, remote, "config", "user.name", "reins test")
	gitIn(t, remote, "add", ".")
	gitIn(t, remote, "commit", "-qm", "seed skill")
	return remote
}

// fileRepoURL：file:// URL 让 git 真正走 upload-pack 并响应 --depth 1（本地
// 裸路径会被 git 当作本地克隆而忽略 --depth）。
func fileRepoURL(path string) string {
	return "file://" + strings.ReplaceAll(path, "\\", "/")
}

func gitSourceStore(t *testing.T, root string, repo string) *WorkspaceConfigStore {
	t.Helper()
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = envOf(t)
	writeFileT(t, store.ConfigPath(), "skill_sources:\n  - id: git-src\n    type: git\n    repo: "+quoteYAML(repo)+"\n")
	return store
}

func quoteYAML(value string) string {
	// repo 路径可能含反斜杠（Windows）；YAML 双引号串最小转义够用。
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	return `"` + escaped + `"`
}

func refreshMarkerPath(t *testing.T, store *WorkspaceConfigStore, repo string) string {
	t.Helper()
	dir, err := store.GitCacheDirForRepo(repo)
	if err != nil {
		t.Fatalf("GitCacheDirForRepo: %v", err)
	}
	return filepath.Join(dir, ".git", "reins-last-fetch")
}

func TestShallowCloneRefreshCreatesShallowCacheAndForceReplaces(t *testing.T) {
	_, root := newTestStore(t, "shallow-clone-refresh")
	remote := localGitRemote(t, root)
	repo := fileRepoURL(remote)
	store := gitSourceStore(t, root, repo)

	result, err := SyncSkillSourcesInner(store, false)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if !result.Refreshed || result.FetchedAt == nil || len(result.Failed) != 0 {
		t.Fatalf("首次全局拉取结果：%+v", result)
	}
	cacheDir := mustGitCacheDir(t, store, repo)
	output, err := exec.Command("git", "-C", cacheDir, "rev-parse", "--is-shallow-repository").CombinedOutput()
	if err != nil || strings.TrimSpace(string(output)) != "true" {
		t.Fatalf("缓存应为浅克隆：err=%v out=%q", err, output)
	}
	if !pathExistsFollow(filepath.Join(cacheDir, "alpha")) {
		t.Fatal("首次浅克隆应包含 alpha")
	}
	sourceMarker := refreshMarkerPath(t, store, repo)
	if content, err := os.ReadFile(sourceMarker); err != nil || string(content) != "" {
		t.Fatalf("无 ref 时来源 marker 内容应为空：content=%q err=%v", content, err)
	}
	if content, err := os.ReadFile(skillSourcesRefreshMarkerPath(store)); err != nil || string(content) != "skills" {
		t.Fatalf("全局 marker 内容应为 skills：content=%q err=%v", content, err)
	}

	writeTestSkill(t, remote, "beta")
	gitIn(t, remote, "add", ".")
	gitIn(t, remote, "commit", "-qm", "add beta")

	// 12 小时内自动检查跳过，不碰远端也不更新缓存。
	skipped, err := SyncSkillSourcesInner(store, false)
	if err != nil {
		t.Fatalf("auto skipped: %v", err)
	}
	if skipped.Refreshed || skipped.FetchedAt == nil || len(skipped.Failed) != 0 {
		t.Fatalf("未到期应跳过：%+v", skipped)
	}
	if pathExistsFollow(filepath.Join(cacheDir, "beta")) {
		t.Fatal("未到期的自动检查不应拉取远端新提交")
	}

	// 强制拉取绕过 12 小时，重新浅克隆拿到 beta。
	forced, err := SyncSkillSourcesInner(store, true)
	if err != nil {
		t.Fatalf("force sync: %v", err)
	}
	if !forced.Refreshed || len(forced.Failed) != 0 || forced.FetchedAt == nil {
		t.Fatalf("强制全局拉取结果：%+v", forced)
	}
	if !pathExistsFollow(filepath.Join(cacheDir, "beta")) {
		t.Fatal("强制拉取后应出现远端新提交的技能")
	}
}

func TestShallowCloneUsesRequestedRef(t *testing.T) {
	_, root := newTestStore(t, "shallow-clone-ref")
	remote := localGitRemote(t, root)
	gitIn(t, remote, "checkout", "-qb", "dev")
	writeTestSkill(t, remote, "beta")
	gitIn(t, remote, "add", ".")
	gitIn(t, remote, "commit", "-qm", "dev skill")
	gitIn(t, remote, "checkout", "-q", "-")

	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = envOf(t)
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_sources:
  - id: git-src
    type: git
    repo: %s
    ref: dev
`, quoteYAML(fileRepoURL(remote))))
	if err := RefreshGitSkillSourceInner(store, "git-src"); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	cacheDir := mustGitCacheDir(t, store, fileRepoURL(remote))
	if !pathExistsFollow(filepath.Join(cacheDir, "beta")) {
		t.Fatal("按 ref 浅克隆应检出 dev 分支内容")
	}
	output, err := exec.Command("git", "-C", cacheDir, "rev-parse", "--abbrev-ref", "HEAD").CombinedOutput()
	if err != nil || strings.TrimSpace(string(output)) != "dev" {
		t.Fatalf("缓存应位于 dev 分支：err=%v out=%q", err, output)
	}
	if content, err := os.ReadFile(refreshMarkerPath(t, store, fileRepoURL(remote))); err != nil || string(content) != "dev" {
		t.Fatalf("来源 marker 内容应记录所用 ref dev：content=%q err=%v", content, err)
	}
}

func TestSyncSkillSourcesDue12HoursAndFailureRefreshesGlobalTime(t *testing.T) {
	_, root := newTestStore(t, "sync-skill-sources-due")
	remote := localGitRemote(t, root)
	repo := fileRepoURL(remote)
	store := gitSourceStore(t, root, repo)
	if _, err := SyncSkillSourcesInner(store, false); err != nil {
		t.Fatalf("initial sync: %v", err)
	}
	markerPath := skillSourcesRefreshMarkerPath(store)
	// 老化全局 marker 到 13 小时前。
	old := time.Now().Add(-13 * time.Hour)
	if err := os.Chtimes(markerPath, old, old); err != nil {
		t.Fatalf("age global marker: %v", err)
	}

	// 隐藏远端让克隆失败：全局时间仍应刷新、失败来源保留旧缓存。
	hidden := remote + ".hidden"
	if err := os.Rename(remote, hidden); err != nil {
		t.Fatalf("hide remote: %v", err)
	}
	result, err := SyncSkillSourcesInner(store, false)
	if err != nil {
		t.Fatalf("failed sync returns result: %v", err)
	}
	if !result.Refreshed || result.FetchedAt == nil || len(result.Failed) != 1 || result.Failed[0].SourceID != "git-src" {
		t.Fatalf("失败也应刷新全局时间并列出失败来源：%+v", result)
	}
	if result.Failed[0].Error == "" {
		t.Fatal("失败来源应带错误原因")
	}
	if info, err := os.Stat(markerPath); err != nil || !info.ModTime().After(old) {
		t.Fatalf("失败后全局 marker 也必须刷新：%v %v", info, err)
	}
	cacheDir := mustGitCacheDir(t, store, repo)
	if !pathExistsFollow(filepath.Join(cacheDir, "alpha")) {
		t.Fatal("失败时必须保留旧缓存内容")
	}
	// 即使全部失败，全局时间已新鲜：12 小时自动检查不再重试。
	skipped, err := SyncSkillSourcesInner(store, false)
	if err != nil {
		t.Fatalf("after failed sync: %v", err)
	}
	if skipped.Refreshed {
		t.Fatal("全局时间已刷新，自动检查不应立刻重试")
	}
	if err := os.Rename(hidden, remote); err != nil {
		t.Fatalf("restore remote: %v", err)
	}
}

func TestSyncSkillSourcesPartialFailureAndForceGlobal(t *testing.T) {
	_, root := newTestStore(t, "sync-skill-sources-partial")
	remote1 := localGitRemote(t, root)
	remote2 := localGitRemoteNamed(t, root, "other-repo")
	repo1, repo2 := fileRepoURL(remote1), fileRepoURL(remote2)
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = envOf(t)
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_sources:
  - id: s1
    type: git
    repo: %s
  - id: s2
    type: git
    repo: %s
`, quoteYAML(repo1), quoteYAML(repo2)))

	initial, err := SyncSkillSourcesInner(store, true)
	if err != nil {
		t.Fatalf("initial sync: %v", err)
	}
	if !initial.Refreshed || len(initial.Failed) != 0 {
		t.Fatalf("initial result: %+v", initial)
	}

	// s1 远端更新，s2 远端不可达：s1 更新成功、s2 失败保留旧缓存。
	writeTestSkill(t, remote1, "beta")
	gitIn(t, remote1, "add", ".")
	gitIn(t, remote1, "commit", "-qm", "add beta")
	hidden2 := remote2 + ".hidden"
	if err := os.Rename(remote2, hidden2); err != nil {
		t.Fatalf("hide remote2: %v", err)
	}
	partial, err := SyncSkillSourcesInner(store, true)
	if err != nil {
		t.Fatalf("partial sync: %v", err)
	}
	if !partial.Refreshed || partial.FetchedAt == nil || len(partial.Failed) != 1 || partial.Failed[0].SourceID != "s2" {
		t.Fatalf("部分失败结果：%+v", partial)
	}
	if !pathExistsFollow(filepath.Join(mustGitCacheDir(t, store, repo1), "beta")) {
		t.Fatal("成功来源应更新到新内容")
	}
	if !pathExistsFollow(filepath.Join(mustGitCacheDir(t, store, repo2), "alpha")) {
		t.Fatal("失败来源应保留旧缓存")
	}

	// s1 也隐藏：全部失败仍刷新全局时间。
	if err := os.Rename(remote1, remote1+".hidden"); err != nil {
		t.Fatalf("hide remote1: %v", err)
	}
	markerPath := skillSourcesRefreshMarkerPath(store)
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(markerPath, old, old); err != nil {
		t.Fatalf("age marker: %v", err)
	}
	allFailed, err := SyncSkillSourcesInner(store, true)
	if err != nil {
		t.Fatalf("all-failed sync: %v", err)
	}
	if !allFailed.Refreshed || len(allFailed.Failed) != 2 || allFailed.FetchedAt == nil {
		t.Fatalf("全部失败结果：%+v", allFailed)
	}
	if info, err := os.Stat(markerPath); err != nil || !info.ModTime().After(old) {
		t.Fatalf("全部失败也要刷新全局时间：%v %v", info, err)
	}
}

func TestRefreshGitSkillSourceOnlyUpdatesItselfAndNotGlobalTime(t *testing.T) {
	_, root := newTestStore(t, "refresh-single-source")
	remote1 := localGitRemote(t, root)
	remote2 := localGitRemoteNamed(t, root, "other-repo")
	repo1, repo2 := fileRepoURL(remote1), fileRepoURL(remote2)
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = envOf(t)
	writeFileT(t, store.ConfigPath(), fmt.Sprintf(`skill_sources:
  - id: s1
    type: git
    repo: %s
  - id: s2
    type: git
    repo: %s
  - id: local
    type: local
    root_path: /tmp/local-skills
`, quoteYAML(repo1), quoteYAML(repo2)))

	if err := RefreshGitSkillSourceInner(store, "s1"); err != nil {
		t.Fatalf("refresh s1: %v", err)
	}
	if skillSourcesLastFetchedAtMs(store) != nil {
		t.Fatal("单来源强制更新不应写全局拉取时间")
	}
	if !pathExistsFollow(filepath.Join(mustGitCacheDir(t, store, repo1), "alpha")) {
		t.Fatal("s1 应已克隆")
	}
	if pathExistsFollow(mustGitCacheDir(t, store, repo2)) {
		t.Fatal("单来源强制更新不应拉取其他来源")
	}
	if err := RefreshGitSkillSourceInner(store, "s2"); err != nil {
		t.Fatalf("refresh s2: %v", err)
	}
	if !pathExistsFollow(filepath.Join(mustGitCacheDir(t, store, repo2), "alpha")) {
		t.Fatal("s2 应已克隆")
	}
	if skillSourcesLastFetchedAtMs(store) != nil {
		t.Fatal("单来源强制更新仍不应写全局拉取时间")
	}

	// 失败保留旧缓存并返回错误原因。
	hidden1 := remote1 + ".hidden"
	if err := os.Rename(remote1, hidden1); err != nil {
		t.Fatalf("hide remote1: %v", err)
	}
	err := RefreshGitSkillSourceInner(store, "s1")
	if err == nil || !strings.Contains(err.Error(), "拉取 git 仓库失败") {
		t.Fatalf("单来源更新失败应返回拉取错误：%v", err)
	}
	if !pathExistsFollow(filepath.Join(mustGitCacheDir(t, store, repo1), "alpha")) {
		t.Fatal("失败时旧缓存必须保留")
	}
	parent := filepath.Dir(mustGitCacheDir(t, store, repo1))
	if entries, err := os.ReadDir(parent); err != nil {
		t.Fatalf("read cache parent: %v", err)
	} else {
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".reins-clone-") || strings.HasPrefix(entry.Name(), ".reins-old-") {
				t.Fatalf("失败后不应残留临时/备份目录：%s", entry.Name())
			}
		}
	}
	if err := RefreshGitSkillSourceInner(store, "local"); err == nil || !strings.Contains(err.Error(), "来源不是 git") {
		t.Fatalf("本地来源不应支持 git 强制更新：%v", err)
	}
}

func TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime(t *testing.T) {
	_, root := newTestStore(t, "discover-refresh-flag")
	remote := localGitRemote(t, root)
	repo := fileRepoURL(remote)
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = envOf(t)
	state := &SkillDiscoveryState{}
	cacheDir := mustGitCacheDir(t, store, repo)

	// 编辑来源预览（refresh=false）只读现有缓存；没有缓存时报错且不 clone。
	if _, err := DiscoverGitSkillsInner(store, state, repo, new("main"), false); err == nil {
		t.Fatal("无缓存时只读预览应报错")
	}
	if pathExistsFollow(cacheDir) {
		t.Fatal("refresh=false 不应 clone")
	}

	// 新增来源扫描（refresh=true）拉取一次，浅克隆并写入缓存。
	first, err := DiscoverGitSkillsInner(store, state, repo, new("main"), true)
	if err != nil {
		t.Fatalf("refresh discover: %v", err)
	}
	if len(first.Skills) != 1 || first.Skills[0].Name != "alpha" {
		t.Fatalf("首次发现技能：%+v", first.Skills)
	}
	output, err := exec.Command("git", "-C", cacheDir, "rev-parse", "--is-shallow-repository").CombinedOutput()
	if err != nil || strings.TrimSpace(string(output)) != "true" {
		t.Fatalf("导入扫描应产生浅克隆缓存：err=%v out=%q", err, output)
	}
	if skillSourcesLastFetchedAtMs(store) != nil {
		t.Fatal("发现/新增来源拉取不应改写全局拉取时间")
	}

	writeTestSkill(t, remote, "beta")
	gitIn(t, remote, "add", ".")
	gitIn(t, remote, "commit", "-qm", "add beta")
	markerPath := refreshMarkerPath(t, store, repo)
	markerBefore, err := os.Stat(markerPath)
	if err != nil {
		t.Fatalf("stat marker: %v", err)
	}

	// 编辑来源预览只读缓存：远端新提交不会出现，也不改写刷新标记。
	preview, err := DiscoverGitSkillsInner(store, state, repo, new("main"), false)
	if err != nil {
		t.Fatalf("cache-only discover: %v", err)
	}
	if len(preview.Skills) != 1 || preview.Skills[0].Name != "alpha" {
		t.Fatalf("只读预览不该看到远端新技能：%+v", preview.Skills)
	}
	if pathExistsFollow(filepath.Join(cacheDir, "beta")) {
		t.Fatal("只读预览不该拉取")
	}
	markerAfter, err := os.Stat(markerPath)
	if err != nil {
		t.Fatalf("stat marker: %v", err)
	}
	if !markerAfter.ModTime().Equal(markerBefore.ModTime()) {
		t.Fatalf("只读预览不该改写来源刷新标记：%v -> %v", markerBefore.ModTime(), markerAfter.ModTime())
	}

	// 新增来源扫描会重新拉取一次，拿到远端新提交。
	refreshed, err := DiscoverGitSkillsInner(store, state, repo, new("main"), true)
	if err != nil {
		t.Fatalf("refresh discover again: %v", err)
	}
	if len(refreshed.Skills) != 2 {
		t.Fatalf("新增来源扫描应拿到远端新提交：%+v", refreshed.Skills)
	}
	if !pathExistsFollow(filepath.Join(cacheDir, "beta")) {
		t.Fatal("refresh=true 应更新缓存")
	}
}

func TestGetSyncSkillOptionsReadsLocalCacheOnly(t *testing.T) {
	_, root := newTestStore(t, "sync-options-cache-only")
	remote := localGitRemote(t, root)
	repo := fileRepoURL(remote)
	store := gitSourceStore(t, root, repo)
	svc := NewWorkspaceService(store, &SkillDiscoveryState{}, nil)

	if err := RefreshGitSkillSourceInner(store, "git-src"); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	writeTestSkill(t, remote, "beta")
	gitIn(t, remote, "add", ".")
	gitIn(t, remote, "commit", "-qm", "add beta")

	options, err := svc.GetSyncSkillOptions("git-src")
	if err != nil {
		t.Fatalf("GetSyncSkillOptions: %v", err)
	}
	if len(options.Skills) != 1 || options.Skills[0].Name != "alpha" {
		t.Fatalf("管理技能候选只读本地缓存：%+v", options.Skills)
	}
	cacheDir := mustGitCacheDir(t, store, repo)
	if pathExistsFollow(filepath.Join(cacheDir, "beta")) {
		t.Fatal("GetSyncSkillOptions 不该拉取远端")
	}
	if skillSourcesLastFetchedAtMs(store) != nil {
		t.Fatal("GetSyncSkillOptions 不该写全局拉取时间")
	}

	// 只有显式单来源强制更新后候选集才出现远端新技能。
	if err := RefreshGitSkillSourceInner(store, "git-src"); err != nil {
		t.Fatalf("refresh again: %v", err)
	}
	options, err = svc.GetSyncSkillOptions("git-src")
	if err != nil {
		t.Fatalf("GetSyncSkillOptions after refresh: %v", err)
	}
	if len(options.Skills) != 2 {
		t.Fatalf("刷新后候选应含远端新技能：%+v", options.Skills)
	}
}

func TestImportBatchGitSkillsClonesOnceIntoCache(t *testing.T) {
	_, root := newTestStore(t, "batch-import-clone")
	remote := localGitRemote(t, root)
	repo := fileRepoURL(remote)
	store := NewWorkspaceConfigStoreAt(root)
	store.inner.env = envOf(t)
	writeFileT(t, store.ConfigPath(), "skill_paths: {}\n")
	if skillSourcesLastFetchedAtMs(store) != nil {
		t.Fatal("初始不应有全局拉取时间")
	}
	input := BatchGitSkillImportInput{JSONContent: fmt.Sprintf(`[{"repo":%s,"ref":"main"}]`, quoteYAML(repo))}
	result, err := ImportBatchGitSkillsInner(store, input)
	if err != nil {
		t.Fatalf("ImportBatchGitSkillsInner: %v", err)
	}
	if result.SucceededCount != 1 || result.FailedCount != 0 || len(result.Items) != 1 {
		t.Fatalf("批量导入结果：%+v", result)
	}
	if result.Items[0].ImportedCount != 1 || len(result.Items[0].SkillNames) != 1 || result.Items[0].SkillNames[0] != "alpha" {
		t.Fatalf("批量导入技能：%+v", result.Items[0])
	}
	cacheDir := mustGitCacheDir(t, store, repo)
	if !pathExistsFollow(filepath.Join(cacheDir, "alpha")) {
		t.Fatal("批量导入应浅克隆一次并留下缓存")
	}
	if content, err := os.ReadFile(refreshMarkerPath(t, store, repo)); err != nil || string(content) != "main" {
		t.Fatalf("批量导入应写来源 marker（ref main）：content=%q err=%v", content, err)
	}
	if skillSourcesLastFetchedAtMs(store) != nil {
		t.Fatal("批量导入不应改写全局拉取时间")
	}
	config, err := store.Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(config.SkillSources) != 1 {
		t.Fatalf("批量导入应写入来源登记：%+v", config.SkillSources)
	}
}
