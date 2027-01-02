// dsh profile 独立目标：发现/回退、目标隔离、共享凭据引用保留、profile
// 校验与单 profile 读取错误隔离。
package providers

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"reins/internal/agents"
	"reins/internal/support"
)

func seedDshProfile(t *testing.T, home *isolated, profile string) string {
	t.Helper()
	dir, err := dshProfileDir(home.env, profile)
	if err != nil {
		t.Fatalf("dsh profile dir %s: %v", profile, err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	return dir
}

func dshStates(state *ProvidersState) []ProviderAppState {
	out := make([]ProviderAppState, 0)
	for _, appState := range state.Apps {
		if appState.App == agents.ProviderDsh {
			out = append(out, appState)
		}
	}
	return out
}

func TestDshProfilesDiscoveryFiltering(t *testing.T) {
	home := newIsolated(t)

	// profiles 目录缺失时没有 DSH 目标（不合成 desktop profile）。
	if err := os.RemoveAll(filepath.Join(home.homeDir, ".dsh")); err != nil {
		t.Fatal(err)
	}
	state := home.state(t)
	dsh := dshStates(state)
	if len(dsh) != 0 {
		t.Fatalf("no profiles should yield no dsh states: %+v", dsh)
	}
	for _, appState := range state.Apps {
		if appState.App != agents.ProviderDsh && appState.Profile != "" {
			t.Fatalf("non-dsh state must keep empty profile: %+v", appState)
		}
	}

	// 发现直接子目录：跳过隐藏目录、staging、node_modules 与普通文件，按名称排序。
	for _, name := range []string{"web", "desktop", "custom", ".hidden", ".web.staging-123"} {
		seedDshProfile(t, home, name)
	}
	profilesDir, err := dshHome(home.env)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(profilesDir, "profiles", "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(profilesDir, "profiles", "plain-file"), "not a dir")

	state = home.state(t)
	dsh = dshStates(state)
	gotProfiles := make([]string, 0, len(dsh))
	for _, appState := range dsh {
		gotProfiles = append(gotProfiles, appState.Profile)
	}
	if !slices.Equal(gotProfiles, []string{"custom", "desktop", "web"}) {
		t.Fatalf("discovered profiles = %v", gotProfiles)
	}
	for _, appState := range dsh {
		expectedPatch, err := dshProfilePatchPath(home.env, appState.Profile)
		if err != nil {
			t.Fatal(err)
		}
		if len(appState.ConfigPaths) != 2 ||
			!strings.HasSuffix(appState.ConfigPaths[0], filepath.Join("profiles", appState.Profile, "cordis.patch.yml")) ||
			!strings.HasSuffix(appState.ConfigPaths[1], ".credentials.yaml") ||
			appState.ConfigPaths[0] != support.DisplayPath(expectedPatch) {
			t.Fatalf("%s config paths = %v", appState.Profile, appState.ConfigPaths)
		}
	}

	single, err := appStateInner(home.store, home.env, agentsDsh, "web")
	if err != nil {
		t.Fatalf("web app state: %v", err)
	}
	if single.Profile != "web" || !reflectStatesEqual(*single, *findAppState(t, state, agentsDsh, "web")) {
		t.Fatalf("web single state = %+v", single)
	}
	if _, err := appStateInner(home.store, home.env, agentsDsh, ""); err == nil || !strings.Contains(err.Error(), "无效的 dsh profile") {
		t.Fatalf("empty dsh profile err = %v", err)
	}
	home.seedProvider(t, "p1", ProtocolOpenaiChatCompletions, "https://p1.test/v1")
	if _, err := applyProviderInner(home.store, home.env,
		planWithProfile("p1", agentsDsh, "missing-profile", []string{"model-a"}, "model-a", nil)); err == nil || !strings.Contains(err.Error(), "dsh profile 不存在") {
		t.Fatalf("apply to missing profile err = %v", err)
	}
	missingDir, err := dshProfileDir(home.env, "missing-profile")
	if err != nil {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(missingDir); !os.IsNotExist(statErr) {
		t.Fatalf("apply to missing profile must not create dir: err=%v", statErr)
	}
}

func TestDshProfilesDiscoveryReadErrorExposed(t *testing.T) {
	home := newIsolated(t)
	profilesDir := filepath.Join(home.homeDir, ".dsh", "profiles")
	if err := os.RemoveAll(profilesDir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(profilesDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(profilesDir, []byte("not a dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := providersStateInner(home.store, home.env); err == nil ||
		!strings.Contains(err.Error(), "读取 dsh profile 目录失败") ||
		!strings.Contains(err.Error(), "不是目录") ||
		!errors.Is(err, support.ErrNotDirectory) {
		t.Fatalf("providers state discovery error = %v", err)
	}
}

func reflectStatesEqual(a, b ProviderAppState) bool {
	return reflect.DeepEqual(a, b)
}

func TestDshProfilesIsolateApplyPreviewAndState(t *testing.T) {
	home := newIsolated(t)
	seedDshProfile(t, home, "web")
	seedDshProfile(t, home, "desktop")
	home.seedProvider(t, "p1", ProtocolOpenaiChatCompletions, "https://p1.test/v1")

	home.applyProfile(t, "p1", agentsDsh, "web", []string{"model-a"}, "model-a", new(ReasoningHigh))
	webPatch, _ := dshProfilePatchPath(home.env, "web")
	desktopPatch, _ := dshProfilePatchPath(home.env, "desktop")
	if !fileExists(webPatch) || fileExists(desktopPatch) {
		t.Fatalf("apply web should only write web patch: web=%v desktop=%v", fileExists(webPatch), fileExists(desktopPatch))
	}

	home.applyProfile(t, "p1", agentsDsh, "desktop", []string{"model-a"}, "model-a", new(ReasoningLow))
	webRoot := mustYAMLDoc(t, mustRead(t, webPatch))
	desktopRoot := mustYAMLDoc(t, mustRead(t, desktopPatch))
	if row := findPatchRow(t, webRoot, "agent-default-model"); row == nil || jstr(t, row, "config", "reasoningEffort") != "high" {
		t.Fatalf("web default row = %v", row)
	}
	if row := findPatchRow(t, desktopRoot, "agent-default-model"); row == nil || jstr(t, row, "config", "reasoningEffort") != "low" {
		t.Fatalf("desktop default row = %v", row)
	}

	// 预览只含目标 profile 的 patch 与共享凭据，并带出 profile。
	preview, err := previewApplyInner(home.store, home.env,
		planWithProfile("p1", agentsDsh, "web", []string{"model-a"}, "model-a", new(ReasoningMedium)))
	if err != nil {
		t.Fatalf("preview web: %v", err)
	}
	if preview.App != agentsDsh || preview.Profile != "web" {
		t.Fatalf("preview target = %s/%q", preview.App, preview.Profile)
	}
	webFile := previewFileBySuffix(t, preview, filepath.Join("profiles", "web", "cordis.patch.yml"))
	if strings.Contains(webFile.NewContent, "reasoningEffort: high") || !strings.Contains(webFile.NewContent, "reasoningEffort: medium") {
		t.Fatalf("web preview should reflect web only:\n%s", webFile.NewContent)
	}
	for _, file := range preview.Files {
		if strings.Contains(file.Path, filepath.Join("profiles", "desktop")) {
			t.Fatalf("web preview must not touch desktop: %s", file.Path)
		}
	}

	// 状态拆开为 web/desktop 两个目标，默认档互不串扰。
	state := home.state(t)
	webState := findAppState(t, state, agentsDsh, "web")
	desktopState := findAppState(t, state, agentsDsh, "desktop")
	if webState.DefaultReasoningLevel == nil || *webState.DefaultReasoningLevel != ReasoningHigh {
		t.Fatalf("web state level = %v", webState.DefaultReasoningLevel)
	}
	if desktopState.DefaultReasoningLevel == nil || *desktopState.DefaultReasoningLevel != ReasoningLow {
		t.Fatalf("desktop state level = %v", desktopState.DefaultReasoningLevel)
	}
	if len(webState.Entries) != 1 || len(desktopState.Entries) != 1 ||
		webState.Entries[0].Status != EntryStatusApplied || desktopState.Entries[0].Status != EntryStatusApplied {
		t.Fatalf("isolated entries web=%+v desktop=%+v", webState.Entries, desktopState.Entries)
	}

	// 只改 web 的 base URL 配置漂移；desktop 保持 applied。
	editPatch(t, webPatch, func(root *yaml.Node) {
		row := findRow(root.Content, "llm-pi-ai")
		providers := support.NodeGet(support.NodeGet(row, "config"), "providers")
		route := support.NodeGet(providers, "reins-p1")
		support.NodeSet(route, "baseURL", support.YStr("https://stale.test/v1"))
	})
	state = home.state(t)
	if st := findAppState(t, state, agentsDsh, "web"); len(st.Entries) != 1 || st.Entries[0].Status != EntryStatusDrifted {
		t.Fatalf("web should be drifted: %+v", st.Entries)
	}
	if st := findAppState(t, state, agentsDsh, "desktop"); len(st.Entries) != 1 || st.Entries[0].Status != EntryStatusApplied {
		t.Fatalf("desktop should stay applied: %+v", st.Entries)
	}
}

func TestDshProfilesShareCredentialsAndRemoveOnlyWhenUnreferenced(t *testing.T) {
	home := newIsolated(t)
	seedDshProfile(t, home, "web")
	seedDshProfile(t, home, "desktop")
	home.seedProvider(t, "p1", ProtocolOpenaiChatCompletions, "https://p1.test/v1")
	credentialsPath := dshCredentialsOf(t, home)
	mustWrite(t, credentialsPath, "version: 1\nrefs:\n  OTHER_KEY: other-secret\n")

	home.applyProfile(t, "p1", agentsDsh, "web", []string{"model-a"}, "model-a", nil)
	home.applyProfile(t, "p1", agentsDsh, "desktop", []string{"model-a"}, "model-a", nil)
	assertOwnerOnly(t, credentialsPath)
	creds := mustYAMLDoc(t, mustRead(t, credentialsPath))
	if jstr(t, creds, "refs", "REINS_P1") != "sk-test-secret" || jstr(t, creds, "refs", "OTHER_KEY") != "other-secret" {
		t.Fatalf("shared credentials = %v", creds)
	}

	// 移除 web：只清 web patch/default，共享凭据仍被 desktop 引用而保留。
	if err := home.removeFromProfile(t, "p1", agentsDsh, "web"); err != nil {
		t.Fatalf("remove web: %v", err)
	}
	webPatch, _ := dshProfilePatchPath(home.env, "web")
	desktopPatch, _ := dshProfilePatchPath(home.env, "desktop")
	if dshRouteExists(mustYAMLDoc(t, mustRead(t, webPatch)), "reins-p1") {
		t.Fatal("web route should be removed")
	}
	if !dshRouteExists(mustYAMLDoc(t, mustRead(t, desktopPatch)), "reins-p1") {
		t.Fatal("desktop route must remain")
	}
	creds = mustYAMLDoc(t, mustRead(t, credentialsPath))
	if jstr(t, creds, "refs", "REINS_P1") != "sk-test-secret" {
		t.Fatalf("credential must stay while desktop references it: %v", creds)
	}

	// 移除 desktop：最后一个引用消失，只删自己的 ref，保留外部 ref 与 records。
	if err := home.removeFromProfile(t, "p1", agentsDsh, "desktop"); err != nil {
		t.Fatalf("remove desktop: %v", err)
	}
	creds = mustYAMLDoc(t, mustRead(t, credentialsPath))
	if jopt(creds, "refs", "REINS_P1") != nil || jstr(t, creds, "refs", "OTHER_KEY") != "other-secret" {
		t.Fatalf("credential should be removed after last reference: %v", creds)
	}
	if jpath(t, creds, "version") != 1 {
		t.Fatalf("credential version = %v", jpath(t, creds, "version"))
	}
}

func TestDshRemoveKeepsCredentialReferencedByCurrentProfileOtherEntryOrGlobal(t *testing.T) {
	// 当前 profile 仍有其它条目引用同一 ref：移除 provider 后凭据保留。
	home := newIsolated(t)
	seedDshProfile(t, home, "web")
	home.seedProvider(t, "p1", ProtocolOpenaiChatCompletions, "https://p1.test/v1")
	home.applyProfile(t, "p1", agentsDsh, "web", []string{"model-a"}, "model-a", nil)
	webPatch, _ := dshProfilePatchPath(home.env, "web")
	editPatch(t, webPatch, func(root *yaml.Node) {
		table := llmProviders(findRow(root.Content, "llm-pi-ai"))
		extra := support.YMap(
			[2]*yaml.Node{support.YStr("baseURL"), support.YStr("https://other.test/v1")},
			[2]*yaml.Node{support.YStr("apiKeyEnv"), support.YStr(apiKeyRef("p1"))},
		)
		support.NodeSet(table, "other-gw", extra)
	})
	credentialsPath := dshCredentialsOf(t, home)
	if err := home.removeFromProfile(t, "p1", agentsDsh, "web"); err != nil {
		t.Fatalf("remove web: %v", err)
	}
	creds := mustYAMLDoc(t, mustRead(t, credentialsPath))
	if jstr(t, creds, "refs", "REINS_P1") != "sk-test-secret" {
		t.Fatalf("credential must stay while current profile other entry references it: %v", creds)
	}

	// 全局 patch 仍引用同一 ref：移除最后一个 profile 后凭据保留。
	home2 := newIsolated(t)
	seedDshProfile(t, home2, "web")
	home2.seedProvider(t, "p1", ProtocolOpenaiChatCompletions, "https://p1.test/v1")
	home2.applyProfile(t, "p1", agentsDsh, "web", []string{"model-a"}, "model-a", nil)
	globalPatch, err := dshPatchPath(home2.env)
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, globalPatch, "- id: llm-pi-ai\n  name: '@deepseek-ai/dsh-llm-pi-ai'\n  config:\n    providers:\n      other-gw:\n        baseURL: https://other.test/v1\n        apiKeyEnv: "+apiKeyRef("p1")+"\n")
	credentials2 := dshCredentialsOf(t, home2)
	if err := home2.removeFromProfile(t, "p1", agentsDsh, "web"); err != nil {
		t.Fatalf("remove web with global ref: %v", err)
	}
	creds = mustYAMLDoc(t, mustRead(t, credentials2))
	if jstr(t, creds, "refs", "REINS_P1") != "sk-test-secret" {
		t.Fatalf("credential must stay while global patch references it: %v", creds)
	}
}

func TestDshProfilesExternalRemovalIsScoped(t *testing.T) {
	home := newIsolated(t)
	seedDshProfile(t, home, "web")
	seedDshProfile(t, home, "desktop")
	for _, profile := range []string{"web", "desktop"} {
		path, _ := dshProfilePatchPath(home.env, profile)
		mustWrite(t, path, "- id: llm-pi-ai\n  name: '@deepseek-ai/dsh-llm-pi-ai'\n  config:\n    providers:\n      other-gw:\n        baseURL: https://other.test/v1\n- id: agent-default-model\n  name: '@deepseek-ai/dsh-agent-default-model'\n  config:\n    provider: other-gw\n    model: other-model\n")
	}
	if err := home.removeExternalProfile(t, agentsDsh, "web", "other-gw"); err != nil {
		t.Fatalf("remove external web: %v", err)
	}
	webPatch, _ := dshProfilePatchPath(home.env, "web")
	desktopPatch, _ := dshProfilePatchPath(home.env, "desktop")
	if dshRouteExists(mustYAMLDoc(t, mustRead(t, webPatch)), "other-gw") {
		t.Fatal("web external should be removed")
	}
	if !dshRouteExists(mustYAMLDoc(t, mustRead(t, desktopPatch)), "other-gw") {
		t.Fatal("desktop external must remain")
	}
}

func TestDshProfileValidationAndNonDshRejects(t *testing.T) {
	home := newIsolated(t)
	home.seedProvider(t, "p1", ProtocolOpenaiChatCompletions, "https://p1.test/v1")

	for _, profile := range []string{"", "../escape", "a/b", `a\b`, ".", "..", "node_modules"} {
		if _, err := previewApplyInner(home.store, home.env,
			planWithProfile("p1", agentsDsh, profile, []string{"model-a"}, "model-a", nil)); err == nil || !strings.Contains(err.Error(), "无效的 dsh profile") {
			t.Fatalf("preview invalid profile %q err = %v", profile, err)
		}
		if _, err := applyProviderInner(home.store, home.env,
			planWithProfile("p1", agentsDsh, profile, []string{"model-a"}, "model-a", nil)); err == nil || !strings.Contains(err.Error(), "无效的 dsh profile") {
			t.Fatalf("apply invalid profile %q err = %v", profile, err)
		}
	}

	wantUnsupported := "工具 Codex 不支持 profile：web。"
	if _, err := appStateInner(home.store, home.env, agentsCodex, "web"); err == nil || err.Error() != wantUnsupported {
		t.Fatalf("appState non-dsh profile err = %v", err)
	}
	if _, err := previewApplyInner(home.store, home.env,
		planWithProfile("p1", agentsCodex, "web", []string{"model-a"}, "model-a", nil)); err == nil || err.Error() != wantUnsupported {
		t.Fatalf("preview non-dsh profile err = %v", err)
	}
	if _, err := applyProviderInner(home.store, home.env,
		planWithProfile("p1", agentsCodex, "web", []string{"model-a"}, "model-a", nil)); err == nil || err.Error() != wantUnsupported {
		t.Fatalf("apply non-dsh profile err = %v", err)
	}
	if _, err := removeProviderFromAppInner(home.store, home.env, "p1", agentsCodex, "web"); err == nil || err.Error() != wantUnsupported {
		t.Fatalf("remove non-dsh profile err = %v", err)
	}
	if _, err := removeExternalEntryInner(home.env, agentsCodex, "web", "ext"); err == nil || err.Error() != wantUnsupported {
		t.Fatalf("remove external non-dsh profile err = %v", err)
	}
}

func TestDshProfilesInvalidEachProfileLoadErrorIsolation(t *testing.T) {
	home := newIsolated(t)
	seedDshProfile(t, home, "web")
	seedDshProfile(t, home, "desktop")
	webPatch, _ := dshProfilePatchPath(home.env, "web")
	desktopPatch, _ := dshProfilePatchPath(home.env, "desktop")
	mustWrite(t, webPatch, "- id: llm-pi-ai\n  config: [unclosed\n")
	mustWrite(t, desktopPatch, "- id: llm-pi-ai\n  name: '@deepseek-ai/dsh-llm-pi-ai'\n  config:\n    providers:\n      other-gw:\n        baseURL: https://other.test/v1\n")

	state, err := providersStateInner(home.store, home.env)
	if err != nil {
		t.Fatalf("full state should not fail on one broken profile: %v", err)
	}
	webState := findAppState(t, state, agentsDsh, "web")
	desktopState := findAppState(t, state, agentsDsh, "desktop")
	if webState.LoadError == nil || len(webState.Entries) != 0 {
		t.Fatalf("web should report load error only: %+v", webState)
	}
	if desktopState.LoadError != nil || len(desktopState.Entries) != 1 || desktopState.Entries[0].Status != EntryStatusExternal {
		t.Fatalf("desktop should stay readable: %+v", desktopState)
	}
}

func TestDshProfilesPreviewCleansGlobalLegacyWithoutWriting(t *testing.T) {
	home := newIsolated(t)
	seedDshProfile(t, home, "web")
	home.seedProvider(t, "p1", ProtocolOpenaiChatCompletions, "https://p1.test/v1")
	globalPatch, err := dshPatchPath(home.env)
	if err != nil {
		t.Fatal(err)
	}
	legacy := "- insert:\n    - id: memory-memorix\n      name: '@deepseek-ai/dsh-mcp-client'\n- id: llm-pi-ai\n  name: '@deepseek-ai/dsh-llm-pi-ai'\n  config:\n    providers:\n      reins-old:\n        baseURL: https://old.test/v1\n        api: openai-completions\n"
	mustWrite(t, globalPatch, legacy)

	preview, err := previewApplyInner(home.store, home.env,
		planWithProfile("p1", agentsDsh, "web", []string{"model-a"}, "model-a", nil))
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	globalPreview := previewFileBySuffix(t, preview, filepath.Join(".dsh", "cordis.patch.yml"))
	if !strings.Contains(globalPreview.OldContent, "reins-old") || strings.Contains(globalPreview.NewContent, "llm-pi-ai") ||
		!strings.Contains(globalPreview.NewContent, "memory-memorix") {
		t.Fatalf("global cleanup preview = old:%s new:%s", globalPreview.OldContent, globalPreview.NewContent)
	}
	if content := mustRead(t, globalPatch); content != legacy {
		t.Fatalf("preview must not write global patch: %s", content)
	}

	if _, err := applyProviderInner(home.store, home.env,
		planWithProfile("p1", agentsDsh, "web", []string{"model-a"}, "model-a", nil)); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if content := mustRead(t, globalPatch); strings.Contains(content, "llm-pi-ai") || !strings.Contains(content, "memory-memorix") {
		t.Fatalf("apply should clean only reins-only global llm row: %s", content)
	}
	webPatch, _ := dshProfilePatchPath(home.env, "web")
	if !dshRouteExists(mustYAMLDoc(t, mustRead(t, webPatch)), "reins-p1") {
		t.Fatal("web profile route missing after apply")
	}
}

func dshRouteExists(root any, entryKey string) bool {
	items, ok := root.([]any)
	if !ok {
		return false
	}
	for _, item := range items {
		object, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if id, _ := object["id"].(string); id != "llm-pi-ai" {
			continue
		}
		config, _ := object["config"].(map[string]any)
		providers, _ := config["providers"].(map[string]any)
		_, exists := providers[entryKey]
		return exists
	}
	return false
}
