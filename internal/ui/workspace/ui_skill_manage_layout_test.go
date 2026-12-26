package workspace

import (
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"

	domain "reins/internal/workspace"
)

// 管理技能弹窗：正常态用弱化状态点与文本，彩色徽标只留给错误/未应用改动；
// 长机器路径标题单行尾省略，不改行高；非受管链接、待清理链接与外部技能共用同一
// 行结构（名称+状态首行、路径/说明次行、动作固定右缘），长路径不得顶出动作。
func TestSkillManageSectionStatusAndEntryRowsStayCompact(t *testing.T) {
	state := emptyState()
	longPath := "/private/var/folders/v8/pyj2_bsd40x4ngw7lbzd_ffm0000gn/T/opencode/reins-skill-home/sources/official"
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "ok", RootPath: longPath, Label: longPath, IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: intPtr(1)},
		{Type: "local", ID: "broken", RootPath: "/sources/missing", Label: "/sources/missing", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{Name: "codex", Dir: "/codex/skills"}}
	api := newFakeAPI(state)
	api.onGetPathContent = func(pathName string) (*domain.SkillPathContent, error) {
		return &domain.SkillPathContent{
			Name: pathName, Dir: "/codex/skills",
			Links: []domain.SkillLinkAssociation{
				{SkillName: "alpha", DestinationPath: "/codex/skills/alpha", SourcePath: longPath + "/alpha", MatchedSourceIDs: []string{"ok"}, State: domain.LinkStateLinked},
				{SkillName: "gone", DestinationPath: "/codex/skills/gone", SourcePath: longPath + "/gone", MatchedSourceIDs: []string{"ok"}, State: domain.LinkStateSourceMissed},
				{SkillName: "stray", DestinationPath: "/codex/skills/stray", SourcePath: "/tmp/somewhere/stray-with-a-long-name", MatchedSourceIDs: []string{}, State: domain.LinkStateUnmanaged},
			},
			ExternalSkills: []domain.ExternalSkillView{
				{Name: "hand-written", Path: "/codex/skills/hand-written", Description: strPtr("外部手写技能")},
			},
		}, nil
	}
	api.onGetSyncSkillOptions = func(sourceID string) (*domain.SyncSkillOptionsResult, error) {
		if sourceID == "broken" {
			return nil, errString("来源目录不存在")
		}
		return &domain.SyncSkillOptionsResult{Skills: []domain.SyncSkillOption{
			{Name: "alpha", RelativePath: "alpha", Matched: true},
			{Name: "beta", RelativePath: "beta", Matched: true, Description: strPtr(strings.Repeat("长描述", 40))},
			{Name: "gamma", RelativePath: "gamma", Matched: false},
		}}, nil
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skill-path-manage-0")
	app.Press("id:skill-path-manage-0")
	waitExists(t, app, "id:skill-manage-dialog")
	waitExists(t, app, "id:skill-manage-section-header-ok")
	dialogFrame := app.Find("id:skill-manage-dialog").WindowFrame()

	// 机器值标题（本地来源 label 是路径）单行省略，不吃成两行撑高条目。
	title := app.Find("id:skill-manage-section-title-ok")
	if title.MaxLines != 1 || title.Ellipsize != core.EllipsizeTail {
		t.Fatalf("machine source title must clamp to one ellipsized line: MaxLines=%d Ellipsize=%v", title.MaxLines, title.Ellipsize)
	}
	if frame := app.Find("id:skill-manage-section-ok").WindowFrame(); frame.Size.Height > 70 {
		t.Fatalf("collapsed source row with a long path must stay compact, height=%v", frame.Size.Height)
	}
	if !app.Exists("text:已关联 2 项") {
		t.Fatal("associated count text should stay visible in the calm state")
	}

	app.Press("id:skill-manage-section-header-ok")
	waitExists(t, app, "id:skill-manage-skill-ok-alpha")

	// 同一列必须同轴：未匹配组现在是「同款组头 + 默认收起」，展开后全选勾选框与
	// 已匹配组同列；技能行勾选框与组头全选同列（行不能再加水平内边距）；待清理
	// 条目与来源区块标题左缘对齐；非受管/外部技能条目与其卡片标题左缘对齐。
	assertAlignedX(t, "skill row checkbox", app.Find("id:skill-manage-skill-ok-alpha"), app.Find("id:skill-manage-select-matched-ok"))
	assertAlignedX(t, "pending row", app.Find("id:skill-manage-pending-row"), app.Find("id:skill-manage-section-title-ok"))
	// 条目与所在卡片的标题左缘对齐（卡片 header 的 title 缩进 16，行同样缩进 16）。
	unmanagedCard := app.Find("id:skill-manage-unmanaged-section")
	externalCard := app.Find("id:skill-manage-external-section")
	for name, pair := range map[string][2]core.Bounds{
		"unmanaged": {app.Find("id:skill-manage-unmanaged-row").WindowFrame(), unmanagedCard.WindowFrame()},
		"external":  {app.Find("id:skill-manage-external-row").WindowFrame(), externalCard.WindowFrame()},
	} {
		row, card := pair[0], pair[1]
		if row.Origin.X < card.Origin.X-0.5 || row.Origin.X > card.Origin.X+20 {
			t.Fatalf("%s row %v does not sit at its card's title indent (card %v)", name, row, card)
		}
	}
	// 未匹配组头与已匹配组头同款（全选 + 项数），只是默认收起：行不渲染，
	// 但组头本身（含全选）可见且与已匹配组同列。
	waitExists(t, app, "id:skill-manage-select-unmatched-ok")
	assertAlignedX(t, "unmatched group select-all", app.Find("id:skill-manage-select-unmatched-ok"), app.Find("id:skill-manage-select-matched-ok"))
	if app.Exists("id:skill-manage-skill-ok-gamma") {
		t.Fatal("collapsed unmatched group must not render its rows")
	}
	app.Press("id:skill-manage-unmatched-toggle-ok")
	waitExists(t, app, "id:skill-manage-skill-ok-gamma")
	// 徽标与项数都靠右缘：技能行状态徽标右缘与组头项数右缘对齐。
	count := app.Find("id:skill-manage-matched-count-ok").WindowFrame()
	badge := app.Find("id:skill-manage-skill-state-ok-alpha").WindowFrame()
	if diff := badge.Origin.X + badge.Size.Width - (count.Origin.X + count.Size.Width); diff < -1 || diff > 1 {
		t.Fatalf("skill badge must share the group header's right edge: badge=%+v count=%+v", badge, count)
	}

	// 长路径条目：名称+状态首行、路径次行，动作按钮不能被路径顶出弹窗。
	for _, id := range []string{"skill-manage-unmanaged-row", "skill-manage-pending-row", "skill-manage-external-row"} {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Origin.X < dialogFrame.Origin.X-0.5 || frame.Origin.X+frame.Size.Width > dialogFrame.Origin.X+dialogFrame.Size.Width+0.5 {
			t.Fatalf("%s overflows the dialog: row=%+v dialog=%+v", id, frame, dialogFrame)
		}
	}
	for name, id := range map[string]string{
		"unmanaged": "skill-manage-unmanaged-remove-stray",
		"pending":   "skill-manage-pending-remove-gone",
		"external":  "skill-manage-external-remove-hand-written",
	} {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Origin.X < dialogFrame.Origin.X ||
			frame.Origin.X+frame.Size.Width > dialogFrame.Origin.X+dialogFrame.Size.Width+0.5 {
			t.Fatalf("%s remove button is pushed outside the dialog: %+v", name, frame)
		}
	}

	// 读取失败的来源在原位显示错误，并可原地重试。
	app.Press("id:skill-manage-section-header-broken")
	waitExists(t, app, "text:来源目录不存在")
	if !app.Exists("id:skill-manage-retry-broken") {
		t.Fatal("a failed section must offer an in-place retry")
	}
}

func TestSkillManageSourceRowsUniformHeightAndAlignedColumns(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{
			Type: "git", ID: "desc", Repo: "https://github.com/acme/skills.git", Ref: strPtr("dev"),
			Label: "https://github.com/acme/skills.git · dev", Description: strPtr("官方技能库"),
			IncludeNamePatterns: []string{}, IncludePathPatterns: []string{},
		},
		{
			Type: "git", ID: "nodesc", Repo: "https://github.com/acme/other.git", Ref: strPtr("main"),
			Label:               "https://github.com/acme/other.git · main",
			IncludeNamePatterns: []string{}, IncludePathPatterns: []string{},
		},
		{
			Type: "local", ID: "local", RootPath: "/local/skills", Label: "/local/skills",
			IncludeNamePatterns: []string{}, IncludePathPatterns: []string{},
		},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{Name: "codex", Dir: "/codex/skills"}}
	api := newFakeAPI(state)
	api.onGetPathContent = func(pathName string) (*domain.SkillPathContent, error) {
		return &domain.SkillPathContent{Name: pathName, Dir: "/codex/skills", Links: []domain.SkillLinkAssociation{}}, nil
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skill-path-manage-0")
	app.Press("id:skill-path-manage-0")
	waitExists(t, app, "id:skill-manage-sources-header")
	waitExists(t, app, "id:skill-manage-section-header-desc")
	waitExists(t, app, "id:skill-manage-section-header-nodesc")
	waitExists(t, app, "id:skill-manage-section-header-local")

	// 列表表头上方是统一列标题，无独立卡片表面，也没有操作列。
	if app.Find("id:skill-manage-sources-header >> text:来源") == nil ||
		app.Find("id:skill-manage-sources-header >> text:关联状态") == nil {
		t.Fatal("source table header labels missing")
	}
	if app.Exists("id:skill-manage-sources-header >> text:操作") {
		t.Fatal("source table must not render an action column")
	}
	for _, id := range []string{"desc", "nodesc", "local"} {
		if app.Exists("id:skill-manage-load-"+id) || app.Exists("id:skill-manage-refresh-"+id) {
			t.Fatalf("source row %s must not render load/refresh buttons", id)
		}
	}
	frames := map[string]core.Bounds{}
	for _, id := range []string{"desc", "nodesc", "local"} {
		section := app.Find("id:skill-manage-section-" + id)
		if section == nil {
			t.Fatalf("section %s missing", id)
		}
		if section.Style.BorderWidth != 0 || section.Style.CornerRadius != 0 {
			t.Fatalf("source row %s must be a flat list row, not a card: style=%+v", id, section.Style)
		}
		frames[id] = section.WindowFrame()
	}
	if math.Abs(float64(frames["desc"].Size.Height-frames["nodesc"].Size.Height)) > 0.5 ||
		math.Abs(float64(frames["desc"].Size.Height-frames["local"].Size.Height)) > 0.5 {
		t.Fatalf("collapsed source rows must share one height: desc=%+v nodesc=%+v local=%+v", frames["desc"], frames["nodesc"], frames["local"])
	}
	if frames["desc"].Size.Height > 62 {
		t.Fatalf("collapsed source row must stay compact: %+v", frames["desc"])
	}

	// 每个来源固定两行内容，无描述时也不在标题里重复分支。
	descTitle := app.Find("id:skill-manage-section-title-desc")
	nodescTitle := app.Find("id:skill-manage-section-title-nodesc")
	if descTitle == nil || descTitle.Text != "官方技能库" ||
		app.Find("id:skill-manage-section-desc >> text:https://github.com/acme/skills.git · dev") == nil {
		t.Fatal("described git source should show title and machine label lines")
	}
	if nodescTitle == nil || nodescTitle.Text != "https://github.com/acme/other.git" ||
		app.Find("id:skill-manage-section-nodesc >> text:分支：main") == nil {
		t.Fatal("git source without description should show repo title and branch line")
	}
	if app.Exists("id:skill-manage-section-nodesc >> text:https://github.com/acme/other.git · main") {
		t.Fatal("git source without description must not duplicate branch in the title")
	}
	if app.Find("id:skill-manage-section-local >> text:本地来源") == nil {
		t.Fatal("local source should show local-type second line")
	}

	// 状态列跨行严格对齐，行右侧不再有操作按钮槽位。
	var statusX core.Points
	for i, id := range []string{"desc", "nodesc", "local"} {
		statusFrame := app.Find("id:skill-manage-section-status-" + id).WindowFrame()
		if app.Exists("id:skill-manage-section-action-" + id) {
			t.Fatalf("source row %s must not render an action cell", id)
		}
		if i == 0 {
			statusX = statusFrame.Origin.X
			continue
		}
		if math.Abs(float64(statusFrame.Origin.X-statusX)) > 0.5 {
			t.Fatalf("status column must align across rows: %s=%v want %v", id, statusFrame.Origin.X, statusX)
		}
	}
}
