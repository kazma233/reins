package workspace

import (
	"math"
	"regexp"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"

	domain "reins/internal/workspace"
)

func assertWithinWindow(t *testing.T, name string, frame core.Bounds) {
	t.Helper()
	if frame.Size.Width <= 0 || frame.Size.Height <= 0 {
		t.Fatalf("%s has empty frame %+v", name, frame)
	}
	if frame.Origin.X < -0.5 || frame.Origin.Y < -0.5 || frame.Origin.X+frame.Size.Width > 1200.5 || frame.Origin.Y+frame.Size.Height > 800.5 {
		t.Fatalf("%s frame %+v outside 1200x800", name, frame)
	}
}

func assertSmallCard(t *testing.T, app *nsgotest.App, id string) {
	t.Helper()
	card := app.Find("id:" + id)
	if card == nil {
		t.Fatalf("missing item card %s", id)
	}
	if card.Style.BorderWidth == 0 || card.Style.CornerRadius != ui.RadiusCard {
		t.Fatalf("%s must be its own card surface with border/radius: style=%+v", id, card.Style)
	}
}

func assertAlignedX(t *testing.T, label string, got, want *nsgotest.View) {
	t.Helper()
	gotFrame := got.WindowFrame()
	wantFrame := want.WindowFrame()
	if math.Abs(float64(gotFrame.Origin.X-wantFrame.Origin.X)) > 0.5 {
		t.Fatalf("%s left edge %v does not align with title %v", label, gotFrame.Origin.X, wantFrame.Origin.X)
	}
}

func assertPlainColumn(t *testing.T, app *nsgotest.App, id string) {
	t.Helper()
	col := app.Find("id:" + id)
	if col == nil {
		t.Fatalf("missing column %s", id)
	}
	if col.Style.BorderWidth != 0 || col.Style.Background != 0 {
		t.Fatalf("%s must sit on the page background without an outer panel card: style=%+v", id, col.Style)
	}
}

func TestWorkspaceToplevelPagesFitWindowWithIndependentScrolls(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "git", ID: "s1", Repo: "https://github.com/acme/skills.git", Ref: strPtr("main"), Label: "https://github.com/acme/skills.git · main", Description: strPtr("官方技能库"), IncludeNamePatterns: []string{"agent-*"}, IncludePathPatterns: []string{"python/*"}, AssociatedPathCount: intPtr(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{Name: "codex", Dir: "/Users/example/.codex/skills"}}
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: strPtr("npx"), Args: []string{"-y", "server"}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{{Name: "claude", ConfigPath: "/tmp/claude.json", ConfigPrefix: "mcpServers", PrefixRequired: true}}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:skills-columns")

	if app.Exists("id:workspace-page") || app.Exists("id:workspace-tabs") {
		t.Fatal("workspace shell page and tabs must be removed")
	}
	for _, id := range []string{
		"skills-page", "skills-panel", "skills-refresh",
		"skills-panel-actions", "skills-panel-body", "skills-source-search", "skills-add-source", "skills-add-path", "skills-export-json",
		"skills-columns", "skills-sources-column", "skills-paths-column",
		"skills-sources-header", "skills-paths-header",
		"skills-sources-scroll", "skills-paths-scroll",
		"source-card-0", "skill-path-card-0",
	} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	if kind := app.Find("id:skills-sources-scroll").Kind; kind != nsgotest.KindScroll {
		t.Fatalf("skills sources column scroll kind = %v, want scroll", kind)
	}
	if kind := app.Find("id:skills-paths-scroll").Kind; kind != nsgotest.KindScroll {
		t.Fatalf("skills paths column scroll kind = %v, want scroll", kind)
	}
	assertPlainColumn(t, app, "skills-sources-column")
	assertPlainColumn(t, app, "skills-paths-column")
	assertSmallCard(t, app, "source-card-0")
	assertSmallCard(t, app, "skill-path-card-0")
	sourceCol := app.Find("id:skills-sources-column").WindowFrame()
	pathCol := app.Find("id:skills-paths-column").WindowFrame()
	if sourceCol.Origin.X+sourceCol.Size.Width > pathCol.Origin.X+0.5 {
		t.Fatalf("skills columns overlap: sources=%+v paths=%+v", sourceCol, pathCol)
	}
	if sourceCol.Size.Width < 300 || pathCol.Size.Width < 300 {
		t.Fatalf("skills columns too narrow: sources=%.1f paths=%.1f", sourceCol.Size.Width, pathCol.Size.Width)
	}
	assertPageHeaderHoldsActions(t, app, "Skills", "skills-panel-actions", "skills-refresh", "skills-panel-body")

	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	waitExists(t, app, "id:mcp-columns")
	for _, id := range []string{
		"mcp-page", "mcp-panel", "mcp-refresh",
		"mcp-panel-actions", "mcp-panel-body", "mcp-sync-open", "mcp-create-open", "mcp-path-create-open",
		"mcp-servers-column", "mcp-paths-column",
		"mcp-servers-header", "mcp-paths-header",
		"mcp-servers-scroll", "mcp-paths-scroll",
		"mcp-card-0", "mcp-card-edit-alpha", "mcp-path-card-0",
	} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	if kind := app.Find("id:mcp-servers-scroll").Kind; kind != nsgotest.KindScroll {
		t.Fatalf("mcp servers column scroll kind = %v, want scroll", kind)
	}
	if kind := app.Find("id:mcp-paths-scroll").Kind; kind != nsgotest.KindScroll {
		t.Fatalf("mcp paths column scroll kind = %v, want scroll", kind)
	}
	assertPlainColumn(t, app, "mcp-servers-column")
	assertPlainColumn(t, app, "mcp-paths-column")
	assertSmallCard(t, app, "mcp-card-0")
	assertSmallCard(t, app, "mcp-path-card-0")
	serverCol := app.Find("id:mcp-servers-column").WindowFrame()
	mcpPathCol := app.Find("id:mcp-paths-column").WindowFrame()
	if serverCol.Origin.X+serverCol.Size.Width > mcpPathCol.Origin.X+0.5 {
		t.Fatalf("mcp columns overlap: servers=%+v paths=%+v", serverCol, mcpPathCol)
	}
	if serverCol.Size.Width < 300 || mcpPathCol.Size.Width < 300 {
		t.Fatalf("mcp columns too narrow: servers=%.1f paths=%.1f", serverCol.Size.Width, mcpPathCol.Size.Width)
	}
	assertPageHeaderHoldsActions(t, app, "MCP", "mcp-panel-actions", "mcp-refresh", "mcp-panel-body")
}

func assertPageHeaderHoldsActions(t *testing.T, app *nsgotest.App, page, actionsID, refreshID, bodyID string) {
	t.Helper()
	header := app.Find("id:page-header").WindowFrame()
	actions := app.Find("id:" + actionsID).WindowFrame()
	refresh := app.Find("id:" + refreshID).WindowFrame()
	body := app.Find("id:" + bodyID).WindowFrame()
	if actions.Origin.X < header.Origin.X-0.5 || actions.Origin.X+actions.Size.Width > header.Origin.X+header.Size.Width+0.5 ||
		actions.Origin.Y < header.Origin.Y-0.5 || actions.Origin.Y+actions.Size.Height > header.Origin.Y+header.Size.Height+0.5 {
		t.Fatalf("%s page actions should live inside the single page header: header=%+v actions=%+v", page, header, actions)
	}
	if refresh.Origin.X < header.Origin.X-0.5 || refresh.Origin.X+refresh.Size.Width > header.Origin.X+header.Size.Width+0.5 ||
		refresh.Origin.Y < header.Origin.Y-0.5 || refresh.Origin.Y+refresh.Size.Height > header.Origin.Y+header.Size.Height+0.5 {
		t.Fatalf("%s refresh should live inside the single page header: header=%+v refresh=%+v", page, header, refresh)
	}
	if body.Origin.Y < header.Origin.Y+header.Size.Height-0.5 {
		t.Fatalf("%s display area should start below the single header without a second action bar: header=%+v body=%+v", page, header, body)
	}
}

func TestSkillManageLongDescriptionKeepsRowInsideDialog(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/s1", Label: "来源一"},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{Name: "codex", Dir: "/codex/skills"}}
	longDesc := strings.Repeat("这是一个非常长的技能描述，用于验证长文本不会撑破管理技能弹窗。", 14)
	api := newFakeAPI(state)
	api.onGetPathContent = func(pathName string) (*domain.SkillPathContent, error) {
		return &domain.SkillPathContent{Name: pathName, Dir: "/codex/skills", Links: []domain.SkillLinkAssociation{}}, nil
	}
	api.onGetSyncSkillOptions = func(sourceID string) (*domain.SyncSkillOptionsResult, error) {
		return &domain.SyncSkillOptionsResult{Skills: []domain.SyncSkillOption{
			{Name: "alpha", RelativePath: "alpha", Matched: true, Description: strPtr(longDesc)},
		}}, nil
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skill-path-manage-0")
	app.Press("id:skill-path-manage-0")
	waitExists(t, app, "id:skill-manage-dialog")
	app.Press("id:skill-manage-section-header-s1")
	waitExists(t, app, "id:skill-manage-skill-s1-alpha")
	dialogFrame := app.Find("id:skill-manage-dialog").WindowFrame()
	rowFrame := app.Find("id:skill-manage-skill-row").WindowFrame()
	if rowFrame.Origin.X < dialogFrame.Origin.X-0.5 || rowFrame.Origin.X+rowFrame.Size.Width > dialogFrame.Origin.X+dialogFrame.Size.Width+0.5 {
		t.Fatalf("skill row overflows dialog: row=%+v dialog=%+v", rowFrame, dialogFrame)
	}
	if rowFrame.Size.Width > dialogFrame.Size.Width {
		t.Fatalf("skill row is wider than dialog: row=%+v dialog=%+v", rowFrame, dialogFrame)
	}
	// 长描述另行显示在下方并限宽，勾选框/技能名占满上一行剩余宽度，不与徽标重叠。
	checkboxFrame := app.Find("id:skill-manage-skill-s1-alpha").WindowFrame()
	nameFrame := app.Find("id:skill-manage-skill-s1-alpha >> text:alpha").WindowFrame()
	if nameFrame.Origin.X+nameFrame.Size.Width > checkboxFrame.Origin.X+checkboxFrame.Size.Width+0.5 {
		t.Fatalf("skill name overflows its checkbox box: name=%+v checkbox=%+v", nameFrame, checkboxFrame)
	}
	if checkboxFrame.Size.Width < rowFrame.Size.Width/2 {
		t.Fatalf("description must not squeeze the checkbox row: checkbox=%+v row=%+v", checkboxFrame, rowFrame)
	}
	desc := app.Find("id:skill-manage-skill-description-s1-alpha")
	if desc.MaxLines != 2 || desc.Ellipsize != core.EllipsizeTail {
		t.Fatalf("description must clamp to 2 ellipsized lines: MaxLines=%d Ellipsize=%v", desc.MaxLines, desc.Ellipsize)
	}
	descFrame := desc.WindowFrame()
	if descFrame.Origin.X < rowFrame.Origin.X-0.5 || descFrame.Origin.X+descFrame.Size.Width > rowFrame.Origin.X+rowFrame.Size.Width+0.5 {
		t.Fatalf("description overflows row: desc=%+v row=%+v", descFrame, rowFrame)
	}
	if descFrame.Origin.Y < checkboxFrame.Origin.Y+checkboxFrame.Size.Height-0.5 {
		t.Fatalf("description should sit on its own line below the skill row: desc=%+v checkbox=%+v", descFrame, checkboxFrame)
	}
	if descFrame.Size.Height > 40 {
		t.Fatalf("description height=%v exceeds two caption lines", descFrame.Size.Height)
	}
}

func TestWorkspaceItemCardsActionAndDisplayAreas(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/one", Label: "来源一", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: intPtr(1)},
		{Type: "local", ID: "s2", RootPath: "/sources/two", Label: "来源二", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: intPtr(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{
		{Name: "codex", Dir: "/codex/skills"},
		{Name: "claude", Dir: "/claude/skills"},
	}
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: strPtr("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
		{Name: "beta", Transport: domain.TransportHTTP, URL: strPtr("https://beta.example.com/mcp"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{
		{Name: "claude", ConfigPath: "/tmp/claude.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
		{Name: "pi", ConfigPath: "/tmp/pi.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
	}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:source-card-1")
	waitExists(t, app, "id:skill-path-card-1")

	for _, pair := range [][2]string{{"source-card-0", "source-card-1"}, {"skill-path-card-0", "skill-path-card-1"}} {
		first := app.Find("id:" + pair[0]).WindowFrame()
		second := app.Find("id:" + pair[1]).WindowFrame()
		if second.Origin.Y < first.Origin.Y+first.Size.Height+4 {
			t.Fatalf("%s and %s should be separate cards with spacing: first=%+v second=%+v", pair[0], pair[1], first, second)
		}
	}
	sourceCard := app.Find("id:source-card-0").WindowFrame()
	sourceAction := app.Find("id:source-manage-0").WindowFrame()
	pathCard := app.Find("id:skill-path-card-0").WindowFrame()
	pathAction := app.Find("id:skill-path-manage-0").WindowFrame()
	for _, item := range []struct {
		name   string
		card   core.Bounds
		action core.Bounds
	}{
		{"source", sourceCard, sourceAction},
		{"skill path", pathCard, pathAction},
	} {
		if item.action.Origin.X < item.card.Origin.X || item.action.Origin.X+item.action.Size.Width > item.card.Origin.X+item.card.Size.Width+0.5 {
			t.Fatalf("%s action must stay inside its card: card=%+v action=%+v", item.name, item.card, item.action)
		}
		if item.action.Origin.Y < item.card.Origin.Y || item.action.Origin.Y+item.action.Size.Height > item.card.Origin.Y+item.card.Size.Height+0.5 {
			t.Fatalf("%s action must stay inside its card vertically: card=%+v action=%+v", item.name, item.card, item.action)
		}
	}

	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	waitExists(t, app, "id:mcp-card-1")
	waitExists(t, app, "id:mcp-path-card-1")
	for _, pair := range [][2]string{{"mcp-card-0", "mcp-card-1"}, {"mcp-path-card-0", "mcp-path-card-1"}} {
		first := app.Find("id:" + pair[0]).WindowFrame()
		second := app.Find("id:" + pair[1]).WindowFrame()
		if second.Origin.Y < first.Origin.Y+first.Size.Height+4 {
			t.Fatalf("%s and %s should be separate cards with spacing: first=%+v second=%+v", pair[0], pair[1], first, second)
		}
	}
}

func TestWorkspaceItemCardsGroupedFormsAndLongPaths(t *testing.T) {
	longDir := "/Users/example/workspace/" + strings.Repeat("nested-segment/", 14) + "skills"
	longConfig := "/Users/example/workspace/" + strings.Repeat("nested-segment/", 14) + "mcp.json"
	longDescription := "官方技能库（" + strings.Repeat("很长的来源说明标题", 6) + "）"
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: longDir, Label: longDir, Description: strPtr(longDescription), AssociatedPathCount: intPtr(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{Name: "longpath", Dir: longDir}}
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: strPtr("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{{Name: "very-long-mcp-path-name-for-layout-testing", ConfigPath: longConfig, ConfigPrefix: "mcpServers", PrefixRequired: true}}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:skill-path-card-0")

	assertSmallCard(t, app, "skill-path-card-0")
	assertSmallCard(t, app, "source-card-0")
	columnFrame := app.Find("id:skills-paths-column").WindowFrame()
	if cardFrame := app.Find("id:skill-path-card-0").WindowFrame(); cardFrame.Origin.X+cardFrame.Size.Width > columnFrame.Origin.X+columnFrame.Size.Width+0.5 {
		t.Fatalf("path card overflows its column: card=%+v column=%+v", cardFrame, columnFrame)
	}
	dirTrigger := app.Find("id:skill-path-dir-longpath")
	if len(dirTrigger.Children) == 0 {
		t.Fatal("path entry must render its directory line")
	}
	dirText := dirTrigger.Children[0]
	if dirText.MaxLines != 1 {
		t.Fatalf("long path must stay on one truncated line: MaxLines=%d", dirText.MaxLines)
	}
	if frame := dirText.WindowFrame(); frame.Origin.X+frame.Size.Width > columnFrame.Origin.X+columnFrame.Size.Width+0.5 {
		t.Fatalf("long path overflows its column: text=%+v column=%+v", frame, columnFrame)
	}
	headerFrame := app.Find("id:skill-path-card-edit-0").WindowFrame()
	manageFrame := app.Find("id:skill-path-manage-0").WindowFrame()
	if manageFrame.Origin.Y >= dirText.WindowFrame().Origin.Y {
		t.Fatalf("manage action must sit in the entry header row above the details: action=%+v details=%+v", manageFrame, dirText.WindowFrame())
	}
	if manageFrame.Origin.X < headerFrame.Origin.X+headerFrame.Size.Width-0.5 {
		t.Fatalf("manage action should follow the header instead of taking a column: header=%+v action=%+v", headerFrame, manageFrame)
	}
	// The source label path subtitle truncates too instead of wrapping.
	sourcePath := app.Find("id:source-card-0 >> text:/" + regexp.QuoteMeta(longDir) + "/")
	if sourcePath == nil {
		t.Fatal("source path subtitle missing")
	}
	if sourcePath.MaxLines != 1 {
		t.Fatalf("source path subtitle must be single-line: MaxLines=%d", sourcePath.MaxLines)
	}
	sourceTitle := app.Find("id:source-card-0 >> text:" + longDescription)
	if sourceTitle == nil || sourceTitle.MaxLines != 2 {
		t.Fatalf("long source title should clamp to two lines with full tooltip access: %+v", sourceTitle)
	}
	sourceHeader := app.Find("id:source-card-edit-0").WindowFrame()
	sourceManage := app.Find("id:source-manage-0").WindowFrame()
	if sourceManage.Origin.Y >= sourcePath.WindowFrame().Origin.Y || sourceManage.Origin.X < sourceHeader.Origin.X+sourceHeader.Size.Width-0.5 {
		t.Fatalf("source action must sit in the header row, not a separate column: header=%+v action=%+v path=%+v", sourceHeader, sourceManage, sourcePath.WindowFrame())
	}

	// MCP path card keeps a truncated mono line inside its own small card.
	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	waitExists(t, app, "id:mcp-path-card-0")
	assertSmallCard(t, app, "mcp-card-0")
	assertSmallCard(t, app, "mcp-path-card-0")
	configLine := app.Find("text:配置 " + longConfig)
	if configLine == nil || configLine.MaxLines != 1 {
		t.Fatalf("MCP path line must be single-line: view=%+v", configLine)
	}
	pathColumn := app.Find("id:mcp-paths-column").WindowFrame()
	if frame := configLine.WindowFrame(); frame.Origin.X+frame.Size.Width > pathColumn.Origin.X+pathColumn.Size.Width+0.5 {
		t.Fatalf("MCP path line overflows column: text=%+v column=%+v", frame, pathColumn)
	}
	mcpPathTitle := app.Find("text:very-long-mcp-path-name-for-layout-testing")
	if mcpPathTitle == nil || mcpPathTitle.MaxLines != 1 {
		t.Fatalf("long MCP path name should clamp to one line with tooltip: %+v", mcpPathTitle)
	}
	if frame := mcpPathTitle.WindowFrame(); frame.Origin.X+frame.Size.Width > pathColumn.Origin.X+pathColumn.Size.Width+0.5 {
		t.Fatalf("MCP path title overflows column: title=%+v column=%+v", frame, pathColumn)
	}

	// MCP form is grouped into basic/connection/advanced sections and stays in the window.
	app.Press("id:mcp-create-open")
	waitExists(t, app, "id:mcp-create-dialog")
	for _, id := range []string{"mcp-form-basic", "mcp-form-connection", "mcp-form-advanced", "mcp-name", "mcp-homepage", "mcp-args", "mcp-env", "mcp-timeout", "mcp-submit"} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	app.Press("id:mcp-create-close")
	waitGone(t, app, "id:mcp-create-dialog")
}

func TestMCPSyncMatrixHeadersClampLongNames(t *testing.T) {
	longServer := "very-long-mcp-server-name-that-must-not-overlap-the-checkbox-column"
	longPath := "very-long-mcp-path-name-that-must-not-overlap-cells"
	state := emptyState()
	state.Document.Config.Mcps = []domain.McpConfigView{{
		Name: longServer, Transport: domain.TransportStdio, Command: strPtr("npx"),
		Args: []string{}, Env: map[string]string{}, Headers: map[string]string{},
	}}
	state.Document.Config.McpPaths = []domain.McpPathView{{
		Name: longPath, ConfigPath: "/tmp/" + longPath + ".json", ConfigPrefix: "mcpServers", PrefixRequired: true,
	}}
	api := newFakeAPI(state)
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-panel")
	app.Press("id:mcp-sync-open")
	waitExists(t, app, "id:mcp-sync-dialog")
	waitExists(t, app, "id:mcp-sync-matrix")
	rowHeader := app.Find("id:mcp-sync-row-header-" + longServer).WindowFrame()
	rowText := app.Find("id:mcp-sync-row-header-" + longServer + " >> text:" + longServer)
	if rowText == nil || rowText.MaxLines != 1 {
		t.Fatalf("row header name must clamp to one line: %+v", rowText)
	}
	if frame := rowText.WindowFrame(); frame.Origin.X+frame.Size.Width > rowHeader.Origin.X+rowHeader.Size.Width+0.5 {
		t.Fatalf("row header text overflows its cell: text=%+v cell=%+v", frame, rowHeader)
	}
	cell := app.Find("id:mcp-sync-cell-" + longServer + "-" + longPath).WindowFrame()
	if rowHeader.Origin.X+rowHeader.Size.Width > cell.Origin.X+0.5 {
		t.Fatalf("row header overlaps the next column: header=%+v cell=%+v", rowHeader, cell)
	}
	colHeader := app.Find("id:mcp-sync-col-header-" + longPath).WindowFrame()
	colText := app.Find("id:mcp-sync-col-header-" + longPath + " >> text:" + longPath)
	if colText == nil || colText.MaxLines != 1 {
		t.Fatalf("column header name must clamp to one line: %+v", colText)
	}
	if frame := colText.WindowFrame(); frame.Origin.X+frame.Size.Width > colHeader.Origin.X+colHeader.Size.Width+0.5 {
		t.Fatalf("column header text overflows its cell: text=%+v cell=%+v", frame, colHeader)
	}
}

func TestWorkspaceDialogsFitWindowAndMatrixScrolls(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/s1", Label: "来源一", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: intPtr(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{Name: "codex", Dir: "/codex/skills"}}
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: strPtr("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	for i := 1; i <= 8; i++ {
		name := "p" + itoa(i)
		state.Document.Config.McpPaths = append(state.Document.Config.McpPaths, domain.McpPathView{
			Name: name, ConfigPath: "/tmp/" + name + ".json", ConfigPrefix: "mcpServers", PrefixRequired: true,
		})
	}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:skills-columns")

	// Skill manage (wide) dialog stays inside the window with fixed footer.
	app.Press("id:skill-path-manage-0")
	waitExists(t, app, "id:skill-manage-dialog")
	for _, id := range []string{"skill-manage-dialog", "skill-manage-close", "skill-manage-footer-close", "skill-manage-apply"} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	app.Press("id:skill-manage-close")
	waitGone(t, app, "id:skill-manage-dialog")

	// Import dialog with its tallest form (batch JSON) keeps footer visible.
	app.Press("id:skills-add-source")
	waitExists(t, app, "id:skill-import-dialog")
	app.Press("id:skill-import-kind-batch")
	waitExists(t, app, "id:skill-import-batch-json")
	for _, id := range []string{"skill-import-dialog", "skill-import-submit", "skill-import-close"} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	app.Press("id:skill-import-close")
	waitGone(t, app, "id:skill-import-dialog")

	// MCP sync with many path columns must scroll the matrix horizontally
	// instead of pushing the dialog outside the window.
	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	waitExists(t, app, "id:mcp-panel")
	app.Press("id:mcp-sync-open")
	waitExists(t, app, "id:mcp-sync-dialog")
	waitExists(t, app, "id:mcp-sync-matrix")
	scroll := app.Find("id:mcp-sync-matrix-scroll")
	if scroll.Kind != nsgotest.KindScroll {
		t.Fatalf("mcp sync matrix wrapper kind = %v, want scroll", scroll.Kind)
	}
	for _, id := range []string{"mcp-sync-dialog", "mcp-sync-close", "mcp-sync-start", "mcp-sync-matrix-scroll"} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	dialogFrame := app.Find("id:mcp-sync-dialog").WindowFrame()
	scrollFrame := app.Find("id:mcp-sync-matrix-scroll").WindowFrame()
	if scrollFrame.Origin.X < dialogFrame.Origin.X-0.5 || scrollFrame.Origin.X+scrollFrame.Size.Width > dialogFrame.Origin.X+dialogFrame.Size.Width+0.5 {
		t.Fatalf("matrix scroll frame %+v overflows dialog %+v", scrollFrame, dialogFrame)
	}
	if cellFrame := app.Find("id:mcp-sync-check-alpha-p1").WindowFrame(); cellFrame.Origin.X < scrollFrame.Origin.X-0.5 || cellFrame.Origin.X+cellFrame.Size.Width > scrollFrame.Origin.X+scrollFrame.Size.Width+0.5 {
		t.Fatalf("first matrix cell frame %+v overflows scroll viewport %+v", cellFrame, scrollFrame)
	}
	colHeader := app.Find("id:mcp-sync-col-header-p1").WindowFrame()
	cell := app.Find("id:mcp-sync-cell-alpha-p1").WindowFrame()
	if colHeader.Size.Width < 100 || cell.Size.Width < 100 {
		t.Fatalf("matrix column too narrow: header=%+v cell=%+v", colHeader, cell)
	}
	if colHeader.Origin.X < cell.Origin.X-0.5 || colHeader.Origin.X > cell.Origin.X+0.5 {
		t.Fatalf("matrix header/cell misaligned: header=%+v cell=%+v", colHeader, cell)
	}
	app.Press("id:mcp-sync-close")
	waitGone(t, app, "id:mcp-sync-dialog")
}

func TestWorkspaceItemCardsHoverWholeCardAndPressRegions(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/one", Label: "来源一", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: intPtr(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{Name: "codex", Dir: "/codex/skills"}}
	api := newFakeAPI(state)
	app := startSkillsView(t, api)
	waitExists(t, app, "id:source-card-0")
	waitExists(t, app, "id:skill-path-card-0")

	source := app.Find("id:source-card-0")
	baseBackground := source.Style.Background
	app.Hover("id:source-card-edit-0")
	source = app.Find("id:source-card-0")
	if !source.Hovered || source.Style.Background == baseBackground {
		t.Fatalf("hovering source card header must highlight the whole card: hovered=%v base=%v hover=%v", source.Hovered, baseBackground, source.Style.Background)
	}
	if got := app.Find("id:source-card-edit-0").Style.Background; got != 0 {
		t.Fatalf("source card header must not paint a separate hover block: background=%v", got)
	}
	app.HoverOut()
	source = app.Find("id:source-card-0")
	if source.Hovered || source.Style.Background != baseBackground {
		t.Fatalf("leaving source card must restore rest state: hovered=%v background=%v want=%v", source.Hovered, source.Style.Background, baseBackground)
	}

	pathCard := app.Find("id:skill-path-card-0")
	pathBase := pathCard.Style.Background
	app.Hover("id:skill-path-dir-codex")
	pathCard = app.Find("id:skill-path-card-0")
	if !pathCard.Hovered || pathCard.Style.Background == pathBase {
		t.Fatalf("hovering path card detail must highlight the whole card: hovered=%v base=%v hover=%v", pathCard.Hovered, pathBase, pathCard.Style.Background)
	}
	if got := app.Find("id:skill-path-card-edit-0").Style.Background; got != 0 {
		t.Fatalf("path card header must not paint a separate hover block: background=%v", got)
	}
	app.HoverOut()

	// Detail click follows the same edit path as the header; the action button
	// stays independent and never opens the editor.
	app.Press("id:skill-path-dir-codex")
	waitExists(t, app, "id:skill-path-dialog")
	app.Press("id:skill-path-cancel")
	waitGone(t, app, "id:skill-path-dialog")
	app.Press("id:skill-path-manage-0")
	waitExists(t, app, "id:skill-manage-dialog")
	if app.Exists("id:skill-path-dialog") {
		t.Fatal("path card action button must not trigger the edit dialog")
	}
}
