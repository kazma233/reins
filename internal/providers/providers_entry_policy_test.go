// 跨适配器的条目策略：注册键固定 reins- 前缀、平台删除被 Claude 引用阻断。
package providers

import (
	"strings"
	"testing"
)

func TestDeleteProviderBlockedByClaudeReferenceThenSucceeds(t *testing.T) {
	home := newIsolated(t)
	home.seedProvider(t, "agg", ProtocolAnthropicMessages, "https://agg.test/api")
	home.apply(t, "agg", agentsClaude, []string{"model-a"}, "model-a", nil)

	_, err := deleteProviderInner(home.store, home.env, "agg")
	if err == nil {
		t.Fatal("Claude 引用中的平台不应允许删除")
	}
	if !strings.Contains(err.Error(), "Claude Code") {
		t.Fatalf("错误应点名 Claude Code：%s", err.Error())
	}

	if err := home.removeFrom(t, "agg", agentsClaude); err != nil {
		t.Fatalf("remove: %v", err)
	}
	result, err := deleteProviderInner(home.store, home.env, "agg")
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if !strings.Contains(result.Detail, "已删除") {
		t.Fatalf("detail: %s", result.Detail)
	}
	state, err := providersStateInner(home.store, home.env)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Providers) != 0 {
		t.Fatalf("providers: %d", len(state.Providers))
	}
	// 明文 Key 随平台条目一起从文件里消失。
	raw := mustRead(t, home.store.ConfigPath())
	if strings.Contains(raw, "sk-test-secret") {
		t.Fatalf("Key 应随删除消失：\n%s", raw)
	}
}

func TestRegistrationKeyUsesReinsPrefix(t *testing.T) {
	if got := RegistrationKey("openrouter"); got != "reins-openrouter" {
		t.Fatalf("registration key: %s", got)
	}
}
