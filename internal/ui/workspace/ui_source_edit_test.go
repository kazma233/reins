package workspace

import (
	"strings"
	"testing"

	domain "reins/internal/workspace"
)

func TestSKILLS09SourceEditDuplicateDeleteAndRefClear(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{
			Type: "git", ID: "git-1", Repo: "https://github.com/acme/skills.git", Ref: strPtr("dev"),
			Label:               "https://github.com/acme/skills.git · dev",
			IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: intPtr(1),
		},
		{
			Type: "local", ID: "local-1", RootPath: "/local/skills", Label: "/local/skills",
			IncludeNamePatterns: []string{}, IncludePathPatterns: []string{},
		},
	}
	state.Document.Validation = domain.ValidationReport{Valid: false, Problems: []domain.ConfigProblem{
		{Kind: domain.ConfigEntrySkillSource, ID: "git-1", Message: "skill source id 重复：git-1"},
	}, Warnings: []string{}}
	api := newFakeAPI(state)
	api.onDiscoverGitSkills = func(repo string, ref *string) (*domain.SkillDiscoveryResultView, error) {
		return &domain.SkillDiscoveryResultView{DiscoveryID: "d-edit", Repo: repo, Ref: ref, IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, Skills: []domain.DiscoveredSkill{{Name: "alpha", RelativePath: "alpha"}}, ExcludedSkills: []domain.DiscoveredSkill{}}, nil
	}
	api.onFilterDiscoveredSkills = func(id string, name, path []string) (*domain.SkillDiscoveryResultView, error) {
		return &domain.SkillDiscoveryResultView{DiscoveryID: id, Repo: "https://github.com/acme/skills.git", IncludeNamePatterns: name, IncludePathPatterns: path, Skills: []domain.DiscoveredSkill{{Name: "alpha", RelativePath: "alpha"}}, ExcludedSkills: []domain.DiscoveredSkill{}}, nil
	}
	api.onDiscoverLocalSkills = func(path string) (*domain.SkillDiscoveryResultView, error) {
		return &domain.SkillDiscoveryResultView{DiscoveryID: "d-local", Repo: path, Ref: nil, IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, Skills: []domain.DiscoveredSkill{}, ExcludedSkills: []domain.DiscoveredSkill{}}, nil
	}
	app := startSkillsView(t, api)
	openSkillSources(t, app)
	waitExists(t, app, "id:source-card-edit-0")

	// 清空 git ref 保存：显式回写空指针，后端据此清掉分支覆盖。
	app.Press("id:source-card-edit-0")
	waitExists(t, app, "id:source-edit-dialog")
	app.Clear("id:source-edit-ref")
	app.Press("id:source-edit-submit")
	waitGone(t, app, "id:source-edit-dialog")
	input, ok := api.args("UpdateSkillSource")[0].(domain.SkillSourceMutationInput)
	if !ok || input.SourceID != "git-1" || input.Ref == nil || *input.Ref != "" {
		t.Fatalf("clear git ref input = %#v", api.args("UpdateSkillSource"))
	}
	waitExists(t, app, "id:source-card-edit-0")

	// 同 id 存在重复登记问题条目时，从编辑弹窗删除也走多条登记警告分支。
	app.Press("id:source-card-edit-0")
	waitExists(t, app, "id:source-edit-dialog")
	app.Press("id:source-edit-delete")
	waitGone(t, app, "id:source-edit-dialog")
	waitExists(t, app, "id:source-delete-dialog")
	waitExists(t, app, "text:/这个名字下的来源登记不止一条：删除会把它们一并移除，并移除技能路径中指向该来源的软链接；不会删除来源目录里的原始 skills。/")
	app.Press("id:dialog-cancel")
	waitGone(t, app, "id:source-delete-dialog")

	// local 来源保存不再携带 ref。
	app.Press("id:source-card-edit-1")
	waitExists(t, app, "id:source-edit-dialog")
	app.Press("id:source-edit-submit")
	waitGone(t, app, "id:source-edit-dialog")
	input, ok = api.args("UpdateSkillSource")[0].(domain.SkillSourceMutationInput)
	if !ok || input.SourceID != "local-1" || input.Ref != nil {
		t.Fatalf("local ref input = %#v", api.args("UpdateSkillSource"))
	}
}

func TestSKILLS16RemoveAllExcludesSkippedRows(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "git", ID: "s1", Repo: "https://github.com/acme/skills.git", Ref: strPtr("main"), Label: "repo · main", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: intPtr(1)},
	}
	api := newFakeAPI(state)
	api.onPreviewSourceAssociatedUpdate = func(sourceID string) (*domain.SourceAssociatedUpdatePreview, error) {
		return &domain.SourceAssociatedUpdatePreview{
			CacheState: domain.SkillSourceCacheFresh,
			Paths: []domain.SourceAssociatedUpdatePath{
				{PathID: "codex", Dir: "/codex", AddCount: 1},
				{PathID: "alias", Dir: "/alias", SkipReason: domain.SourceAssociatedSkipAlias},
			},
		}, nil
	}
	api.onPreviewSourceAssociatedRemoval = func(sourceID string) (*domain.SourceAssociatedRemovalPreview, error) {
		return &domain.SourceAssociatedRemovalPreview{Paths: []domain.SourceAssociatedRemovalPath{
			{PathID: "codex", Dir: "/codex", Links: []domain.SkillSyncItem{{SkillName: "old", PathID: "codex", DestinationPath: "/codex/old"}}},
			{PathID: "alias", Dir: "/alias", Links: []domain.SkillSyncItem{{SkillName: "skipped", PathID: "alias", DestinationPath: "/alias/skipped"}}},
		}}, nil
	}
	removeCalls := []string{}
	api.onRemoveSourceSync = func(sourceID string, pathNames []string) (*domain.SourceSyncResult, error) {
		removeCalls = append(removeCalls, pathNames...)
		return &domain.SourceSyncResult{Removed: []domain.SkillSyncItem{}}, nil
	}
	app := startSkillsView(t, api)
	openSkillSources(t, app)
	waitExists(t, app, "id:source-manage-0")
	app.Press("id:source-manage-0")
	waitExists(t, app, "id:source-associated-dialog")
	waitExists(t, app, "text:全部移除 (1)")
	app.Press("id:source-associated-remove-all")
	waitExists(t, app, "id:source-associated-removal-confirm")
	waitExists(t, app, "text:/将从 1 条技能路径移除该来源的全部 1 个目录链接。只删链接，来源目录、真实目录和普通文件不会被删除。/")
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:source-associated-removal-confirm")
	if len(removeCalls) != 1 || removeCalls[0] != "codex" {
		t.Fatalf("RemoveSourceSync path calls = %#v", removeCalls)
	}
	if strings.Contains(strings.Join(removeCalls, ","), "alias") {
		t.Fatalf("skipped row must not be removed: %#v", removeCalls)
	}
}
