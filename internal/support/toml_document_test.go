package support

import (
	"reflect"
	"strings"
	"testing"

	toml "github.com/pelletier/go-toml/v2"
)

func TestTOMLSetTablePreservesCommentsWhenUpdatingExistingKeys(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("# top\n" +
		"[model_providers.openai]\n" +
		"base_url = 'keep'\n\n" +
		"# provider comment\n" +
		"[model_providers.reins-p1]\n" +
		"# name comment\n" +
		"name = 'Old' # display\n" +
		"base_url = 'https://old.test/v1' # endpoint\n\n" +
		"# tools comment\n" +
		"[tools]\n" +
		"web = true\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetTable([]string{"model_providers", "reins-p1"}, map[string]any{
		"name":     "New",
		"base_url": "https://new.test/v1",
	}); err != nil {
		t.Fatalf("set table: %v", err)
	}
	got := doc.String()
	for _, kept := range []string{
		"# provider comment",
		"# name comment",
		"name = 'New' # display",
		"base_url = 'https://new.test/v1' # endpoint",
		"# tools comment",
		"[tools]\nweb = true\n",
	} {
		if !strings.Contains(got, kept) {
			t.Fatalf("应保留或原位更新 %q：\n%s", kept, got)
		}
	}
}

func TestTOMLSetTableRemovesStaleKeysOnly(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("probe = { command = 'old', stale = true } # inline\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetTable([]string{"probe"}, map[string]any{
		"command": "new",
	}); err != nil {
		t.Fatalf("set table: %v", err)
	}
	got := doc.String()
	if !strings.Contains(got, "command = 'new'") || !strings.Contains(got, "# inline") || strings.Contains(got, "stale") {
		t.Fatalf("内联表应原位更新并清旧键：%s", got)
	}
}

func TestTOMLSetTableIsIdempotent(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("[model_providers.reins-p1]\nname = 'Old' # display\nstale = true\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	desired := map[string]any{"name": "New"}
	if err := doc.SetTable([]string{"model_providers", "reins-p1"}, desired); err != nil {
		t.Fatalf("set table: %v", err)
	}
	first := doc.String()
	if err := doc.SetTable([]string{"model_providers", "reins-p1"}, desired); err != nil {
		t.Fatalf("repeat set: %v", err)
	}
	if doc.String() != first {
		t.Fatalf("同值同步应字节不变：\n--- first ---\n%s\n--- second ---\n%s", first, doc.String())
	}
}

func TestTOMLSetTableAppendsNewTableAfterParentSubtree(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("root = 1\n\n" +
		"[mcp_servers]\n\n" +
		"[mcp_servers.other]\n" +
		"command = 'keep'\n\n" +
		"# tail comment\n" +
		"[tools]\n" +
		"web = true\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetTable([]string{"mcp_servers", "fresh"}, map[string]any{
		"command": "node",
		"args":    []string{"a.js"},
		"env":     map[string]string{"K": "V"},
	}); err != nil {
		t.Fatalf("create table: %v", err)
	}
	got := doc.String()
	other := strings.Index(got, "[mcp_servers.other]")
	fresh := strings.Index(got, "[mcp_servers.fresh]")
	tail := strings.Index(got, "# tail comment")
	if other < 0 || fresh < 0 || tail < 0 || !(other < fresh && fresh < tail) {
		t.Fatalf("新表应追加在最近父表子树之后：\n%s", got)
	}
	if !strings.Contains(got, "[mcp_servers.fresh.env]") {
		t.Fatalf("嵌套表应创建：\n%s", got)
	}
	root, err := doc.DecodeMap()
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	freshTable := root["mcp_servers"].(map[string]any)["fresh"].(map[string]any)
	if freshTable["command"] != "node" || freshTable["env"].(map[string]any)["K"] != "V" {
		t.Fatalf("新表语义不对：%#v", freshTable)
	}
}

func TestTOMLSetTableRemovesStaleNestedTable(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("# probe header\n" +
		"[mcp_servers.probe]\n" +
		"command = 'old'\n\n" +
		"[mcp_servers.probe.env]\n" +
		"K = 'V'\n\n" +
		"# tail\n" +
		"[tools]\n" +
		"web = true\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetTable([]string{"mcp_servers", "probe"}, map[string]any{
		"url": "https://example.com/mcp",
	}); err != nil {
		t.Fatalf("set table: %v", err)
	}
	got := doc.String()
	if !strings.Contains(got, "# probe header") || !strings.Contains(got, "# tail") {
		t.Fatalf("注释应保留：\n%s", got)
	}
	if strings.Contains(got, "command") || strings.Contains(got, "mcp_servers.probe.env") {
		t.Fatalf("旧键与旧子表应移除：\n%s", got)
	}
	root, err := doc.DecodeMap()
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	probe := root["mcp_servers"].(map[string]any)["probe"].(map[string]any)
	if probe["url"] != "https://example.com/mcp" || len(probe) != 1 {
		t.Fatalf("probe 应只剩 url：%#v", probe)
	}
}

func TestTOMLSetTableReplacesNonTableValue(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("probe = 'old'\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetTable([]string{"probe"}, map[string]any{"command": "node"}); err != nil {
		t.Fatalf("set table: %v", err)
	}
	root, err := doc.DecodeMap()
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	probe, ok := root["probe"].(map[string]any)
	if !ok || probe["command"] != "node" {
		t.Fatalf("probe 应替换为表：%#v", root["probe"])
	}
}

func TestTOMLSetTableCreatesEmptyTableHeader(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("root = 1\n\n[parent.other]\nkeep = true\n\n[tail]\nweb = true\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetTable([]string{"parent", "empty"}, map[string]any{}); err != nil {
		t.Fatalf("set empty table: %v", err)
	}
	got := doc.String()
	if strings.Contains(got, "empty = {}") || !strings.Contains(got, "[parent.empty]") {
		t.Fatalf("空表应写独立表头而非内联表：\n%s", got)
	}
	other := strings.Index(got, "[parent.other]")
	empty := strings.Index(got, "[parent.empty]")
	tail := strings.Index(got, "[tail]")
	if other < 0 || empty < 0 || tail < 0 || !(other < empty && empty < tail) {
		t.Fatalf("空表应追加在最近父表子树之后：\n%s", got)
	}
	root, err := doc.DecodeMap()
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	emptyTable, ok := root["parent"].(map[string]any)["empty"].(map[string]any)
	if !ok || len(emptyTable) != 0 {
		t.Fatalf("empty 应保留为空表：%#v", root["parent"])
	}
}

func TestTOMLSetTablePreservesArrayTableCommentsWhenUpdatingElements(t *testing.T) {
	src := "[[model.\"reins-p1--model-a\".reasoning_efforts]]\n" +
		"# low comment\n" +
		"value = 'low' # low trailing\n\n" +
		"# high comment\n" +
		"[[model.\"reins-p1--model-a\".reasoning_efforts]]\n" +
		"value = 'high' # high trailing\n" +
		"default = true\n"
	doc, err := ParseTOMLDocument([]byte(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetTable([]string{"model", "reins-p1--model-a"}, map[string]any{
		"reasoning_efforts": []map[string]any{
			{"value": "low"},
			{"value": "medium", "default": true},
		},
	}); err != nil {
		t.Fatalf("set table: %v", err)
	}
	got := doc.String()
	for _, kept := range []string{
		"# low comment",
		"value = 'low' # low trailing",
		"# high comment",
		"value = 'medium' # high trailing",
		"default = true",
	} {
		if !strings.Contains(got, kept) {
			t.Fatalf("数组表元素应保留或原位更新 %q：\n%s", kept, got)
		}
	}
	if strings.Contains(got, "[{") || strings.Count(got, "[[model.\"reins-p1--model-a\".reasoning_efforts]]") != 2 {
		t.Fatalf("应保留数组表形态：\n%s", got)
	}
}

func TestTOMLSetTableAppendsArrayTableElements(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("[model.x]\nname = 'keep'\n\n" +
		"[[model.x.levels]]\n# keep low\nvalue = 'low'\n\n" +
		"[[model.x.levels]]\nvalue = 'medium'\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetTable([]string{"model", "x"}, map[string]any{
		"name": "keep",
		"levels": []map[string]any{
			{"value": "low"},
			{"value": "medium"},
			{"value": "high"},
		},
	}); err != nil {
		t.Fatalf("set table: %v", err)
	}
	got := doc.String()
	if !strings.Contains(got, "# keep low") || strings.Count(got, "[[model.x.levels]]") != 3 {
		t.Fatalf("应保留旧元素并追加新数组表元素：\n%s", got)
	}
	if strings.Contains(got, "levels = [") {
		t.Fatalf("应保持数组表形态：\n%s", got)
	}
	root, err := doc.DecodeMap()
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	levels := root["model"].(map[string]any)["x"].(map[string]any)["levels"].([]any)
	if len(levels) != 3 || levels[2].(map[string]any)["value"] != "high" {
		t.Fatalf("应追加数组表元素：%#v", levels)
	}
}

func TestTOMLSetTableRemovesExtraArrayTableElements(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("[model.x]\nname = 'keep'\n\n" +
		"[[model.x.levels]]\n# keep low\nvalue = 'low'\n\n" +
		"[[model.x.levels]]\nvalue = 'medium'\n\n" +
		"[[model.x.levels]]\n# drop max\nvalue = 'max'\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetTable([]string{"model", "x"}, map[string]any{
		"name": "keep",
		"levels": []map[string]any{
			{"value": "low"},
			{"value": "high"},
		},
	}); err != nil {
		t.Fatalf("set table: %v", err)
	}
	got := doc.String()
	if strings.Contains(got, "max") || strings.Contains(got, "drop max") {
		t.Fatalf("多余数组表元素应删除：\n%s", got)
	}
	if !strings.Contains(got, "# keep low") || strings.Count(got, "[[model.x.levels]]") != 2 {
		t.Fatalf("保留元素及注释应保持：\n%s", got)
	}
	root, err := doc.DecodeMap()
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	levels := root["model"].(map[string]any)["x"].(map[string]any)["levels"].([]any)
	if len(levels) != 2 || levels[1].(map[string]any)["value"] != "high" {
		t.Fatalf("levels 应为 low/high：%#v", levels)
	}
}

func TestTOMLSetValuePreservesEqualBytes(t *testing.T) {
	src := "model = \"old\" # keep\n\n[x]\ny = 1\n"
	doc, err := ParseTOMLDocument([]byte(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetValue([]string{"model"}, "old"); err != nil {
		t.Fatalf("equal set: %v", err)
	}
	if doc.String() != src {
		t.Fatalf("同值不应改字节：\n%s", doc.String())
	}
}

func TestTOMLSetValueUpdatesScalarInPlacePreservingComment(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("model = \"old\" # keep\n\n[x]\ny = 1\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetValue([]string{"model"}, "new"); err != nil {
		t.Fatalf("set value: %v", err)
	}
	if got := doc.String(); !strings.Contains(got, "model = 'new' # keep") {
		t.Fatalf("值应原位更新且保留注释：\n%s", got)
	}
}

func TestTOMLSetValueReplacesTableWithScalar(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("[x]\ny = 1\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetValue([]string{"x"}, "plain"); err != nil {
		t.Fatalf("replace table with scalar: %v", err)
	}
	root, err := doc.DecodeMap()
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if root["x"] != "plain" {
		t.Fatalf("x 应替换为标量：%#v", root["x"])
	}
}

func TestTOMLSetValueReplacesScalarWithTable(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("probe = 'old'\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetValue([]string{"probe"}, map[string]any{"command": "node"}); err != nil {
		t.Fatalf("replace scalar with table: %v", err)
	}
	root, err := doc.DecodeMap()
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	probe, ok := root["probe"].(map[string]any)
	if !ok || probe["command"] != "node" {
		t.Fatalf("probe 应替换为表：%#v", root["probe"])
	}
}

func TestTOMLSetValueNormalizesContainerValues(t *testing.T) {
	doc, err := ParseTOMLDocument(nil)
	if err != nil {
		t.Fatalf("parse empty: %v", err)
	}
	if err := doc.SetTable([]string{"probe"}, map[string]any{
		"env":    map[string]string{"K": "V"},
		"ratio":  float32(1.5),
		"levels": []map[string]any{{"value": "low"}},
	}); err != nil {
		t.Fatalf("set table: %v", err)
	}
	root, err := doc.DecodeMap()
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	probe := root["probe"].(map[string]any)
	if probe["env"].(map[string]any)["K"] != "V" {
		t.Fatalf("map[string]string 应归一为 map[string]any：%#v", probe["env"])
	}
	if probe["ratio"] != 1.5 {
		t.Fatalf("float32 应归一为 float64：%#v (%T)", probe["ratio"], probe["ratio"])
	}
	levels := probe["levels"].([]any)
	if len(levels) != 1 || levels[0].(map[string]any)["value"] != "low" {
		t.Fatalf("嵌套 map 数组应归一：%#v", levels)
	}
}

func TestTOMLSetTableRollsBackPartialSyncOnError(t *testing.T) {
	src := "[probe]\na = 'old'\n"
	doc, err := ParseTOMLDocument([]byte(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetTable([]string{"probe"}, map[string]any{
		"a": "new",
		"z": ^uint64(0),
	}); err == nil {
		t.Fatal("含不可编码值的表同步应报错")
	}
	if got := doc.String(); got != src {
		t.Fatalf("失败的表同步应回滚全部改动：\n got: %q\nwant: %q", got, src)
	}
}

func TestTOMLSetValueRejectsUnsignedOverflowWithoutChanges(t *testing.T) {
	doc, err := ParseTOMLDocument(nil)
	if err != nil {
		t.Fatalf("parse empty: %v", err)
	}
	if err := doc.SetValue([]string{"huge"}, ^uint64(0)); err == nil {
		t.Fatal("超过 int64 的 uint 应编码报错")
	}
	if got := doc.String(); got != "" {
		t.Fatalf("编码失败不应修改文档：%q", got)
	}
}

func TestTOMLDocumentPreservesUTF8BOMOnRewrite(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("\xef\xbb\xbfmodel = 'old' # keep\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetValue([]string{"model"}, "new"); err != nil {
		t.Fatalf("set: %v", err)
	}
	got := doc.String()
	if !strings.HasPrefix(got, "\xef\xbb\xbf") {
		t.Fatalf("应保留 BOM：%q", got)
	}
	if !strings.Contains(got, "model = 'new' # keep") {
		t.Fatalf("BOM 后内容应保留并更新：%q", got)
	}
}

func TestTOMLDocumentPreservesExistingCRLF(t *testing.T) {
	doc, err := ParseTOMLDocument([]byte("model = 'old' # keep\r\n\r\n[tools]\r\nweb = true\r\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := doc.SetValue([]string{"model"}, "new"); err != nil {
		t.Fatalf("set: %v", err)
	}
	got := doc.String()
	if !strings.Contains(got, "model = 'new' # keep\r\n") || strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
		t.Fatalf("应保留原 CRLF 行尾：%q", got)
	}
}

func TestDecodeTOMLMapAcceptsUTF8BOM(t *testing.T) {
	root, err := DecodeTOMLMap([]byte("\xef\xbb\xbfa = 1\n"))
	if err != nil {
		t.Fatalf("decode BOM: %v", err)
	}
	if !reflect.DeepEqual(root, map[string]any{"a": int64(1)}) {
		t.Fatalf("BOM 解码：%#v", root)
	}
}

func TestDecodeTOMLMapTreatsBlankAsEmpty(t *testing.T) {
	for _, content := range [][]byte{nil, []byte(""), []byte("  \n")} {
		root, err := DecodeTOMLMap(content)
		if err != nil || len(root) != 0 {
			t.Fatalf("空白应得空表：(%#v, %v)", root, err)
		}
	}
}

func TestDecodeTOMLMapRejectsInvalidTOML(t *testing.T) {
	if _, err := DecodeTOMLMap([]byte("a = [\n")); err == nil {
		t.Fatal("非法 TOML 应报错")
	}
}

func TestTOMLDocumentRoundTripsLocalDate(t *testing.T) {
	src := "[tools]\ndate = 2024-01-02 # keep\n"
	doc, err := ParseTOMLDocument([]byte(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	root, err := doc.DecodeMap()
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	date, ok := root["tools"].(map[string]any)["date"].(toml.LocalDate)
	if !ok || date.Year != 2024 || date.Month != 1 || date.Day != 2 {
		t.Fatalf("LocalDate 应按类型解码：%#v (%T)", root["tools"], root["tools"])
	}
	if err := doc.SetTable([]string{"tools"}, map[string]any{"date": toml.LocalDate{Year: 2024, Month: 1, Day: 2}}); err != nil {
		t.Fatalf("set same local date: %v", err)
	}
	if doc.String() != src {
		t.Fatalf("LocalDate 透传应保持字节不变：\n%s", doc.String())
	}
}
