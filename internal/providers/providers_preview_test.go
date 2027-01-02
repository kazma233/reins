// 应用预览：返回旧/新原文且不写盘、不脱敏；附带各适配器测试共用的预览
// 文件断言工具。
package providers

import (
	"strings"
	"testing"
)

func previewFileBySuffix(t *testing.T, preview *ProviderApplyPreview, suffix string) ProviderFilePreview {
	t.Helper()
	for _, file := range preview.Files {
		if strings.HasSuffix(file.Path, suffix) {
			return file
		}
	}
	t.Fatalf("预览缺少文件后缀 %s：%+v", suffix, preview.Files)
	return ProviderFilePreview{}
}

// renderAllPreviews：把每个文件的旧/新原文拼成一段文本，供预览断言使用。
func renderAllPreviews(t *testing.T, preview *ProviderApplyPreview) string {
	t.Helper()
	var builder strings.Builder
	for _, file := range preview.Files {
		builder.WriteString(file.OldContent)
		builder.WriteString("\n")
		builder.WriteString(file.NewContent)
		builder.WriteString("\n")
	}
	return builder.String()
}

// 预览返回旧/新原文且不写盘；API Key 不做脱敏。
func TestPreviewShowsRawContentAndDoesNotWrite(t *testing.T) {
	home := newIsolated(t)
	home.seedModel(t, "p1", "model-a")

	preview, err := previewApplyInner(home.store, home.env,
		plan("p1", agentsCodex, []string{"model-a"}, "model-a", nil))
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	config := previewFileBySuffix(t, preview, "config.toml")
	if config.Exists || config.OldContent != "" {
		t.Fatalf("目标文件尚不存在应为空旧内容：%+v", config)
	}
	if !strings.Contains(config.NewContent, `experimental_bearer_token = 'sk-test-secret'`) {
		t.Fatalf("预览新内容应直接含真实 Key：\n%s", config.NewContent)
	}
	if strings.Contains(config.NewContent, "******") {
		t.Fatal("不应再出现脱敏占位")
	}
	mustNotExist(t, mustCodexConfigPath(t, home.env))

	// 缺 Key 时预览直接报错。
	home.clearKey(t, "p1")
	if _, err := previewApplyInner(home.store, home.env,
		plan("p1", agentsCodex, []string{"model-a"}, "model-a", nil)); err == nil {
		t.Fatal("缺 Key 预览应报错")
	}
}

// 先 apply 再 preview：旧文件与新内容都返回真实原文，不脱敏。
func TestPreviewAfterApplyShowsRawOldAndNewContent(t *testing.T) {
	home := newIsolated(t)
	home.seedModel(t, "p1", "model-a")

	home.apply(t, "p1", agentsCodex, []string{"model-a"}, "model-a", nil)
	preview, err := previewApplyInner(home.store, home.env,
		plan("p1", agentsCodex, []string{"model-a"}, "model-a", nil))
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	config := previewFileBySuffix(t, preview, "config.toml")
	if !config.Exists || !strings.Contains(config.OldContent, "sk-test-secret") ||
		!strings.Contains(config.NewContent, "sk-test-secret") {
		t.Fatalf("旧/新原文都应含真实 Key：\nold:\n%s\nnew:\n%s", config.OldContent, config.NewContent)
	}
	if strings.Contains(config.OldContent, "******") || strings.Contains(config.NewContent, "******") {
		t.Fatal("不应再出现脱敏占位")
	}
}
