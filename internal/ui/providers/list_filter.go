package providers

import (
	"sort"
	"strings"

	domain "reins/internal/providers"
)

func sortedProvidersFiltered(state *domain.ProvidersState, query string) []domain.ProviderView {
	if state == nil {
		return nil
	}
	providers := make([]domain.ProviderView, len(state.Providers))
	copy(providers, state.Providers)
	sort.SliceStable(providers, func(i, j int) bool { return providers[i].ID < providers[j].ID })
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return providers
	}
	out := make([]domain.ProviderView, 0, len(providers))
	for _, provider := range providers {
		haystack := strings.ToLower(strings.Join([]string{
			provider.Label, provider.ID, provider.BaseURL, protocolLabel(provider.Protocol),
		}, " "))
		if strings.Contains(haystack, q) {
			out = append(out, provider)
		}
	}
	return out
}

// 供测试与工具抽屉复用：当前工具卡片里 provider 的展示标签。
func entryPrimaryLabel(entry domain.ProviderAppEntry, providers []domain.ProviderView) string {
	if entry.Status == domain.EntryStatusExternal {
		if entry.Label != nil {
			return *entry.Label
		}
		return "外部配置"
	}
	if label := entryProviderLabel(entry, providers); label != nil {
		return *label
	}
	return entry.Key
}
