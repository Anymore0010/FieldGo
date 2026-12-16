package converter

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testTable() *Table {
	t, err := LoadCSVBytes("t.csv", "", []byte(`name,phone,date,amount,status
Alice,138-0013-8000,2024/07/03,"1,280.50",paid
Bob,139 1122 3344,2024年7月5日,860,unpaid
`))
	if err != nil {
		panic(err)
	}
	return t
}

func TestParseAndFormat(t *testing.T) {
	if n, ok := ParseNumber("¥ 1,280.50"); !ok || n != 1280.5 {
		t.Fatalf("number = %v %v", n, ok)
	}
	if got := FormatNumber(1280.5); got != "1,280.50" {
		t.Fatalf("format = %q", got)
	}
	for _, in := range []string{"2024/07/03 14:22", "2024年7月3日", "03.07.2024"} {
		if _, ok := ParseDate(in); !ok {
			t.Fatalf("date %q not parsed", in)
		}
	}
	if got := CollapseSpace("  a   b  "); got != "a b" {
		t.Fatalf("collapse = %q", got)
	}
}

func TestTransforms(t *testing.T) {
	fields := []Field{{Name: "a", Column: 0}, {Name: "b", Column: 1}, {Name: "c", Column: 2}}
	rules := []Rule{
		{Source: "a", Target: "trim", Transform: TransformTrim},
		{Source: "b", Target: "tpl", Transform: TransformTemplate, Params: Params{Template: "x-{a}-{b}"}},
		{Source: "", Target: "cmp", Transform: TransformCompare, Params: Params{CompareExpr: "{a}:{b} == bo:b"}},
		{Source: "c", Target: "json", Transform: TransformJSON, Params: Params{JSONFields: []string{"a", "b"}, JSONIndent: 2}},
	}
	run := Compile(fields, rules)
	row := []string{" bo ", "b", "z"}
	cells := run.ConvertRow(row)
	if cells[0].Text != "bo" {
		t.Fatalf("trim = %q", cells[0].Text)
	}
	if cells[1].Text != "x-bo-b" {
		t.Fatalf("template = %q", cells[1].Text)
	}
	if cells[2].Text != "是" {
		t.Fatalf("compare = %q (%s)", cells[2].Text, cells[2].Err)
	}
	if !strings.Contains(cells[3].Text, "\"a\": \"bo\"") {
		t.Fatalf("json = %q", cells[3].Text)
	}
	if cells[3].Object == nil {
		t.Fatal("json object missing")
	}
}

func TestCSVEncodingAndDelimiter(t *testing.T) {
	raw := "\ufeffname\tvalue\r\n\"a,b\"\t1\r\n"
	tbl, err := LoadCSVBytes("x.csv", "", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(tbl.Fields) != 2 || tbl.Rows[0][0] != "a,b" {
		t.Fatalf("table = %+v", tbl)
	}
}

func TestJSONL(t *testing.T) {
	raw := "{\"b\":1,\"a\":\"x\"}\n{\"a\":\"y\",\"c\":true}\n"
	tbl, err := LoadJSONBytes("x.jsonl", "", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(tbl.Fields) != 3 || tbl.Fields[0].Name != "b" || tbl.Rows[1][2] != "true" {
		t.Fatalf("table = %+v", tbl)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "out.jsonl")
	rules := []Rule{{Source: "b", Target: "n"}, {Source: "a", Target: "text"}}
	if _, err := SaveJSONL(path, Compile(tbl.Fields, rules), tbl.Rows); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"n":"1"`) || !strings.Contains(string(data), `"text":"x"`) {
		t.Fatalf("jsonl = %s", data)
	}
}

func TestExcelRoundtrip(t *testing.T) {
	tbl := testTable()
	dir := t.TempDir()
	path := filepath.Join(dir, "out.xlsx")
	rules := []Rule{
		{Source: "name", Target: "name"},
		{Source: "amount", Target: "amount", Transform: TransformNumber},
	}
	if _, err := SaveXLSX(path, Compile(tbl.Fields, rules), tbl.Rows); err != nil {
		t.Fatal(err)
	}
	back, err := LoadExcel("out.xlsx", path, FormatXLSX)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Rows) != 2 || back.Rows[0][1] != "1280.5" {
		t.Fatalf("back = %+v", back)
	}
}

func TestPreviewLimitAndSamples(t *testing.T) {
	tbl := testTable()
	rules := []Rule{{Source: "name", Target: "name"}, {Source: "phone", Target: "phone", Transform: TransformDigits}}
	p := Compile(tbl.Fields, rules).Preview(tbl.Rows, 1)
	if p.PreviewLen != 1 || len(p.Rows) != 1 || p.TotalRows != 2 {
		t.Fatalf("preview = %+v", p)
	}
	if p.Samples[1].Text != "13800138000" {
		t.Fatalf("sample = %q", p.Samples[1].Text)
	}
	if p.Usage["name"] != 1 || p.Usage["phone"] != 1 {
		t.Fatalf("usage = %v", p.Usage)
	}
}

var _ = csv.Writer{}

func TestRuleSetRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rules.json")
	rules := []Rule{
		{ID: "a", Source: "订单号", Target: "订单号"},
		{ID: "b", Source: "", Target: "模型", Transform: TransformCompare, Params: Params{CompareExpr: "{a}:{b} == x"}},
	}
	if err := SaveRuleSet(path, "测试规则", rules); err != nil {
		t.Fatal(err)
	}
	got, err := LoadRuleSet(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Schema != RuleSetSchema || got.ID != "rules" || got.Name != "测试规则" || len(got.Rules) != 2 {
		t.Fatalf("set = %+v", got)
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() || len(got.SourceFields) == 0 {
		t.Fatalf("metadata = %+v", got)
	}
	if issues := got.Validate(); len(issues) != 0 {
		t.Fatalf("validation = %+v", issues)
	}
	if got.Rules[1].Params.CompareExpr != "{a}:{b} == x" {
		t.Fatalf("params = %+v", got.Rules[1].Params)
	}
}

func TestLegacyRuleSetMigrates(t *testing.T) {
	legacy := []byte(`{"app":"fieldgo","version":1,"name":"旧规则","saved_at":"2026-12-13T16:00:00+08:00","rules":[{"id":"a","target":"结果","transform":"constant","params":{"constant":"x"}}]}`)
	set, err := ParseRuleSet(legacy, "fallback")
	if err != nil {
		t.Fatal(err)
	}
	if set.Schema != RuleSetSchema || set.Name != "旧规则" || set.ID != "" {
		t.Fatalf("set = %+v", set)
	}
	if !set.UpdatedAt.Equal(time.Date(2026, 12, 13, 16, 0, 0, 0, time.FixedZone("", 8*3600))) {
		t.Fatalf("saved_at lost: %v", set.UpdatedAt)
	}
	if _, err := ParseRuleSet([]byte(`{"schema":"other/rules@1","rules":[]}`), ""); err == nil {
		t.Fatal("unknown schema accepted")
	}
}

func TestRuleSetSaveAdvancesUpdatedAt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.json")
	rules := []Rule{{ID: "r1", Target: "x", Type: TypeInteger, Transform: TransformConstant, Params: Params{Constant: "1"}}}
	if err := SaveRuleSet(path, "时间戳", rules); err != nil {
		t.Fatal(err)
	}
	first, err := LoadRuleSet(path)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if err := SaveRuleSet(path, "时间戳", rules); err != nil {
		t.Fatal(err)
	}
	second, err := LoadRuleSet(path)
	if err != nil {
		t.Fatal(err)
	}
	if !second.UpdatedAt.After(first.UpdatedAt) {
		t.Fatalf("updated_at did not advance: %v -> %v", first.UpdatedAt, second.UpdatedAt)
	}
	if !second.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("created_at changed: %v -> %v", first.CreatedAt, second.CreatedAt)
	}
	if second.Rules[0].Type != TypeInteger {
		t.Fatalf("declared type lost: %+v", second.Rules[0])
	}
}

func TestReferencedFieldsTextModeAndStableOrder(t *testing.T) {
	textRule := Rule{ID: "j", Target: "out", Transform: TransformJSON, Params: Params{
		JSONMode:    "text",
		JSONKeyText: "客户姓名=name\n订单号=order",
	}}
	got := ReferencedFields([]Rule{textRule})
	if len(got) != 2 || got[0] != "客户姓名" || got[1] != "订单号" {
		t.Fatalf("text refs = %v", got)
	}
	stableRule := Rule{ID: "s", Target: "out", Transform: TransformJSON, Params: Params{
		JSONFields: []string{"first"},
		JSONKeys:   map[string]string{"z": "Z", "a": "A", "first": "F"},
	}}
	got = ReferencedFields([]Rule{stableRule})
	want := []string{"first", "a", "z"}
	if !equalStringSlices(got, want) {
		t.Fatalf("refs = %v, want %v", got, want)
	}
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestJSONFieldOrderFollowsSelection(t *testing.T) {
	tbl := &Table{Fields: []Field{{Name: "a", Column: 0}, {Name: "b", Column: 1}}}
	rules := []Rule{{ID: "j", Target: "out", Transform: TransformJSON, Params: Params{JSONFields: []string{"b", "a"}}}}
	cell := Compile(tbl.Fields, rules).ConvertRow([]string{"1", "2"})[0]
	b, a := strings.Index(cell.Text, `"b":`), strings.Index(cell.Text, `"a":`)
	if b < 0 || a < 0 || b > a {
		t.Fatalf("json order = %s", cell.Text)
	}
}

func TestJSONMappingStructuredWhenSafe(t *testing.T) {
	raw := []byte(`{"app":"fieldgo","version":1,"rules":[{"id":"j","target":"out","transform":"json","params":{"json_mapping":"order=订单号\nname=客户姓名"}}]}`)
	set, err := ParseRuleSet(raw, "")
	if err != nil {
		t.Fatal(err)
	}
	p := set.Rules[0].Params
	if p.JSONMapping != "" || len(p.JSONFields) != 2 || p.JSONKeys["订单号"] != "order" || p.JSONKeys["客户姓名"] != "name" {
		t.Fatalf("params = %+v", p)
	}
	if len(set.SourceFields) != 2 || set.SourceFields[0] != "订单号" {
		t.Fatalf("source fields = %v", set.SourceFields)
	}
}

func TestJSONMappingLiteralStaysLegacy(t *testing.T) {
	raw := []byte(`{"app":"fieldgo","version":1,"rules":[{"id":"j","target":"out","transform":"json","params":{"json_mapping":"literal=\"固定值\"\nname=客户姓名"}}]}`)
	set, err := ParseRuleSet(raw, "")
	if err != nil {
		t.Fatal(err)
	}
	p := set.Rules[0].Params
	if p.JSONMapping == "" || len(p.JSONFields) != 0 {
		t.Fatalf("literal mapping was structured: %+v", p)
	}
	if len(set.SourceFields) != 1 || set.SourceFields[0] != "客户姓名" {
		t.Fatalf("source fields = %v", set.SourceFields)
	}
	fields := []Field{{Name: "客户姓名", Column: 0}}
	cell := Compile(fields, set.Rules).ConvertRow([]string{"林知远"})[0]
	if cell.Err != "" {
		t.Fatalf("cell error = %s", cell.Err)
	}
	if !strings.Contains(cell.Text, `"literal": "固定值"`) || !strings.Contains(cell.Text, `"name": "林知远"`) {
		t.Fatalf("json = %s", cell.Text)
	}
}

func TestJSONMappingRepeatedFieldStaysLegacy(t *testing.T) {
	raw := []byte(`{"app":"fieldgo","version":1,"rules":[{"id":"j","target":"out","transform":"json","params":{"json_mapping":"a=name\nb=name"}}]}`)
	set, err := ParseRuleSet(raw, "")
	if err != nil {
		t.Fatal(err)
	}
	if set.Rules[0].Params.JSONMapping == "" {
		t.Fatalf("repeated field was structured: %+v", set.Rules[0].Params)
	}
	fields := []Field{{Name: "name", Column: 0}}
	cell := Compile(fields, set.Rules).ConvertRow([]string{"Ada"})[0]
	if cell.Err != "" || !strings.Contains(cell.Text, `"a": "Ada"`) || !strings.Contains(cell.Text, `"b": "Ada"`) {
		t.Fatalf("json = %q err=%s", cell.Text, cell.Err)
	}
}

func TestRuleSetValidationFindsDuplicateTargets(t *testing.T) {
	set := RuleSet{Name: "x", Rules: []Rule{
		{ID: "a", Target: "重复"},
		{ID: "b", Target: "重复"},
		{ID: "", Target: "", Transform: "unknown"},
	}}
	set.SourceFields = ReferencedFields(set.Rules)
	issues := set.Validate()
	if len(issues) < 4 {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestCollapseKeepsEdges(t *testing.T) {
	tbl, err := LoadCSVBytes("x.csv", "", []byte("a\n\"  one   two  \"\n"))
	if err != nil {
		t.Fatal(err)
	}
	out := Compile(tbl.Fields, []Rule{{Source: "a", Target: "a", Transform: TransformCollapse}}).ConvertRow(tbl.Rows[0])
	if out[0].Text != " one two " {
		t.Fatalf("collapse = %q", out[0].Text)
	}
}

func TestParseRFC3339(t *testing.T) {
	d, ok := ParseDate("2026-12-08T15:28:04+08:00")
	if !ok {
		t.Fatal("RFC3339 timestamp not parsed")
	}
	if got := FormatDate(d, "YYYY-MM-DD HH:mm"); got != "2026-12-08 15:28" {
		t.Fatalf("formatted = %q", got)
	}
}

func TestJSONKeepsAngleBrackets(t *testing.T) {
	tbl, err := LoadCSVBytes("x.csv", "", []byte("text\n播放歌曲<song0>&&song0=go west\n"))
	if err != nil {
		t.Fatal(err)
	}
	rules := []Rule{{Source: "", Target: "out", Transform: TransformJSON, Params: Params{JSONFields: []string{"text"}, JSONIndent: 2}}}
	cell := Compile(tbl.Fields, rules).ConvertRow(tbl.Rows[0])[0]
	if strings.Contains(cell.Text, `\u003c`) || !strings.Contains(cell.Text, "<song0>&&song0=go west") {
		t.Fatalf("json = %q", cell.Text)
	}
	path := filepath.Join(t.TempDir(), "x.jsonl")
	if _, err := SaveJSONL(path, Compile(tbl.Fields, rules), tbl.Rows); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), `\u003c`) || !strings.Contains(string(data), `<song0>&&song0=go west`) {
		t.Fatalf("jsonl = %s", data)
	}
}

func TestEmptySourceColumn(t *testing.T) {
	fields := []Field{{Name: "a", Column: 0}}
	rules := []Rule{{Source: "", Target: "空列", Transform: TransformNone}}
	p := Compile(fields, rules).Preview([][]string{{"x"}}, 1)
	if p.Issues != 0 || p.Rows[0][0].Text != "" {
		t.Fatalf("empty column = %+v issues=%d", p.Rows[0][0], p.Issues)
	}
	if Header(rules)[0] != "空列" {
		t.Fatalf("header = %v", Header(rules))
	}
}

func TestMergeTablesSameSchemaAppendsRows(t *testing.T) {
	a := &Table{Name: "a.csv", Fields: []Field{{Name: "x", Column: 0}, {Name: "y", Column: 1}}, Rows: [][]string{{"1", "2"}}}
	b := &Table{Name: "b.csv", Fields: []Field{{Name: "y", Column: 0}, {Name: "x", Column: 1}}, Rows: [][]string{{"4", "3"}}}
	got := MergeTables([]*Table{a, b})
	if len(got.Rows) != 2 || got.Rows[1][0] != "3" || got.Rows[1][1] != "4" {
		t.Fatalf("appended rows = %v", got.Rows)
	}
	if got.Fields[0].Name != "x" || got.Fields[1].Name != "y" {
		t.Fatalf("fields = %v", got.Fields)
	}
}

func TestMergeTablesDifferentSchemaJoinsByRow(t *testing.T) {
	a := &Table{Name: "a.csv", Fields: []Field{{Name: "id", Column: 0}}, Rows: [][]string{{"1"}, {"2"}}}
	b := &Table{Name: "b.csv", Fields: []Field{{Name: "score", Column: 0}}, Rows: [][]string{{"90"}}}
	got := MergeTables([]*Table{a, b})
	if len(got.Rows) != 2 {
		t.Fatalf("rows = %v", got.Rows)
	}
	if got.Fields[1].Name != "b.score" {
		t.Fatalf("fields = %v", got.Fields)
	}
	if got.Rows[1][1] != "" || got.Rows[0][1] != "90" {
		t.Fatalf("joined rows = %v", got.Rows)
	}
}

func TestCompareResultStyles(t *testing.T) {
	fields := []Field{{Name: "a", Column: 0}, {Name: "b", Column: 1}}
	for style, want := range map[string]string{
		"":     "是",
		"zh":   "是",
		"en":   "True",
		"10":   "1",
		"zhen": "真",
	} {
		rules := []Rule{{Source: "", Target: "cmp", Transform: TransformCompare, Params: Params{
			CompareExpr: "{a}:{b} == x:y", CompareStyle: style,
		}}}
		got := Compile(fields, rules).ConvertRow([]string{"x", "y"})[0]
		if got.Text != want {
			t.Fatalf("style %q = %q, want %q", style, got.Text, want)
		}
	}
}

func TestConcatMultipleFields(t *testing.T) {
	tbl := &Table{Fields: []Field{{Name: "a", Type: TypeText}, {Name: "b", Type: TypeText}, {Name: "c", Type: TypeText}}, Rows: [][]string{{"A", "B", "C"}}}
	rules := []Rule{{Source: "a", Target: "out", Transform: TransformCombine, Params: Params{
		ConcatFields: []string{"b", "c"}, Separator: "-",
	}}}
	cell := Compile(tbl.Fields, rules).ConvertRow(tbl.Rows[0])[0]
	if cell.Text != "A-B-C" {
		t.Fatalf("concat = %q", cell.Text)
	}
}

func TestConcatNewlineSeparatorEscape(t *testing.T) {
	tbl := &Table{Fields: []Field{{Name: "a", Type: TypeText}, {Name: "b", Type: TypeText}, {Name: "c", Type: TypeText}}, Rows: [][]string{{"A", "B", "C"}}}
	rules := []Rule{{Source: "a", Target: "out", Transform: TransformCombine, Params: Params{
		ConcatFields: []string{"b", "c"}, Separator: `\n`,
	}}}
	cell := Compile(tbl.Fields, rules).ConvertRow(tbl.Rows[0])[0]
	if cell.Text != "A\nB\nC" {
		t.Fatalf("concat newline = %q", cell.Text)
	}
	split := []Rule{{Source: "a", Target: "part", Transform: TransformSplit, Params: Params{
		Delimiter: `\n`, SplitIndex: 1,
	}}}
	in := &Table{Fields: []Field{{Name: "a", Type: TypeText}}, Rows: [][]string{{"x\ny"}}}
	if got := Compile(in.Fields, split).ConvertRow(in.Rows[0])[0]; got.Text != "y" {
		t.Fatalf("split newline = %q", got.Text)
	}
}

func TestValueMappingRowsAndText(t *testing.T) {
	tbl := &Table{Fields: []Field{{Name: "status", Type: TypeText}}, Rows: [][]string{{"已支付"}}}
	rows := []Rule{{Source: "status", Target: "code", Transform: TransformMap, Params: Params{
		MapMode: "rows", MapEntries: []MapEntry{{Old: "已支付", New: "PAID"}},
	}}}
	text := []Rule{{Source: "status", Target: "code", Transform: TransformMap, Params: Params{
		MapMode: "text", Mapping: "已支付=PAID\n已发货=SHIPPED",
	}}}
	for name, rules := range map[string][]Rule{"rows": rows, "text": text} {
		cell := Compile(tbl.Fields, rules).ConvertRow(tbl.Rows[0])[0]
		if cell.Text != "PAID" {
			t.Fatalf("%s map = %q", name, cell.Text)
		}
	}
}

func TestJSONKeyRowsAndText(t *testing.T) {
	tbl := &Table{Fields: []Field{{Name: "a", Type: TypeText}, {Name: "b", Type: TypeText}, {Name: "c", Type: TypeText}}, Rows: [][]string{{"A", "B", "C"}}}
	rows := []Rule{{Target: "obj", Transform: TransformJSON, Params: Params{
		JSONMode: "rows", JSONFields: []string{"a", "b"}, JSONKeys: map[string]string{"a": "alpha"},
	}}}
	rowsCell := Compile(tbl.Fields, rows).ConvertRow(tbl.Rows[0])[0]
	if rowsCell.Err != "" || !strings.Contains(rowsCell.Text, `"alpha": "A"`) || !strings.Contains(rowsCell.Text, `"b": "B"`) {
		t.Fatalf("row JSON keys = %q err=%s", rowsCell.Text, rowsCell.Err)
	}
	text := []Rule{{Target: "obj", Transform: TransformJSON, Params: Params{
		JSONMode: "text", JSONKeyText: "a=alpha\nb\tbeta\nc=alpha",
	}}}
	textCell := Compile(tbl.Fields, text).ConvertRow(tbl.Rows[0])[0]
	if textCell.Err != "" {
		t.Fatal(textCell.Err)
	}
	for _, want := range []string{`"alpha": "A"`, `"beta": "B"`, `"alpha_2": "C"`} {
		if !strings.Contains(textCell.Text, want) {
			t.Fatalf("text JSON keys missing %s in %s", want, textCell.Text)
		}
	}
}
