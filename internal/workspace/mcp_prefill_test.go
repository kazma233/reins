package workspace

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"reins/internal/agents"
	"reins/internal/testsupport"
)

func TestMcpEntryPrefillDecodeCommonFormats(t *testing.T) {
	root := testsupport.TestDir(t, "mcp-prefill-common")
	jsonPath := filepath.Join(root, "mcp.json")
	tomlPath := filepath.Join(root, "config.toml")
	yamlPath := filepath.Join(root, "config.yaml")
	writer := mcpFormatWriterFor(agents.McpConfigCommon)

	t.Run("json stdio", func(t *testing.T) {
		raw := map[string]any{
			"type":    "stdio",
			"command": "npx",
			"args":    []any{"-y", "server-pkg"},
			"env":     map[string]any{"API_KEY": "secret"},
		}
		prefill := writer.prefillEntry(jsonPath, raw)
		if prefill == nil || prefill.Transport != TransportStdio {
			t.Fatalf("prefill = %+v", prefill)
		}
		if prefill.Command == nil || *prefill.Command != "npx" {
			t.Fatalf("command = %+v", prefill.Command)
		}
		if !reflect.DeepEqual(prefill.Args, []string{"-y", "server-pkg"}) {
			t.Fatalf("args = %+v", prefill.Args)
		}
		if !reflect.DeepEqual(prefill.Env, map[string]string{"API_KEY": "secret"}) {
			t.Fatalf("env = %+v", prefill.Env)
		}
		if prefill.URL != nil || prefill.Timeout != nil || len(prefill.Headers) != 0 {
			t.Fatalf("stdio should omit remote fields: %+v", prefill)
		}
	})

	t.Run("json remote transports and missing type inference", func(t *testing.T) {
		httpPrefill := writer.prefillEntry(jsonPath, map[string]any{
			"type":    "http",
			"url":     "https://example.com/mcp",
			"headers": map[string]any{"Authorization": "Bearer t"},
		})
		if httpPrefill == nil || httpPrefill.Transport != TransportHTTP || httpPrefill.URL == nil || *httpPrefill.URL != "https://example.com/mcp" {
			t.Fatalf("http prefill = %+v", httpPrefill)
		}
		if !reflect.DeepEqual(httpPrefill.Headers, map[string]string{"Authorization": "Bearer t"}) {
			t.Fatalf("headers = %+v", httpPrefill.Headers)
		}
		ssePrefill := writer.prefillEntry(jsonPath, map[string]any{
			"type": "sse",
			"url":  "https://example.com/sse",
		})
		if ssePrefill == nil || ssePrefill.Transport != TransportSSE || ssePrefill.URL == nil || *ssePrefill.URL != "https://example.com/sse" {
			t.Fatalf("sse prefill = %+v", ssePrefill)
		}
		inferredRemote := writer.prefillEntry(jsonPath, map[string]any{"url": "https://example.com/inferred"})
		if inferredRemote == nil || inferredRemote.Transport != TransportHTTP {
			t.Fatalf("inferred remote prefill = %+v", inferredRemote)
		}
		inferredStdio := writer.prefillEntry(jsonPath, map[string]any{"command": "node"})
		if inferredStdio == nil || inferredStdio.Transport != TransportStdio || inferredStdio.Command == nil || *inferredStdio.Command != "node" {
			t.Fatalf("inferred stdio prefill = %+v", inferredStdio)
		}
	})

	t.Run("toml headers key and float seconds", func(t *testing.T) {
		raw := map[string]any{
			"url":              "https://codex.example/mcp",
			"http_headers":     map[string]any{"X-Good": "ok"},
			"headers":          map[string]any{"X-ShouldBeIgnored": "no"},
			"tool_timeout_sec": 1.5,
		}
		prefill := writer.prefillEntry(tomlPath, raw)
		if prefill == nil || prefill.Transport != TransportHTTP || prefill.URL == nil || *prefill.URL != "https://codex.example/mcp" {
			t.Fatalf("toml remote prefill = %+v", prefill)
		}
		if !reflect.DeepEqual(prefill.Headers, map[string]string{"X-Good": "ok"}) {
			t.Fatalf("common TOML must only read http_headers: %+v", prefill.Headers)
		}
		if prefill.Timeout == nil || *prefill.Timeout != 1500 {
			t.Fatalf("timeout = %+v", prefill.Timeout)
		}
		stdio := writer.prefillEntry(tomlPath, map[string]any{
			"command":          "node",
			"args":             []any{"server.js"},
			"env":              map[string]any{"VALUE": "1"},
			"tool_timeout_sec": int64(2),
		})
		if stdio == nil || stdio.Transport != TransportStdio || stdio.Command == nil || *stdio.Command != "node" {
			t.Fatalf("toml stdio prefill = %+v", stdio)
		}
		if stdio.Timeout == nil || *stdio.Timeout != 2000 {
			t.Fatalf("integer seconds timeout = %+v", stdio.Timeout)
		}
	})

	t.Run("yaml shape", func(t *testing.T) {
		remote := writer.prefillEntry(yamlPath, map[string]any{
			"url":     "https://hermes.example/mcp",
			"headers": map[string]any{"X-Key": "value"},
		})
		if remote == nil || remote.Transport != TransportHTTP || remote.URL == nil || *remote.URL != "https://hermes.example/mcp" {
			t.Fatalf("yaml remote prefill = %+v", remote)
		}
		if !reflect.DeepEqual(remote.Headers, map[string]string{"X-Key": "value"}) {
			t.Fatalf("yaml headers = %+v", remote.Headers)
		}
		stdio := writer.prefillEntry(yamlPath, map[string]any{
			"command": "node",
			"args":    []any{"server.js"},
			"env":     map[string]any{"A": "1"},
		})
		if stdio == nil || stdio.Transport != TransportStdio || stdio.Command == nil || *stdio.Command != "node" {
			t.Fatalf("yaml stdio prefill = %+v", stdio)
		}
	})

	if got := writer.prefillEntry(jsonPath, []any{"not", "object"}); got != nil {
		t.Fatalf("non-object should omit prefill: %+v", got)
	}
}

func TestMcpEntryPrefillDecodeOpenCodeGrokDsh(t *testing.T) {
	root := testsupport.TestDir(t, "mcp-prefill-other")
	opencodePath := filepath.Join(root, "opencode.json")
	grokPath := filepath.Join(root, "config.toml")
	dshPath := filepath.Join(root, "cordis.patch.yml")

	opencode := mcpFormatWriterFor(agents.McpConfigOpenCode)
	local := opencode.prefillEntry(opencodePath, map[string]any{
		"type":        "local",
		"command":     []any{"npx", "-y", "server-pkg"},
		"environment": map[string]any{"KEY": "value"},
		"timeout":     json.Number("2500"),
	})
	if local == nil || local.Transport != TransportStdio {
		t.Fatalf("opencode local prefill = %+v", local)
	}
	if local.Command == nil || *local.Command != "npx" || !reflect.DeepEqual(local.Args, []string{"-y", "server-pkg"}) {
		t.Fatalf("opencode local command/args = %+v", local)
	}
	if !reflect.DeepEqual(local.Env, map[string]string{"KEY": "value"}) {
		t.Fatalf("opencode environment = %+v", local.Env)
	}
	if local.Timeout == nil || *local.Timeout != 2500 {
		t.Fatalf("opencode timeout = %+v", local.Timeout)
	}
	remote := opencode.prefillEntry(opencodePath, map[string]any{
		"type":    "remote",
		"url":     "https://opencode.example/mcp",
		"headers": map[string]any{"X-Key": "value"},
		"timeout": 4500,
	})
	if remote == nil || remote.Transport != TransportHTTP || remote.URL == nil || *remote.URL != "https://opencode.example/mcp" {
		t.Fatalf("opencode remote prefill = %+v", remote)
	}
	if !reflect.DeepEqual(remote.Headers, map[string]string{"X-Key": "value"}) || remote.Timeout == nil || *remote.Timeout != 4500 {
		t.Fatalf("opencode remote fields = %+v", remote)
	}

	grok := mcpFormatWriterFor(agents.McpConfigGrokBuild)
	grokRemote := grok.prefillEntry(grokPath, map[string]any{
		"url":              "https://grok.example/mcp",
		"headers":          map[string]any{"Authorization": "Bearer t"},
		"http_headers":     map[string]any{"X-Ignored": "no"},
		"tool_timeout_sec": int64(3),
	})
	if grokRemote == nil || grokRemote.Transport != TransportHTTP || grokRemote.URL == nil || *grokRemote.URL != "https://grok.example/mcp" {
		t.Fatalf("grok remote prefill = %+v", grokRemote)
	}
	if !reflect.DeepEqual(grokRemote.Headers, map[string]string{"Authorization": "Bearer t"}) {
		t.Fatalf("grok must only read headers: %+v", grokRemote.Headers)
	}
	if grokRemote.Timeout == nil || *grokRemote.Timeout != 3000 {
		t.Fatalf("grok timeout = %+v", grokRemote.Timeout)
	}
	grokStdio := grok.prefillEntry(grokPath, map[string]any{
		"command":          "node",
		"args":             []any{"server.js"},
		"env":              map[string]any{"A": "1"},
		"tool_timeout_sec": int64(2),
	})
	if grokStdio == nil || grokStdio.Transport != TransportStdio || grokStdio.Command == nil || *grokStdio.Command != "node" {
		t.Fatalf("grok stdio prefill = %+v", grokStdio)
	}
	if grokStdio.Timeout == nil || *grokStdio.Timeout != 2000 {
		t.Fatalf("grok stdio timeout = %+v", grokStdio.Timeout)
	}

	dsh := mcpFormatWriterFor(agents.McpConfigDsh)
	dshStdio := dsh.prefillEntry(dshPath, map[string]any{
		"serverName":        "dsh-local",
		"transport":         "stdio",
		"command":           "node",
		"args":              []any{"server.js"},
		"env":               map[string]any{"A": "1"},
		"cwd":               "/home/user",
		"toolCallTimeoutMs": json.Number("45000"),
	})
	if dshStdio == nil || dshStdio.Transport != TransportStdio || dshStdio.Command == nil || *dshStdio.Command != "node" {
		t.Fatalf("dsh stdio prefill = %+v", dshStdio)
	}
	if !reflect.DeepEqual(dshStdio.Args, []string{"server.js"}) || !reflect.DeepEqual(dshStdio.Env, map[string]string{"A": "1"}) {
		t.Fatalf("dsh stdio fields = %+v", dshStdio)
	}
	if dshStdio.Timeout == nil || *dshStdio.Timeout != 45000 {
		t.Fatalf("dsh stdio timeout = %+v", dshStdio.Timeout)
	}
	dshRemote := dsh.prefillEntry(dshPath, map[string]any{
		"serverName": "dsh-remote",
		"transport":  "streamable-http",
		"url":        "https://dsh.example/mcp",
		"headers":    map[string]any{"X-Key": "value"},
	})
	if dshRemote == nil || dshRemote.Transport != TransportHTTP || dshRemote.URL == nil || *dshRemote.URL != "https://dsh.example/mcp" {
		t.Fatalf("dsh remote prefill = %+v", dshRemote)
	}
	if !reflect.DeepEqual(dshRemote.Headers, map[string]string{"X-Key": "value"}) {
		t.Fatalf("dsh remote headers = %+v", dshRemote.Headers)
	}
}

func TestMcpPathEntryInspectionPrefillWireShape(t *testing.T) {
	managed := McpPathEntryInspection{Name: "alpha", Managed: true, Detail: "目标配置里已经存在同名条目。"}
	encoded, err := json.Marshal(managed)
	if err != nil {
		t.Fatalf("marshal managed: %v", err)
	}
	wantManaged := `{"name":"alpha","managed":true,"detail":"目标配置里已经存在同名条目。"}`
	if string(encoded) != wantManaged {
		t.Fatalf("managed wire shape drift:\n got: %s\nwant: %s", encoded, wantManaged)
	}

	timeout := uint64(2500)
	unmanaged := McpPathEntryInspection{
		Name: "pending", Managed: false, Detail: "该条目不在 Reins 登记里，非受管。",
		Prefill: &McpEntryPrefill{
			Transport: TransportHTTP,
			Command:   nil,
			Args:      []string{},
			Env:       map[string]string{},
			URL:       strPtr("https://example.com/mcp"),
			Headers:   map[string]string{"X-Key": "value"},
			Timeout:   &timeout,
		},
	}
	encoded, err = json.Marshal(unmanaged)
	if err != nil {
		t.Fatalf("marshal unmanaged: %v", err)
	}
	wantUnmanaged := `{"name":"pending","managed":false,"detail":"该条目不在 Reins 登记里，非受管。","prefill":{"transport":"http","command":null,"args":[],"env":{},"url":"https://example.com/mcp","headers":{"X-Key":"value"},"timeout":2500}}`
	if string(encoded) != wantUnmanaged {
		t.Fatalf("unmanaged wire shape drift:\n got: %s\nwant: %s", encoded, wantUnmanaged)
	}
}
