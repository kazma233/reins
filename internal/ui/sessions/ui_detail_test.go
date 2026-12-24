package sessions

import (
	"errors"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/session"
)

func richOverview(summary session.SessionSummary) session.SessionOverview {
	cwd := "/work/project"
	branch := "main"
	created := int64(1700000000000)
	updated := int64(1700000100000)
	messageCount := 999
	eventCount := 4242
	summary.Cwd = &cwd
	summary.GitBranch = &branch
	summary.CreatedAt = &created
	summary.UpdatedAt = &updated
	summary.Models = []session.SessionModel{{Provider: "prov", Model: "m1"}, {Model: "m2"}}
	summary.TokenUsage = &session.SessionTokenUsage{InputTokens: 110, OutputTokens: 20, CacheReadTokens: 1200, CacheWriteTokens: 40}
	return session.SessionOverview{
		Summary:      summary,
		SourcePaths:  []string{summary.TranscriptPath, "/tmp/SHOULD_NOT_RENDER.jsonl"},
		MessageCount: &messageCount,
		EventCount:   &eventCount,
		Agents: []session.SessionAgent{
			{SessionID: summary.SourceSessionID, Label: "主 Agent", IsRoot: true},
			{SessionID: "child-1", Label: "Explore"},
			{SessionID: "child-2", Label: "Explore"},
			{SessionID: "child-3", Label: "Planner"},
		},
	}
}

func TestSESS07SESS08DetailLoadPlaceholderErrorRetryAndFields(t *testing.T) {
	t.Run("placeholder while loading then rich overview fields", func(t *testing.T) {
		overviewGate := newGate()
		api := immediateFakeAPI()
		alpha := testSummary(session.SourceCodex, "alpha", "Alpha Session")
		beta := testSummary(session.SourceCodex, "beta", "Beta Session")
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			items := []session.SessionSummary{alpha, beta}
			return pageOf(items, offset, limit, len(items), nil, false, nil), nil
		}
		api.overview = func(source, sessionID string) (session.SessionOverview, error) {
			overviewGate.wait()
			return richOverview(alpha), nil
		}
		app, st := startSessionsApp(t, api, nsgotest.ManualFrames())
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		app.WaitFor("id:sessions-detail-page", 2*time.Second)
		app.WaitFor("id:sessions-back", 2*time.Second)
		if got := app.Find("id:sessions-back").Props.Label; got != "返回会话列表" {
			t.Fatalf("back label = %q", got)
		}
		if !containsText(app, "返回会话列表") || containsText(app, "←") {
			t.Fatalf("back button must render one arrow icon plus plain text label: %v", app.Texts())
		}
		app.WaitFor("id:sessions-detail-loading", 2*time.Second)
		if !containsText(app, "正在加载会话详情...") || !containsText(app, "已用时 0.0s") {
			t.Fatalf("loading overlay texts missing: %v", app.Texts())
		}
		app.Advance(100 * time.Millisecond)
		if !containsText(app, "已用时 0.1s") {
			t.Fatalf("detail elapsed did not tick: %v", app.Texts())
		}
		// The placeholder overview renders list summary fields immediately.
		for _, want := range []string{"Alpha Session", "alpha", "/tmp/codex/alpha.jsonl", "来源", "分支", "工作目录", "未知"} {
			if !containsText(app, want) {
				t.Errorf("placeholder missing %q: %v", want, app.Texts())
			}
		}
		app.WaitUntil(2*time.Second, func() bool { return api.countMethod("GetSessionOverview") >= 1 })
		if api.countMethod("GetSessionOverview") != 1 {
			t.Fatalf("overview calls = %d", api.countMethod("GetSessionOverview"))
		}
		overviewGate.release()
		app.WaitForGone("id:sessions-detail-loading", 2*time.Second)
		waitForText(t, app, "main")
		for _, want := range []string{
			"/work/project", "prov/m1、m2", "命中率 91.6%",
			"输入 110 (110)", "输出 20 (20)", "缓存读 1.2k (1,200)", "缓存写 40 (40)",
			"Explore · child-1", "Explore · child-2", "Planner",
		} {
			if !containsText(app, want) {
				t.Errorf("overview missing %q: %v", want, app.Texts())
			}
		}
		if containsText(app, "主 Agent") || containsText(app, "SHOULD_NOT_RENDER") || containsText(app, "4242") {
			t.Fatalf("overview leaked hidden fields: %v", app.Texts())
		}
		// Timeline loaded with the summary's messages.
		waitForText(t, app, "已显示 2 条消息")
		waitForText(t, app, "你好，有什么可以帮你？")

		// Back keeps selection and active card; reopening same session reuses overview.
		app.Press("id:sessions-back")
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		if got := readState(t, app, st, func(st *State) string { return st.selectedKey.Get() }); got != "codex:alpha" {
			t.Fatalf("selected key after back = %q", got)
		}
		app.Press("id:session-card-codex:alpha")
		app.WaitFor("id:sessions-detail-page", 2*time.Second)
		waitForText(t, app, "main")
		app.WaitUntil(2*time.Second, func() bool { return !app.Exists("id:sessions-detail-loading") })
		if api.countMethod("GetSessionOverview") != 1 {
			t.Fatalf("same session reopen refetched overview: %d", api.countMethod("GetSessionOverview"))
		}
	})

	t.Run("detail error fallback and retry", func(t *testing.T) {
		api := immediateFakeAPI()
		overviewCalls := 0
		api.overview = func(source, sessionID string) (session.SessionOverview, error) {
			overviewCalls++
			if overviewCalls == 1 {
				return session.SessionOverview{}, errors.New("")
			}
			summary := testSummary(session.SourceCodex, "alpha", "Alpha Session")
			o := richOverview(summary)
			o.Summary.GitBranch = strPtr("recovered")
			return o, nil
		}
		app, _ := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		app.WaitFor("id:sessions-detail-error", 2*time.Second)
		waitForText(t, app, "加载会话详情失败。")
		if app.Exists("id:session-detail-title") {
			t.Fatal("detail error should replace detail body")
		}
		app.Press("id:sessions-detail-error-retry")
		waitForText(t, app, "recovered")
		app.WaitForGone("id:sessions-detail-error", 2*time.Second)
		if overviewCalls != 2 {
			t.Fatalf("overview calls = %d, want 2", overviewCalls)
		}
	})

	t.Run("explicit detail error text preserved", func(t *testing.T) {
		api := immediateFakeAPI()
		api.overview = func(source, sessionID string) (session.SessionOverview, error) {
			return session.SessionOverview{}, errors.New("详情炸了")
		}
		app, _ := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		waitForText(t, app, "详情炸了")
	})

	t.Run("latest wins when switching sessions mid-load", func(t *testing.T) {
		alphaGate := newGate()
		api := immediateFakeAPI()
		alpha := testSummary(session.SourceCodex, "alpha", "Alpha Session")
		beta := testSummary(session.SourceCodex, "beta", "Beta Session")
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			items := []session.SessionSummary{alpha, beta}
			return pageOf(items, offset, limit, len(items), nil, false, nil), nil
		}
		api.overview = func(source, sessionID string) (session.SessionOverview, error) {
			summary := alpha
			branch := "alpha-branch"
			if sessionID == "beta" {
				summary = beta
				branch = "beta-branch"
			} else {
				alphaGate.wait()
			}
			o := richOverview(summary)
			o.Summary.GitBranch = &branch
			return o, nil
		}
		app, st := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		app.WaitFor("id:sessions-detail-page", 2*time.Second)
		app.Press("id:sessions-back")
		app.WaitFor("id:session-card-codex:beta", 2*time.Second)
		app.Press("id:session-card-codex:beta")
		app.WaitFor("id:sessions-detail-page", 2*time.Second)
		waitForText(t, app, "beta-branch")
		alphaGate.release()
		app.Settle()
		app.WaitUntil(2*time.Second, func() bool {
			return readState(t, app, st, func(st *State) string {
				if st.overview.Get() == nil {
					return ""
				}
				return st.overview.Get().Summary.SourceSessionID
			}) == "beta"
		})
		if !containsText(app, "Beta Session") || containsText(app, "alpha-branch") {
			t.Fatalf("stale overview overwrote newer detail: %v", app.Texts())
		}
	})

	t.Run("empty and skeleton detail states without selection", func(t *testing.T) {
		api := immediateFakeAPI()
		app, st := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Post(func() { st.loadingDetail.Set(true) })
		app.Post(func() { st.view.Set(viewDetail) })
		// Ordering of two posts is preserved.
		app.WaitFor("id:sessions-detail-skeleton", 2*time.Second)
		app.Post(func() { st.loadingDetail.Set(false) })
		app.WaitFor("id:sessions-detail-empty", 2*time.Second)
		waitForText(t, app, "请选择一个会话以查看其转录内容和元数据。")
	})
}

func TestSESS08OverviewDefaultsAndAgentTabs(t *testing.T) {
	api := immediateFakeAPI()
	summary := testSummary(session.SourceCodex, "alpha", "Alpha Session")
	api.overview = func(source, sessionID string) (session.SessionOverview, error) {
		o := richOverview(summary)
		o.Summary.GitBranch = nil
		o.Summary.Cwd = nil
		o.Summary.CreatedAt = nil
		o.Summary.UpdatedAt = nil
		o.Summary.Models = []session.SessionModel{}
		o.Summary.TokenUsage = nil
		o.Agents = []session.SessionAgent{{SessionID: "alpha", Label: "Root", IsRoot: true}}
		return o, nil
	}
	app, _ := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	app.Press("id:session-card-codex:alpha")
	app.WaitFor("id:sessions-detail-page", 2*time.Second)
	waitForText(t, app, "Alpha Session")
	app.WaitUntil(2*time.Second, func() bool { return !app.Exists("id:sessions-detail-loading") })
	texts := app.Texts()
	unknownCount := 0
	for _, text := range texts {
		if text == "未知" {
			unknownCount++
		}
	}
	if unknownCount < 4 {
		t.Fatalf("expected 未知 for missing fields, got %d in %v", unknownCount, texts)
	}
	if containsText(app, "模型") || containsText(app, "Token 消耗") {
		t.Fatalf("empty models/token should not render: %v", texts)
	}
	if app.Exists("id:sessions-agent-tabs") {
		t.Fatal("agent tabs should hide when no non-root agents")
	}
}
