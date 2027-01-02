package providers

import (
	"fmt"
	"strings"

	domain "reins/internal/providers"
)

// ---------------------------------------------------------------------------
// 模型目录加入
// ---------------------------------------------------------------------------

func modelIDKey(id string) string {
	return strings.TrimSpace(id)
}

func hasModelId(ids []string, id string) bool {
	key := modelIDKey(id)
	for _, existing := range ids {
		if modelIDKey(existing) == key {
			return true
		}
	}
	return false
}

func mergeFetchedModels(existing []ProviderModelForm, fetched []domain.FetchedModel) ([]ProviderModelForm, []domain.FetchedModel) {
	seen := map[string]bool{}
	for _, model := range existing {
		seen[modelIDKey(model.ID)] = true
	}
	added := make([]ProviderModelForm, 0)
	skipped := make([]domain.FetchedModel, 0)
	for _, model := range fetched {
		key := modelIDKey(model.ID)
		if seen[key] {
			skipped = append(skipped, model)
			continue
		}
		seen[key] = true
		row := emptyModelForm(model.ID)
		row.ID = model.ID
		if model.Name != nil {
			row.Label = *model.Name
		} else {
			row.Label = model.ID
		}
		added = append(added, row)
	}
	return added, skipped
}

// ---------------------------------------------------------------------------
// 拉取请求描述
// ---------------------------------------------------------------------------

func describeAttempt(attempt domain.FetchModelsAttempt) string {
	if attempt.Status == 0 {
		if attempt.Detail != "" {
			return attempt.Detail
		}
		return "未收到响应"
	}
	status := fmt.Sprintf("HTTP %d", attempt.Status)
	if attempt.StatusText != "" {
		status += " " + attempt.StatusText
	}
	if attempt.Detail != "" {
		return status + " · " + attempt.Detail
	}
	return status
}
