package app

import (
	"errors"
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/testsupport"
	"reins/internal/ui/shared"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func startAbout(t *testing.T, clear func() error) *nsgotest.App {
	t.Helper()
	root := func(cx *core.Scope) core.Node {
		notifier := shared.NewNotifier(cx)
		return core.View{Style: ui.FillRest, Children: []core.Node{aboutView(cx, clear, notifier), notifier.Node()}}
	}
	return nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
}

func TestSHELL05AboutVersionAndAgents(t *testing.T) {
	app := startAbout(t, func() error { return nil })
	app.Find("id:about-page")
	app.Find("id:about-info-card")
	app.Find("id:about-cache-card")
	app.Find("text:关于 Reins")
	app.Find("text:版本 未知")
	app.Find("text:Codex / Claude Code / OpenCode / ZCode / Grok Build / Pi / DeepSeek Harness")
}

func TestSHELL06ClearCachesConfirmSuccess(t *testing.T) {
	calls := 0
	app := startAbout(t, func() error { calls++; return nil })
	app.Press("id:about-clear-caches")
	app.WaitFor("text:强制清空会话缓存？", time.Second)
	if calls != 0 {
		t.Fatalf("clearing before confirm: calls=%d", calls)
	}
	app.Press("id:dialog-confirm")
	app.WaitFor("id:about-clear-notice", time.Second)
	if !app.Exists("id:about-clear-notice >> text:缓存已清空，下次加载会话时将全量重建。") {
		t.Fatal("clear success notification missing")
	}
	app.WaitForGone("text:强制清空会话缓存？", time.Second)
	if calls != 1 {
		t.Fatalf("calls=%d want 1", calls)
	}
	// 普通通知 3 秒后自动消失。
	app.Advance(2 * time.Second)
	if !app.Exists("id:about-clear-notice") {
		t.Fatal("clear success notification should stay visible before 3s")
	}
	app.Advance(2 * time.Second)
	app.WaitForGone("id:about-clear-notice", time.Second)
}

func TestSHELL07ClearCachesCancelDoesNotCall(t *testing.T) {
	calls := 0
	app := startAbout(t, func() error { calls++; return nil })
	app.Press("id:about-clear-caches")
	app.WaitFor("text:强制清空会话缓存？", time.Second)
	app.Press("id:dialog-cancel")
	app.WaitForGone("text:强制清空会话缓存？", time.Second)
	if calls != 0 {
		t.Fatalf("calls=%d want 0", calls)
	}
	if app.Exists("id:about-clear-notice") || app.Exists("id:about-clear-error") {
		t.Fatal("cancel must not emit notifications")
	}
	app.Press("id:about-clear-caches")
	app.WaitFor("text:强制清空会话缓存？", time.Second)
	app.Key("Escape")
	app.WaitForGone("text:强制清空会话缓存？", time.Second)
	if calls != 0 {
		t.Fatalf("Escape must cancel, calls=%d", calls)
	}
}

func TestSHELL08ClearCachesFailureStaysInDialog(t *testing.T) {
	calls := 0
	app := startAbout(t, func() error {
		calls++
		if calls == 1 {
			return errors.New("清空缓存失败：磁盘忙")
		}
		return nil
	})
	app.Press("id:about-clear-caches")
	app.WaitFor("text:强制清空会话缓存？", time.Second)
	app.Press("id:dialog-confirm")
	app.WaitFor("id:about-clear-error", time.Second)
	if !app.Exists("id:about-clear-error >> text:清空缓存失败：磁盘忙") {
		t.Fatal("clear failure notification missing backend message")
	}
	if !app.Exists("text:强制清空会话缓存？") {
		t.Fatal("dialog must stay open on failure")
	}
	if app.Exists("id:about-clear-notice") {
		t.Fatal("success feedback must not show on failure")
	}
	if app.Exists("id:about-clear-cache-dialog >> id:about-clear-error") {
		t.Fatal("operation error must not use a dialog error slot")
	}
	app.Press("id:dialog-confirm")
	app.WaitFor("id:about-clear-notice", time.Second)
	app.WaitForGone("text:强制清空会话缓存？", time.Second)
	if !app.Exists("id:about-clear-error") {
		t.Fatal("error notification must stay until dismissed")
	}
	app.Press("id:about-clear-error-close")
	app.WaitForGone("id:about-clear-error", time.Second)
	if calls != 2 {
		t.Fatalf("calls=%d want 2", calls)
	}
}

func TestSHELL09ClearCachesBusyBlocksClose(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	calls := 0
	app := startAbout(t, func() error {
		calls++
		close(started)
		<-release
		return nil
	})
	app.Press("id:about-clear-caches")
	app.WaitFor("text:强制清空会话缓存？", time.Second)
	app.Press("id:dialog-confirm")
	<-started
	app.WaitUntil(time.Second, func() bool { return app.Exists("text:处理中...") })
	app.Key("Escape")
	app.WaitUntil(200*time.Millisecond, func() bool { return app.Exists("text:处理中...") })
	close(release)
	app.WaitFor("id:about-clear-notice", time.Second)
	app.WaitForGone("text:强制清空会话缓存？", time.Second)
	if calls != 1 {
		t.Fatalf("calls=%d want 1", calls)
	}
}

func TestRailModesSwitchAndAboutSelected(t *testing.T) {
	home := testsupport.TestDir(t, "app-home")
	testsupport.SetHome(t, home)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Root(cx, nil)
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.Find("id:mode-rail")
	app.Find("id:rail-skills")
	app.Find("id:rail-mcp")
	if app.Exists("id:rail-workspace") {
		t.Fatal("config shell rail item must be removed")
	}
	if !app.Find("id:rail-skills").Props.Selected {
		t.Fatal("skills must be selected by default")
	}
	if app.Find("id:rail-mcp").Props.Selected {
		t.Fatal("mcp must not be selected by default")
	}
	if app.Find("id:rail-about").Props.Selected {
		t.Fatal("about must not be selected by default")
	}
	selectedRail := app.Find("id:rail-skills")
	unselectedRail := app.Find("id:rail-mcp")
	if selectedRail.Style.Background == 0 || selectedRail.Style.Background == unselectedRail.Style.Background {
		t.Fatalf("selected rail item must stand out from unselected ones: selected=%v unselected=%v",
			selectedRail.Style.Background, unselectedRail.Style.Background)
	}
	app.WaitFor("id:skills-page", time.Second)
	app.Press("id:rail-mcp")
	app.WaitFor("id:mcp-page", time.Second)
	app.WaitFor("id:mcp-panel", time.Second)
	app.WaitForGone("id:skills-page", time.Second)
	if !app.Find("id:rail-mcp").Props.Selected || app.Find("id:rail-skills").Props.Selected {
		t.Fatal("mcp selection must move to rail-mcp and unmount skills")
	}
	app.Press("id:rail-about")
	app.WaitFor("id:about-page", time.Second)
	if !app.Find("id:rail-about").Props.Selected || app.Find("id:rail-mcp").Props.Selected || app.Find("id:rail-skills").Props.Selected {
		t.Fatal("about selection must move to rail-about")
	}
	app.Press("id:rail-usage")
	app.WaitFor("id:usage-page", time.Second)
	if !app.Find("id:rail-usage").Props.Selected || app.Find("id:rail-about").Props.Selected {
		t.Fatal("usage selection must move to rail-usage")
	}
	app.Press("id:rail-sessions")
	app.WaitFor("id:sessions-page", time.Second)
	if !app.Find("id:rail-sessions").Props.Selected || app.Find("id:rail-usage").Props.Selected {
		t.Fatal("sessions selection must move to rail-sessions")
	}
	app.Press("id:rail-providers")
	app.WaitFor("id:providers-page", time.Second)
	if !app.Find("id:rail-providers").Props.Selected || app.Find("id:rail-sessions").Props.Selected {
		t.Fatal("providers selection must move to rail-providers")
	}
	app.Press("id:rail-skills")
	app.WaitFor("id:skills-page", time.Second)
	app.WaitForGone("id:providers-page", time.Second)
	if !app.Find("id:rail-skills").Props.Selected || app.Find("id:rail-providers").Props.Selected {
		t.Fatal("skills selection must move to rail-skills")
	}
}

func TestAboutLayoutSingleColumnNoCards(t *testing.T) {
	app := startAbout(t, func() error { return nil })
	info := app.Find("id:about-info-card")
	cache := app.Find("id:about-cache-card")
	content := app.Find("id:about-content")
	infoFrame := info.WindowFrame()
	cacheFrame := cache.WindowFrame()
	if infoFrame.Size.Width <= 0 || cacheFrame.Size.Width <= 0 || infoFrame.Size.Height <= 0 || cacheFrame.Size.Height <= 0 {
		t.Fatalf("about sections have empty frames: info=%+v cache=%+v", infoFrame, cacheFrame)
	}
	if diff := infoFrame.Origin.X - cacheFrame.Origin.X; diff < -0.5 || diff > 0.5 {
		t.Fatalf("about sections must share one column left edge: info=%+v cache=%+v", infoFrame, cacheFrame)
	}
	if infoFrame.Origin.Y < cacheFrame.Origin.Y+cacheFrame.Size.Height {
		t.Fatalf("cache must sit above app info in the single column: cache=%+v info=%+v", cacheFrame, infoFrame)
	}
	for _, item := range []struct {
		id   string
		view *nsgotest.View
	}{
		{"about-content", content},
		{"about-info-card", info},
		{"about-cache-card", cache},
	} {
		style := item.view.Style
		if style.Background != 0 || style.BorderWidth != 0 || style.CornerRadius != 0 {
			t.Fatalf("%s must be plain typography without a card surface: style=%+v", item.id, style)
		}
		frame := item.view.WindowFrame()
		if frame.Origin.X < 0 || frame.Origin.Y < 0 || frame.Origin.X+frame.Size.Width > 1200.5 || frame.Origin.Y+frame.Size.Height > 800.5 {
			t.Fatalf("%s overflows window: %+v", item.id, frame)
		}
	}
	contentFrame := content.WindowFrame()
	if contentFrame.Size.Width <= 640.5 {
		t.Fatalf("about column should use the available page width without a max-width cap: %+v", contentFrame)
	}
	app.Find("id:about-tools >> text:Codex / Claude Code / OpenCode / ZCode / Grok Build / Pi / DeepSeek Harness")
	app.Find("text:版本 未知")

	app.Press("id:about-clear-caches")
	app.WaitFor("id:about-clear-cache-dialog", time.Second)
	app.Press("id:dialog-confirm")
	app.WaitFor("id:about-clear-notice", time.Second)
	if !app.Exists("id:about-clear-notice >> text:缓存已清空，下次加载会话时将全量重建。") {
		t.Fatal("clear success notification missing")
	}
	noticeFrame := app.Find("id:about-clear-notice").WindowFrame()
	if noticeFrame.Origin.X < 0 || noticeFrame.Origin.Y < 0 || noticeFrame.Origin.X+noticeFrame.Size.Width > 1200.5 || noticeFrame.Origin.Y+noticeFrame.Size.Height > 800.5 {
		t.Fatalf("notification overflows window: %+v", noticeFrame)
	}
	if app.Exists("id:about-cache-card >> role:status") ||
		app.Exists("id:about-cache-card >> text:缓存已清空，下次加载会话时将全量重建。") ||
		app.Exists("id:about-cache-card >> text:✓ 缓存已清空，下次加载会话时将全量重建。") {
		t.Fatal("cache card must not reserve a success feedback slot")
	}
}

func TestRootMountsSingleNotifierOverlay(t *testing.T) {
	testsupport.SetHome(t, testsupport.TestDir(t, "app-root-notifier-home"))
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		deps := DefaultDeps(cx)
		deps.ClearCaches = func() error { return nil }
		return Root(cx, deps)
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.WaitFor("id:skills-page", time.Second)
	app.Press("id:rail-about")
	app.WaitFor("id:about-page", time.Second)
	app.Press("id:about-clear-caches")
	app.WaitFor("id:about-clear-cache-dialog", time.Second)
	app.Press("id:dialog-confirm")
	app.WaitFor("id:about-clear-notice", time.Second)
	if got := len(app.Query("id:app-notifications")); got != 1 {
		t.Fatalf("root notification overlays = %d, want 1", got)
	}
	if !app.Exists("id:app-notifications >> id:about-clear-notice") {
		t.Fatal("root notification overlay must host about clear notice")
	}
}
