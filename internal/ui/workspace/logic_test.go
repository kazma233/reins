package workspace

import (
	"encoding/json"
	"strings"
	"testing"

	domain "reins/internal/workspace"
)

//go:fix inline
func int64Ptr(v int64) *int64 { return new(v) }

//go:fix inline
func uint64Ptr(v uint64) *uint64 { return new(v) }

func TestConfigProblemsRules(t *testing.T) {
	if canDeleteConfigProblem(domain.ConfigProblem{Kind: domain.ConfigEntrySkillPath, ID: "x"}) != true {
		t.Fatal("named problem should be deletable")
	}
	if canDeleteConfigProblem(domain.ConfigProblem{Kind: domain.ConfigEntrySkillPath, ID: "  "}) {
		t.Fatal("blank id must not be deletable")
	}
	if canDeleteConfigProblem(domain.ConfigProblem{Kind: "", ID: "x"}) {
		t.Fatal("zero kind problem must not be deletable")
	}
	doc := &domain.WorkspaceConfigDocument{Validation: domain.ValidationReport{Problems: []domain.ConfigProblem{
		{Kind: domain.ConfigEntrySkillPath, ID: "broken"},
		{Kind: domain.ConfigEntrySkillSource, ID: "weird"},
		{Kind: domain.ConfigEntryMcpPath, ID: "bad"},
		{Kind: domain.ConfigEntryMcp, ID: "srv"},
		{Kind: "", ID: "", Message: "YAML 解析失败"},
		{Kind: domain.ConfigEntrySkillSource, ID: "", Message: "空"},
	}}}
	problems := configProblemsOf(doc)
	if got := len(problemsInKind(problems, domain.ConfigEntrySkillSource)); got != 2 {
		t.Fatalf("skill source problems = %d", got)
	}
	if got := len(problemsInKind(problems, "")); got != 1 {
		t.Fatalf("zero problems = %d", got)
	}
	if configProblemsOf(nil) != nil {
		t.Fatal("nil document should expose no problems")
	}
}

func TestSkillPathModelHelpers(t *testing.T) {
	errors := buildSkillPathErrors(" ", " ", "")
	if errors["name"] != "请填写条目名。" || errors["dir"] != "请填写技能目录，或先选一个预设。" {
		t.Fatalf("errors = %+v", errors)
	}
	if len(buildSkillPathErrors("x", "/y", "")) != 0 {
		t.Fatal("filled form should pass validation")
	}
	if formatMcpTransport(domain.TransportStdio) != "本地命令（stdio）" || formatMcpTransport(domain.TransportHTTP) != "HTTP" || formatMcpTransport(domain.TransportSSE) != "SSE" {
		t.Fatal("transport labels mismatch")
	}
	if !isValidProjectRoot("/code/app") || !isValidProjectRoot("~/code") || !isValidProjectRoot(`C:\code`) || !isValidProjectRoot(`C:/code`) || !isValidProjectRoot(`\\server\share`) {
		t.Fatal("valid roots rejected")
	}
	for _, bad := range []string{"relative/path", "~", "C:code", "SCSS"} {
		if isValidProjectRoot(bad) {
			t.Fatalf("invalid root accepted: %s", bad)
		}
	}
	if !isValidProjectRoot("") || !isValidProjectRoot("   ") {
		t.Fatal("empty project root is optional and valid")
	}
	if parseCommaSeparatedList(" a, ,b ,") == nil || strings.Join(parseCommaSeparatedList(" a, ,b ,"), "|") != "a|b" {
		t.Fatal("comma list parsing mismatch")
	}
}

func TestBuildSkillSourcesBatchJSON(t *testing.T) {
	sources := []domain.SkillSourceConfigView{
		{
			Type: "git", ID: "s1", Repo: "https://github.com/acme/skills.git", Ref: new(" dev "),
			Description: new(" 官方技能库 "), IncludeNamePatterns: []string{"archive/*"}, IncludePathPatterns: []string{"docs/**"},
		},
		{
			Type: "git", ID: "s2", Repo: "https://github.com/acme/other.git", Ref: nil,
			Description: new("  "),
		},
		{Type: "local", ID: "s3", RootPath: "/tmp/notes"},
	}
	text, ok := buildSkillSourcesBatchJSON(sources)
	if !ok {
		t.Fatal("expected json")
	}
	var decoded []map[string]any
	if err := json.Unmarshal([]byte(text), &decoded); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(decoded) != 2 {
		t.Fatalf("entries = %d", len(decoded))
	}
	if decoded[0]["ref"] != "dev" || decoded[0]["description"] != "官方技能库" {
		t.Fatalf("entry 0 = %+v", decoded[0])
	}
	if _, exists := decoded[0]["include_path_patterns"]; !exists {
		t.Fatal("expected include_path_patterns")
	}
	if decoded[1]["ref"] != "main" {
		t.Fatalf("ref default = %v", decoded[1]["ref"])
	}
	if _, exists := decoded[1]["description"]; exists {
		t.Fatal("blank description should be omitted")
	}
	if !strings.Contains(text, "\n    \"repo\"") {
		t.Fatalf("expected pretty two-space indent:\n%s", text)
	}
	if _, ok := buildSkillSourcesBatchJSON([]domain.SkillSourceConfigView{{Type: "local"}}); ok {
		t.Fatal("no git sources should return false")
	}
}

func TestSkillDirLinkMapAndTone(t *testing.T) {
	linked := "codex"
	inspection := &domain.WorkspaceInspection{SkillPaths: []domain.SkillPathInspection{
		{ID: "codex", Name: "codex", DirExists: true, DirState: domain.SkillPathDirReady, DirStateDetail: "目录存在，可正常访问。", DirLink: nil},
		{ID: "alias", Name: "alias", DirExists: true, DirState: domain.SkillPathDirAlias, DirStateDetail: "目录是软链接。", DirLink: &domain.SkillDirLinkView{LinkedPathID: &linked, LinkTarget: "/home/.codex/skills"}},
	}}
	m := buildSkillDirLinkMap(inspection)
	if m["codex"].Place != "" || m["codex"].State != domain.SkillPathDirReady || m["codex"].Exists != true {
		t.Fatalf("codex lookup = %+v", m["codex"])
	}
	if m["alias"].Place != "/home/.codex/skills" || m["alias"].LinkedPathID != "codex" {
		t.Fatalf("alias lookup = %+v", m["alias"])
	}
	if len(buildSkillDirLinkMap(nil)) != 0 {
		t.Fatal("nil inspection should be empty")
	}
	if skillPathDirStateTone(domain.SkillPathDirMissing) != dirToneWarning || skillPathDirStateTone(domain.SkillPathDirAlias) != dirToneInfo {
		t.Fatal("tone mismatch")
	}
	for _, state := range []domain.SkillPathDirState{domain.SkillPathDirBrokenLink, domain.SkillPathDirNotDirectory, domain.SkillPathDirInaccessible, domain.SkillPathDirUnreadable} {
		if skillPathDirStateTone(state) != dirToneDanger {
			t.Fatalf("expected danger tone for %s", state)
		}
	}
	if skillPathDirStateTone("") != dirToneNeutral {
		t.Fatal("zero state should be neutral")
	}
}

func TestMcpFormValidationParsingAndPayload(t *testing.T) {
	values, err := parseKeyValueText(" A = 1 \n\nURL=https://x.test/a?b=1&c=2\n")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if values["A"] != "1" || values["URL"] != "https://x.test/a?b=1&c=2" {
		t.Fatalf("values = %v", values)
	}
	for _, bad := range []string{"novalue", "=value"} {
		if _, err := parseKeyValueText(bad); err == nil {
			t.Fatalf("should reject %q", bad)
		}
	}
	if got := keyValueError("A=1\nBAD\nB=2", "Env"); got != "Env 第「BAD」行缺少 “=”，每行需要写成 KEY=VALUE。" {
		t.Fatalf("keyValueError = %q", got)
	}
	if keyValueError("", "Env") != "" || keyValueError("A=1", "Env") != "" {
		t.Fatal("valid env should not error")
	}
	if lines := parseLineList("-y\n\n server \n"); len(lines) != 2 || lines[0] != "-y" || lines[1] != "server" {
		t.Fatalf("lines = %v", lines)
	}

	base := emptyMcpForm()
	base.Name = "fs-server"
	base.Command = "npx"
	errors := buildMcpErrors(base)
	if len(errors) != 0 {
		t.Fatalf("unexpected errors: %+v", errors)
	}
	badName := base
	badName.Name = "my server"
	if buildMcpErrors(badName)["name"] != "MCP 名称只能包含字母、数字、- 和 _。" {
		t.Fatal("bad name must error")
	}
	legacy := base
	legacy.OriginalName = new("my server")
	legacy.Name = "my server"
	if len(buildMcpErrors(legacy)) != 0 {
		t.Fatal("unchanged legacy name should be exempt")
	}
	remote := base
	remote.Transport = domain.TransportHTTP
	remote.URL = " "
	if buildMcpErrors(remote)["url"] != "远程模式需要填写 MCP 链接。" {
		t.Fatal("remote url required")
	}
	for _, badTimeout := range []string{"abc", "-1", "1.5", "1e3"} {
		form := base
		form.Timeout = badTimeout
		got := buildMcpErrors(form)["timeout"]
		if got != "timeout 需要是大于等于 0 的数字。" {
			t.Fatalf("timeout %q should error, got %q", badTimeout, got)
		}
	}
	for _, okTimeout := range []string{"", "0", "2500"} {
		form := base
		form.Timeout = okTimeout
		if _, ok := parseTimeoutText(okTimeout); !ok {
			t.Fatalf("timeout %q should parse", okTimeout)
		}
	}
	stdioBadEnv := base
	stdioBadEnv.Env = "BAD"
	if buildMcpErrors(stdioBadEnv)["env"] == "" {
		t.Fatal("stdio env should be validated")
	}
	if buildMcpErrors(stdioBadEnv)["headers"] != "" {
		t.Fatal("stdio should not validate headers")
	}
	all := base
	all.Name = ""
	all.Command = ""
	all.Timeout = "x"
	all.Env = "BAD"
	allErrors := buildMcpErrors(all)
	for _, field := range []string{"name", "command", "timeout", "env"} {
		if allErrors[field] == "" {
			t.Fatalf("expected all errors at once, missing %s: %+v", field, allErrors)
		}
	}

	payloadForm := base
	payloadForm.Args = "-y\nserver-filesystem"
	payloadForm.Env = "KEY=value"
	payloadForm.URL = "https://ignored"
	payloadForm.Headers = "X=1"
	payloadForm.Homepage = " https://x.test "
	payloadForm.Timeout = " 12 "
	payload, errs := buildMcpPayload(payloadForm)
	if len(errs) != 0 {
		t.Fatalf("payload errors: %+v", errs)
	}
	if payload.Name != "fs-server" || payload.Transport != domain.TransportStdio || payload.Command == nil || *payload.Command != "npx" {
		t.Fatalf("payload = %+v", payload)
	}
	if payload.URL != nil || len(payload.Args) != 2 || payload.Env["KEY"] != "value" || len(payload.Headers) != 0 {
		t.Fatalf("stdio payload trimmed fields wrong: %+v", payload)
	}
	if payload.Homepage == nil || *payload.Homepage != "https://x.test" || payload.Timeout == nil || *payload.Timeout != 12 {
		t.Fatalf("homepage/timeout = %+v", payload)
	}
	remoteForm := base
	remoteForm.Transport = domain.TransportHTTP
	remoteForm.URL = " https://example.com/mcp "
	remoteForm.Command = "ignored"
	remoteForm.Args = "-y"
	remoteForm.Env = "KEY=value"
	remoteForm.Headers = "X-Key=value"
	remoteForm.Timeout = "5"
	remotePayload, _ := buildMcpPayload(remoteForm)
	if remotePayload.Command != nil || len(remotePayload.Args) != 0 || len(remotePayload.Env) != 0 {
		t.Fatalf("remote should omit stdio fields: %+v", remotePayload)
	}
	if remotePayload.URL == nil || *remotePayload.URL != "https://example.com/mcp" || remotePayload.Headers["X-Key"] != "value" {
		t.Fatalf("remote payload = %+v", remotePayload)
	}

	mcp := domain.McpConfigView{
		Name: "fs-server", Transport: domain.TransportStdio, CreatedAt: int64Ptr(1),
		Command: new("npx"), Args: []string{"-y", "server-filesystem"},
		Env: map[string]string{"A": "1"}, Headers: map[string]string{"X": "1"},
		Timeout: func() *uint64 { v := uint64(3); return &v }(), Homepage: new("https://x.test"),
	}
	back := formFromMcp(mcp)
	if back.OriginalName == nil || *back.OriginalName != "fs-server" || back.Args != "-y\nserver-filesystem" || back.Env != "A=1" || back.Timeout != "3" {
		t.Fatalf("formFromMcp = %+v", back)
	}
	round, _ := buildMcpPayload(back)
	if round.Name != mcp.Name || round.Transport != mcp.Transport || round.URL != nil || round.Headers == nil || len(round.Headers) != 0 {
		t.Fatalf("round payload = %+v", round)
	}
	noTimeout := formFromMcp(domain.McpConfigView{Name: "x", Transport: domain.TransportStdio, Command: new("c"), Timeout: nil})
	if noTimeout.Timeout != "" {
		t.Fatalf("nil timeout should map to empty: %q", noTimeout.Timeout)
	}
}

func TestMcpUnmanagedCandidateRules(t *testing.T) {
	if got := unmanagedMcpCandidates(nil); len(got) != 0 {
		t.Fatalf("nil inspection candidates = %+v", got)
	}
	first := &domain.McpEntryPrefill{Transport: domain.TransportHTTP, Args: []string{}, Env: map[string]string{}, URL: new("https://first.example/mcp"), Headers: map[string]string{}, Timeout: uint64Ptr(1500)}
	second := &domain.McpEntryPrefill{Transport: domain.TransportHTTP, Args: []string{}, Env: map[string]string{}, URL: new("https://second.example/mcp"), Headers: map[string]string{}}
	zetaPrefill := &domain.McpEntryPrefill{Transport: domain.TransportStdio, Command: new("node"), Args: []string{"server.js"}, Env: map[string]string{"B": "2", "A": "1"}, Headers: map[string]string{}, Timeout: uint64Ptr(2500)}
	inspection := &domain.WorkspaceInspection{McpPaths: []domain.McpPathInspection{
		{PathID: "p1", Entries: []domain.McpPathEntryInspection{
			{Name: "zeta", Managed: false, Detail: "非受管"},
			{Name: "alpha", Managed: true, Detail: "已存在", Prefill: zetaPrefill},
			{Name: "dup", Managed: false, Detail: "非受管"},
		}},
		{PathID: "p2", Entries: []domain.McpPathEntryInspection{
			{Name: "dup", Managed: false, Detail: "非受管", Prefill: first},
			{Name: "dup", Managed: false, Detail: "非受管", Prefill: second},
			{Name: "zeta", Managed: false, Detail: "非受管", Prefill: zetaPrefill},
		}},
	}}
	candidates := unmanagedMcpCandidates(inspection)
	names := make([]string, 0, len(candidates))
	byName := map[string]unmanagedMcpCandidate{}
	for _, candidate := range candidates {
		names = append(names, candidate.Name)
		byName[candidate.Name] = candidate
	}
	if strings.Join(names, ",") != "dup,zeta" {
		t.Fatalf("candidates should be deduped and sorted: %v", names)
	}
	if byName["dup"].Prefill == nil || byName["dup"].Prefill.URL == nil || *byName["dup"].Prefill.URL != "https://first.example/mcp" {
		t.Fatalf("first decodable duplicate should win: %+v", byName["dup"])
	}
	if byName["zeta"].Prefill == nil || byName["zeta"].Prefill.Command == nil || *byName["zeta"].Prefill.Command != "node" {
		t.Fatalf("nil prefill duplicate should upgrade to decodable one: %+v", byName["zeta"])
	}

	stdioForm := formFromUnmanagedMcp("zeta", zetaPrefill)
	if stdioForm.OriginalName != nil || stdioForm.Name != "zeta" || stdioForm.Transport != domain.TransportStdio {
		t.Fatalf("stdio form basics = %+v", stdioForm)
	}
	if stdioForm.Command != "node" || stdioForm.Args != "server.js" || stdioForm.Env != "A=1\nB=2" || stdioForm.Timeout != "2500" {
		t.Fatalf("stdio form fields = %+v", stdioForm)
	}
	if stdioForm.URL != "" || stdioForm.Headers != "" || len(stdioForm.Errors) != 0 {
		t.Fatalf("stdio form should clear unrelated fields/errors: %+v", stdioForm)
	}
	remoteForm := formFromUnmanagedMcp("remote", first)
	if remoteForm.Transport != domain.TransportHTTP || remoteForm.URL != "https://first.example/mcp" || remoteForm.Timeout != "1500" {
		t.Fatalf("remote form = %+v", remoteForm)
	}
	if remoteForm.Command != "" || remoteForm.Args != "" || remoteForm.Env != "" || remoteForm.Headers != "" {
		t.Fatalf("remote form should clear unrelated fields: %+v", remoteForm)
	}
	nameOnly := formFromUnmanagedMcp("plain", nil)
	if nameOnly.Name != "plain" || nameOnly.Transport != domain.TransportStdio || nameOnly.Command != "" || nameOnly.URL != "" || nameOnly.Timeout != "" {
		t.Fatalf("name-only form = %+v", nameOnly)
	}
}

func TestMcpMatrixRules(t *testing.T) {
	servers := []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio},
		{Name: "pi-remote", Transport: domain.TransportSSE},
		{Name: "beta", Transport: domain.TransportHTTP},
	}
	paths := []domain.McpPathView{
		{ID: "claude", Name: "claude", ConfigPath: "/tmp/claude.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
		{ID: "pi", Name: "pi", ConfigPath: "/tmp/pi/mcp.json", ConfigPrefix: "mcpServers", PrefixRequired: true, SSEUnsupported: true},
		{ID: "zcode", Name: "zcode", ConfigPath: "/tmp/zcode.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
	}
	inspection := &domain.WorkspaceInspection{Mcps: []domain.McpInspection{
		{Name: "alpha", Paths: []domain.McpPathStateInspection{
			{PathID: "claude", State: domain.PathStatePresent, Detail: "detail-alpha-claude"},
			{PathID: "pi", State: domain.PathStatePresent, Detail: "detail-alpha-pi"},
			{PathID: "zcode", State: domain.PathStateMissing, Detail: "detail-alpha-zcode"},
		}},
		{Name: "pi-remote", Paths: []domain.McpPathStateInspection{
			{PathID: "claude", State: domain.PathStateError, Detail: "detail-pi-remote-claude"},
			{PathID: "pi", State: domain.PathStatePresent, Detail: "detail-pi-remote-pi"},
		}},
	}}
	states := buildMcpCellStates(inspection)
	m := newMcpMatrix(&domain.WorkspaceConfigDocument{Config: &domain.WorkspaceConfigView{Mcps: servers, McpPaths: paths}}, inspection)
	if states["alpha"]["claude"].State != domain.PathStatePresent {
		t.Fatal("state index mismatch")
	}
	alphaClaude := states["alpha"]["claude"]
	piRemoteClaude := states["pi-remote"]["claude"]
	if isCellSelectable(domain.TransportStdio, false, &piRemoteClaude) {
		t.Fatal("error cell must not be selectable")
	}
	if cellDisabledReason(domain.TransportStdio, false, &piRemoteClaude) != "detail-pi-remote-claude" {
		t.Fatal("disabled reason should use cell detail")
	}
	if isCellSelectable(domain.TransportSSE, true, &alphaClaude) {
		t.Fatal("SSE + unsupported must be disabled")
	}
	if cellDisabledReason(domain.TransportSSE, true, &alphaClaude) != "该工具不接受 SSE transport 的 MCP。" {
		t.Fatal("SSE disabled reason mismatch")
	}
	if _, _, has := m.groupSelection(nil, nil); has {
		t.Fatal("empty group should have no selection state")
	}
	if m.selectable("pi-remote", "claude") {
		t.Fatal("error path cell not selectable")
	}
	if m.selectable("pi-remote", "pi") {
		t.Fatal("pi remote on SSE-unsupported path not selectable")
	}
	checked := defaultCheckedCells(servers, paths, states)
	if !isCellChecked(checked, "alpha", "claude") || isCellChecked(checked, "alpha", "zcode") || isCellChecked(checked, "pi-remote", "pi") {
		t.Fatalf("default checked wrong: %+v", checked)
	}
	if countCheckedCells(checked) != 2 {
		t.Fatalf("count = %d", countCheckedCells(checked))
	}
	next := toggleCell(checked, "alpha", "zcode")
	if !isCellChecked(next, "alpha", "zcode") || isCellChecked(checked, "alpha", "zcode") {
		t.Fatal("toggleCell must be immutable")
	}
	undone := toggleCell(next, "alpha", "zcode")
	if isCellChecked(undone, "alpha", "zcode") {
		t.Fatal("toggle off failed")
	}
	batch := setCellsChecked(checked, []string{"alpha"}, []string{"claude", "zcode", "pi"}, true)
	if countCheckedCells(batch) != 3 {
		t.Fatalf("batch count = %d", countCheckedCells(batch))
	}
	cleared := setCellsChecked(batch, []string{"alpha"}, []string{"claude", "zcode", "pi"}, false)
	if countCheckedCells(cleared) != 0 {
		t.Fatalf("clear count = %d", countCheckedCells(cleared))
	}
	collect := collectCheckedCells(mcpCheckedCells{"zeta": {"b": true, "a": true}, "alpha": {"c": true}})
	if len(collect) != 3 || collect[0].ServerName != "alpha" || collect[1].PathID != "a" || collect[2].PathID != "b" {
		t.Fatalf("collect order = %+v", collect)
	}
	cells := []domain.McpSyncCell{{ServerName: "alpha", PathID: "a"}, {ServerName: "alpha", PathID: "b"}, {ServerName: "zeta", PathID: "a"}}
	excluded := excludeCells(cells, []domain.McpSyncCell{{ServerName: "alpha", PathID: "b"}})
	if len(excluded) != 2 || excluded[0].PathID != "a" || excluded[1].ServerName != "zeta" {
		t.Fatalf("excluded = %+v", excluded)
	}
	failed := []domain.McpSyncItem{{ServerName: "alpha", PathID: "claude", Detail: "磁盘已满"}, {ServerName: "alpha", PathID: "zcode"}}
	failedCreates := []domain.McpSyncPreviewItem{
		{ServerName: "pi-remote", PathID: "claude", Action: domain.McpSyncActionCreate, Detail: "无法序列化 HTTP 头"},
		{ServerName: "alpha", PathID: "claude", Action: domain.McpSyncActionCreate},
	}
	failureText := mcpSyncFailureText(failed, failedCreates)
	if !containsAll(failureText, "pi-remote → claude：无法序列化 HTTP 头", "alpha → claude：磁盘已满", "alpha → zcode：同步失败。") {
		t.Fatalf("failure text = %q", failureText)
	}
	if mcpSyncFailureText(nil, nil) != "" {
		t.Fatal("empty failure report should be empty")
	}
	// Row/column toggles only cover selectable cells.
	rowCells := []domain.McpSyncCell{{ServerName: "alpha", PathID: "claude"}, {ServerName: "alpha", PathID: "pi"}}
	baseChecked := toggleCell(checked, "alpha", "zcode")
	toggled := setCellsToggle(baseChecked, rowCells)
	if !isCellChecked(toggled, "alpha", "zcode") {
		t.Fatal("toggle row should not touch cells outside the row")
	}
	if isCellChecked(toggled, "alpha", "claude") || isCellChecked(toggled, "alpha", "pi") {
		t.Fatal("toggle row should clear checked cells in row")
	}
	pruned := m.pruneChecked(mcpCheckedCells{"alpha": {"claude": true, "nonexistent": true}, "pi-remote": {"claude": true, "pi": true}})
	if !isCellChecked(pruned, "alpha", "claude") || isCellChecked(pruned, "alpha", "nonexistent") || isCellChecked(pruned, "pi-remote", "pi") || isCellChecked(pruned, "pi-remote", "claude") {
		t.Fatalf("prune wrong: %+v", pruned)
	}
}

// 同名不同工具的路径按存储键区分矩阵列、可选集合与默认勾选。
func TestMcpMatrixKeysPathsByStorageID(t *testing.T) {
	servers := []domain.McpConfigView{{Name: "alpha", Transport: domain.TransportStdio}}
	paths := []domain.McpPathView{
		{ID: "my-app", Name: "my-app", ConfigPath: "/a/.mcp.json", ConfigPrefix: "mcpServers", PrefixRequired: true, Agent: "claude"},
		{ID: "my-app · codex", Name: "my-app", ConfigPath: "/b/.codex/config.toml", ConfigPrefix: "mcp_servers", PrefixRequired: true, Agent: "codex"},
	}
	inspection := &domain.WorkspaceInspection{Mcps: []domain.McpInspection{{Name: "alpha", Paths: []domain.McpPathStateInspection{
		{PathID: "my-app", State: domain.PathStatePresent},
		{PathID: "my-app · codex", State: domain.PathStatePresent},
	}}}}
	doc := &domain.WorkspaceConfigDocument{Config: &domain.WorkspaceConfigView{Mcps: servers, McpPaths: paths}}
	m := newMcpMatrix(doc, inspection)
	if got := m.path("my-app · codex"); got == nil || got.ID != "my-app · codex" || got.Name != "my-app" {
		t.Fatalf("path lookup by storage key failed: %+v", got)
	}
	if got := m.selectablePathIDs("alpha"); len(got) != 2 || got[0] != "my-app" || got[1] != "my-app · codex" {
		t.Fatalf("selectable path IDs = %v", got)
	}
	cells := m.allSelectableCells()
	if len(cells) != 2 || cells[0].PathID != "my-app" || cells[1].PathID != "my-app · codex" {
		t.Fatalf("all selectable cells = %+v", cells)
	}
	checked := defaultCheckedCells(servers, paths, buildMcpCellStates(inspection))
	if !isCellChecked(checked, "alpha", "my-app") || !isCellChecked(checked, "alpha", "my-app · codex") {
		t.Fatalf("default checked must key by storage ID: %+v", checked)
	}
}

func TestAssociationHelpers(t *testing.T) {
	unit := func(status domain.SkillDistributionStatus, removed, applied []domain.SkillSyncItem) domain.SkillDistributionReceipt {
		return domain.SkillDistributionReceipt{PathID: "codex", SourceID: "src", Status: status, Removed: removed, Applied: applied}
	}
	receipt := distributionReceipt(unit(domain.SkillDistributionApplied, nil, nil))
	if receipt.Text != "移除 0 个旧链接，写入/刷新 0 个链接。" || receipt.Failed {
		t.Fatalf("receipt = %+v", receipt)
	}
	conflict := domain.SourceSyncConflict{SkillName: "gamma", Detail: "当前是同名目录"}
	failure := distributionFailureOf(domain.SkillDistributionReceipt{
		PathID: "codex", SourceID: "src", Status: domain.SkillDistributionSkipped,
		SkipReason: domain.SourceAssociatedSkipConflict, Reason: "落点已有其它内容，未更新。",
		Conflicts: []domain.SourceSyncConflict{conflict},
	}, "已跳过", "应用失败")
	if failure == nil || failure.Label != "已跳过" || failure.Text != "落点已有其它内容，未更新。冲突：gamma（当前是同名目录）。" {
		t.Fatalf("failure = %+v", failure)
	}
	failure = distributionFailureOf(domain.SkillDistributionReceipt{Status: domain.SkillDistributionFailed, Reason: "磁盘已满"}, "已跳过", "应用失败")
	if failure == nil || failure.Label != "应用失败" || failure.Text != "磁盘已满" {
		t.Fatalf("failed = %+v", failure)
	}
	if distributionFailureOf(unit(domain.SkillDistributionApplied, nil, nil), "已跳过", "应用失败") != nil {
		t.Fatal("applied must return nil failure")
	}
	if skillLinkStateLabel(domain.LinkStateLinked).Label != "已装" || skillLinkStateLabel(domain.LinkStateExcluded).Label != "已排除" || !skillLinkStateLabel(domain.LinkStateSourceMissed).PendingCleanup || skillLinkStateLabel(domain.LinkStateUnmanaged).Label != "非受管链接" {
		t.Fatal("link state labels mismatch")
	}
	if skipReasonLabel(domain.SourceAssociatedSkipConflict) != "冲突跳过" || skipReasonLabel(domain.SourceAssociatedSkipAlias) != "别名跳过" || skipReasonLabel("") != "" {
		t.Fatal("skip labels mismatch")
	}
}

func makeSource(id string) domain.SkillSourceConfigView {
	return domain.SkillSourceConfigView{Type: "local", ID: id, RootPath: "/sources/" + id, IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, Label: id}
}
func makeSkill(name string, matched bool) domain.SyncSkillOption {
	return domain.SyncSkillOption{Name: name, RelativePath: name, Matched: matched}
}
func makeLink(name string, state domain.SkillLinkState, matched []string) domain.SkillLinkAssociation {
	return domain.SkillLinkAssociation{SkillName: name, DestinationPath: "/path/" + name, SourcePath: "/source/" + name, MatchedSourceIDs: matched, SourceRelatives: []domain.SkillSourceRelative{}, State: state}
}
func makeSection(id string, skills []domain.SyncSkillOption, checked, initial []string) managedSourceSection {
	toSet := func(values []string) map[string]bool {
		out := map[string]bool{}
		for _, v := range values {
			out[v] = true
		}
		return out
	}
	return managedSourceSection{SourceID: id, Source: makeSource(id), Loaded: true, Expanded: true, Skills: skills, InitialChecked: toSet(initial), Checked: toSet(checked)}
}

func TestSkillPathManageRules(t *testing.T) {
	link := makeLink("alpha", domain.LinkStateLinked, []string{"outer", "inner"})
	if primarySourceID(link, []string{"inner", "outer"}) != "inner" || primarySourceID(link, []string{"other"}) != "" {
		t.Fatal("primary source order mismatch")
	}
	if len(linksForSource([]domain.SkillLinkAssociation{link}, "outer", []string{"inner", "outer"})) != 0 {
		t.Fatal("non-primary source should not own link")
	}
	if len(unmanagedLinks([]domain.SkillLinkAssociation{makeLink("beta", domain.LinkStateUnmanaged, nil)}, nil)) != 1 {
		t.Fatal("unmanaged links mismatch")
	}
	skills := []domain.SyncSkillOption{makeSkill("linked", true), makeSkill("excluded", false), makeSkill("new", true)}
	links := []domain.SkillLinkAssociation{makeLink("linked", domain.LinkStateLinked, []string{"src"}), makeLink("excluded", domain.LinkStateExcluded, []string{"src"})}
	initial := initialCheckedForSource(skills, links, "src", []string{"src"})
	if len(initial) != 1 || !initial["linked"] {
		t.Fatalf("initial checked = %+v", initial)
	}
	sameSkills := []domain.SyncSkillOption{{Name: "same", RelativePath: "a/same", Matched: true}, {Name: "same", RelativePath: "b/same", Matched: true}}
	installed := makeLink("same", domain.LinkStateLinked, []string{"src"})
	installed.SourceRelatives = []domain.SkillSourceRelative{{SourceID: "src", RelativePath: "a/same"}}
	initRel := initialCheckedForSource(sameSkills, []domain.SkillLinkAssociation{installed}, "src", []string{"src"})
	if len(initRel) != 1 || !initRel["a/same"] {
		t.Fatalf("relative path matching wrong: %+v", initRel)
	}
	section := makeSection("src", []domain.SyncSkillOption{makeSkill("alpha", true), makeSkill("beta", true)}, []string{"alpha"}, []string{"alpha"})
	if isSectionDirty(section) {
		t.Fatal("unchanged section should not be dirty")
	}
	toggled := toggleChecked(section.Checked, "beta")
	if !toggled["beta"] || section.Checked["beta"] {
		t.Fatal("toggleChecked must not mutate input")
	}
	section.Checked = toggled
	if !isSectionDirty(section) {
		t.Fatal("toggled section should be dirty")
	}
	input := buildSkillPathChangeInput("codex", []managedSourceSection{
		makeSection("a", []domain.SyncSkillOption{makeSkill("alpha", true), makeSkill("beta", true)}, []string{"beta"}, []string{"beta"}),
		makeSection("b", []domain.SyncSkillOption{makeSkill("gamma", true)}, nil, nil),
	})
	if input.PathID != "codex" || len(input.Sources) != 2 || len(input.Sources[0].RelativePaths) != 1 || input.Sources[0].RelativePaths[0] != "beta" || input.Sources[1].RelativePaths == nil || len(input.Sources[1].RelativePaths) != 0 {
		t.Fatalf("input = %+v", input)
	}
	matched := []domain.SyncSkillOption{makeSkill("alpha", true), makeSkill("gamma", true)}
	unmatched := []domain.SyncSkillOption{makeSkill("beta", false)}
	if groupSelectionState(matched, map[string]bool{}) != (groupSelection{}) {
		t.Fatal("empty selection state mismatch")
	}
	if sel := groupSelectionState(matched, map[string]bool{"alpha": true}); sel.Checked || !sel.Indeterminate {
		t.Fatalf("partial selection = %+v", sel)
	}
	if sel := groupSelectionState(matched, map[string]bool{"alpha": true, "gamma": true}); !sel.Checked || sel.Indeterminate {
		t.Fatalf("full selection = %+v", sel)
	}
	if got := toggleGroupChecked(map[string]bool{"beta": true}, matched); len(got) != 3 || !got["alpha"] || !got["gamma"] || !got["beta"] {
		t.Fatalf("toggle group fill = %+v", got)
	}
	if got := toggleGroupChecked(map[string]bool{"alpha": true, "beta": true, "gamma": true}, matched); len(got) != 1 || !got["beta"] {
		t.Fatalf("toggle group clear = %+v", got)
	}
	if got := toggleGroupChecked(map[string]bool{"beta": true}, unmatched); len(got) != 0 {
		t.Fatalf("toggle unmatched = %+v", got)
	}
	skillWithDesc := domain.SyncSkillOption{Name: "Alpha", RelativePath: "nested/Alpha", Matched: true, Description: new("Handles Things")}
	if !matchesSkillQuery(skillWithDesc, "alp") || !matchesSkillQuery(skillWithDesc, "nested") || !matchesSkillQuery(skillWithDesc, "things") || matchesSkillQuery(skillWithDesc, "missing") {
		t.Fatal("matchesSkillQuery mismatch")
	}
	waiting := makeSection("waiting", nil, nil, nil)
	waiting.Loaded = false
	waiting.Expanded = true
	collapsed := makeSection("collapsed", nil, nil, nil)
	collapsed.Loaded = false
	collapsed.Expanded = false
	failed := makeSection("failed", nil, nil, nil)
	failed.Loaded = false
	failed.Expanded = true
	failed.Error = "boom"
	loaded := makeSection("loaded", []domain.SyncSkillOption{makeSkill("alpha", true)}, []string{"alpha"}, []string{"alpha"})
	if nextSectionToLoad([]managedSourceSection{collapsed, failed, waiting, loaded}) == nil || nextSectionToLoad([]managedSourceSection{collapsed, failed, waiting, loaded}).SourceID != "waiting" {
		t.Fatal("next section to load mismatch")
	}
	if nextSectionToLoad([]managedSourceSection{collapsed, failed, loaded}) != nil {
		t.Fatal("unexpected next section")
	}
	withRel := makeLink("same", domain.LinkStateLinked, []string{"src"})
	withRel.SourceRelatives = []domain.SkillSourceRelative{{SourceID: "src", RelativePath: "a/same"}}
	if got := linkRelativePathsForSource(withRel, "src"); len(got) != 1 || got[0] != "a/same" {
		t.Fatalf("relatives = %+v", got)
	}
	if linkRelativePathsForSource(withRel, "other") != nil {
		t.Fatal("relatives for other should be nil")
	}
	if !linkCorrespondsToSkill(withRel, "src", domain.SyncSkillOption{Name: "same", RelativePath: "a/same", Matched: true}) || linkCorrespondsToSkill(withRel, "src", domain.SyncSkillOption{Name: "same", RelativePath: "b/same", Matched: true}) {
		t.Fatal("correspond by relative path mismatch")
	}
	if !linkCorrespondsToSkill(withRel, "other", domain.SyncSkillOption{Name: "same", RelativePath: "x/same", Matched: true}) {
		t.Fatal("other source should fall back to name")
	}
	byName := makeLink("alpha", domain.LinkStateLinked, []string{"src"})
	if !linkCorrespondsToSkill(byName, "src", domain.SyncSkillOption{Name: "alpha", RelativePath: "any", Matched: true}) || linkCorrespondsToSkill(byName, "src", domain.SyncSkillOption{Name: "beta", RelativePath: "any", Matched: true}) {
		t.Fatal("name fallback mismatch")
	}
	installedA := withRel
	installedB := makeLink("same", domain.LinkStateLinked, []string{"src"})
	installedB.SourceRelatives = []domain.SkillSourceRelative{{SourceID: "src", RelativePath: "b/same"}}
	found := installedLinkForSkill([]domain.SkillLinkAssociation{installedA, installedB}, "src", []string{"src"}, domain.SyncSkillOption{Name: "same", RelativePath: "b/same", Matched: true})
	if found == nil || len(found.SourceRelatives) != 1 || found.SourceRelatives[0].RelativePath != "b/same" {
		t.Fatalf("installedLinkForSkill = %+v", found)
	}
	if installedLinkForSkill(nil, "src", []string{"src"}, domain.SyncSkillOption{Name: "x"}) != nil {
		t.Fatal("missing installed link should be nil")
	}
	// Kept excluded link does not count as needs apply; unkept excluded does.
	keptSection := makeSection("src", []domain.SyncSkillOption{{Name: "excluded", RelativePath: "excluded", Matched: false}}, []string{"excluded"}, []string{"excluded"})
	if sectionNeedsApply(keptSection, []domain.SkillLinkAssociation{makeLink("excluded", domain.LinkStateExcluded, []string{"src"})}, []string{"src"}) {
		t.Fatal("kept excluded link should not need apply")
	}
	keptSection.Checked = map[string]bool{}
	keptSection.InitialChecked = map[string]bool{}
	if !sectionNeedsApply(keptSection, []domain.SkillLinkAssociation{makeLink("excluded", domain.LinkStateExcluded, []string{"src"})}, []string{"src"}) {
		t.Fatal("unkept excluded link should need apply")
	}
	if !sectionNeedsApply(makeSection("src", nil, nil, nil), []domain.SkillLinkAssociation{makeLink("gone", domain.LinkStateSourceMissed, []string{"src"})}, []string{"src"}) {
		t.Fatal("pending sourceMissing link should need apply")
	}
}
