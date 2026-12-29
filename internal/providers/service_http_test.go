package providers

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"reins/internal/testsupport"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

// 应用层注入的 HTTP client 必须用于模型拉取与 models.dev 目录请求；未设 Timeout
// 的注入 client 按操作补齐固定超时且不改写调用方原 client。
func TestProvidersServiceInjectedHTTPClientUsedForCatalogRequests(t *testing.T) {
	dir := testsupport.TestDir(t, "providers-injected-client")
	var mu sync.Mutex
	var seen []string
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		mu.Lock()
		seen = append(seen, request.URL.String())
		mu.Unlock()
		body := `{"data":[{"id":"injected-model"}]}`
		if request.URL.Host == "models.dev" {
			body = `{"openrouter":{"models":{"claude-x":{"name":"Claude X"}}}}`
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    request,
		}, nil
	})}
	svc := NewProvidersService(NewProviderConfigStoreAt(dir)).WithHTTPClient(client)

	result, err := svc.FetchProviderModelsDirect(string(ProtocolOpenaiChatCompletions), "https://provider.test/v1", "sk-probe")
	if err != nil {
		t.Fatalf("FetchProviderModelsDirect: %v", err)
	}
	if result.Error != nil || len(result.Models) != 1 || result.Models[0].ID != "injected-model" {
		t.Fatalf("fetched models = %+v", result)
	}

	force := true
	match, err := svc.FetchModelsdevCatalog("openrouter", "claude-x", &force)
	if err != nil {
		t.Fatalf("FetchModelsdevCatalog: %v", err)
	}
	if match.Status != MatchExact || match.Meta == nil {
		t.Fatalf("models.dev match = %+v", match)
	}

	mu.Lock()
	got := append([]string{}, seen...)
	mu.Unlock()
	if len(got) != 2 || got[0] != "https://provider.test/v1/models" || got[1] != modelsdevURL {
		t.Fatalf("injected client requests = %v", got)
	}
	if client.Timeout != 0 {
		t.Fatalf("injected client Timeout mutated to %v", client.Timeout)
	}
}
