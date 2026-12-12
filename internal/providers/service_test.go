// service_test.go：providers 域 Wails 薄壳的测试适配器（决策记录
// 2026-12-13-service-shell-test-surface.md）。壳内真东西是 wire 串 → 枚举的
// 解析边界（Rust serde 反序列化的对应物）：正常路径解析通过并委托 inner，
// 未知 wire 串在壳内拒绝且文案逐字固定。
package providers

import (
	"testing"

	"reins/internal/testsupport"
)

func TestProvidersServiceShell(t *testing.T) {
	dir := testsupport.TestDir(t, "providers-shell")
	svc := NewProvidersService(NewProviderConfigStoreAt(dir))

	// 正常路径：合法 wire 串解析通过并委托 inner（空 store 也给得出工具状态）。
	if _, err := svc.GetProviderAppState("codex"); err != nil {
		t.Fatalf("GetProviderAppState(codex): %v", err)
	}

	// 解析报错表：未知 wire 串壳内拒绝，文案与未知工具的域内报错同款。
	cases := []struct {
		name string
		act  func() error
		want string
	}{
		{"unknown app", func() error {
			_, err := svc.GetProviderAppState("ghost")
			return err
		}, "未知的工具：ghost"},
		{"unknown protocol", func() error {
			_, err := svc.FetchProviderModelsDirect("bogus", "https://example.invalid", "key")
			return err
		}, "未知协议：bogus"},
		{"unknown reasoning level", func() error {
			level := "bogus"
			return svc.SetProviderAppReasoningLevel("codex", &level)
		}, "未知思考等级：bogus"},
	}
	for _, tc := range cases {
		err := tc.act()
		if err == nil || err.Error() != tc.want {
			t.Fatalf("%s: got %v, want %q", tc.name, err, tc.want)
		}
	}
}
