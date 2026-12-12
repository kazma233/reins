// service_test.go：session 域 Wails 薄壳的测试适配器（决策记录
// 2026-12-13-service-shell-test-surface.md）。壳内真东西是 source_app 的
// wire 串解析（ParseSourceApp，文案与 Rust SourceApp::from_str 逐字一致）：
// 合法串委托命令层，未知串在壳内拒绝。
package session

import "testing"

func TestSessionServiceShell(t *testing.T) {
	tempHome := testsupportHomeDir(t)
	homeGuard(t, tempHome)
	svc := NewSessionService(NewSessionIndexState())

	// 正常路径：合法 wire 串解析通过并委托命令层（空索引返回空页）。
	page, err := svc.ListSessions("codex", nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("ListSessions(codex): %v", err)
	}
	if len(page.Sessions) != 0 {
		t.Fatalf("空索引不该有会话：%+v", page.Sessions)
	}

	// 解析报错：四个取数命令的未知 source_app 都在壳内拒绝，文案逐字一致。
	for _, tc := range []struct {
		name string
		act  func() error
	}{
		{"GetSessionOverview", func() error {
			_, err := svc.GetSessionOverview("ghost", "session-1")
			return err
		}},
		{"GetSessionMessages", func() error {
			_, err := svc.GetSessionMessages("ghost", "session-1")
			return err
		}},
		{"GetSessionAgentMessages", func() error {
			_, err := svc.GetSessionAgentMessages("ghost", "session-1", "agent-1")
			return err
		}},
		{"GetSessionEvents", func() error {
			_, err := svc.GetSessionEvents("ghost", "session-1")
			return err
		}},
	} {
		err := tc.act()
		if err == nil || err.Error() != "Unsupported source app: ghost" {
			t.Fatalf("%s: got %v, want %q", tc.name, err, "Unsupported source app: ghost")
		}
	}
}
