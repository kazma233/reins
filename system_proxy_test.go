package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/providers"
	"reins/internal/testsupport"
)

// DefaultDeps 注入的 providers HTTP client 必须跟随系统代理：非 loopback 目标经
// nsgotest.SystemProxy 给出的代理发出（systemproxy.ForRequest 不直连 loopback 目标）。
func TestDefaultDepsProviderHTTPClientFollowsSystemProxy(t *testing.T) {
	testsupport.SetHome(t, testsupport.TestDir(t, "app-system-proxy-home"))
	var proxyHits atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[{"id":"via-proxy"}]}`)
	}))
	defer proxy.Close()
	proxyURL, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	var deps *Deps
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		deps = DefaultDeps(cx)
		return core.Text{Content: "proxy"}
	}, nsgotest.Size(1200, 800), nsgotest.SystemProxy(func(target *url.URL) *url.URL {
		if target.Hostname() == "api.example.test" {
			return proxyURL
		}
		return nil
	}))
	result, err := deps.Providers.FetchProviderModelsDirect(string(providers.ProtocolOpenaiChatCompletions), "http://api.example.test/v1", "sk-probe")
	if err != nil {
		t.Fatalf("FetchProviderModelsDirect: %v", err)
	}
	if result.Error != nil || len(result.Models) != 1 || result.Models[0].ID != "via-proxy" {
		t.Fatalf("fetched via system proxy = %+v", result)
	}
	if proxyHits.Load() != 1 {
		t.Fatalf("system proxy hits = %d, want 1", proxyHits.Load())
	}
}
