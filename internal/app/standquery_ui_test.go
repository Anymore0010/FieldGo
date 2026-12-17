package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Anymore0010/FieldGo/internal/converter"
	"github.com/Anymore0010/FieldGo/internal/standquery"
	"github.com/Anymore0010/FieldGo/internal/store"
)

func waitFor(t *testing.T, tt *ui.Tester, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for {
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("condition not met in time; texts=%v", tt.Texts())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestStandQueryToolSwitcherAndSettings(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()

	if err := tt.Click("切换工具"); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	found := false
	for _, m := range menu {
		if strings.Contains(m, "stand_query 生成") {
			found = true
		}
	}
	if !found {
		t.Fatalf("tool menu lacks stand_query 生成: %v", menu)
	}
	tt.CloseMenu()

	a.setTool(store.StandQueryTool)
	tt.Frame()
	if !tt.HasText("stand_query 生成") || !tt.HasText("从一张表格开始") || !tt.HasText("开始生成") {
		t.Fatalf("stand_query page texts missing: %v", tt.Texts())
	}
	if a.sq.protocol == nil {
		t.Fatal("embedded protocol did not load")
	}
	if !strings.Contains(a.sq.protocolState.Peek(), "内置协议快照") {
		t.Fatalf("protocol state = %q", a.sq.protocolState.Peek())
	}

	// Open tool settings and save.
	if err := tt.Click("工具设置"); err != nil {
		t.Fatalf("open tool settings: %v", err)
	}
	tt.Frame()
	for _, want := range []string{"LLM 与协议设置", "Base URL", "API Key", "协议文件路径", "并发数"} {
		if !tt.HasText(want) {
			t.Errorf("settings dialog lacks %q: %v", want, tt.Texts())
		}
	}
	a.sq.baseURL.Set("http://127.0.0.1:9999/v1")
	a.sq.model.Set("test-model")
	a.sq.apiKey.Set("sk-local-test")
	a.sq.concurrency.Set("8")
	a.sq.timeout.Set("30")
	a.sq.lang.Set("ja-JP")
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	tt.Frame()
	cfg, err := standquery.LoadConfig(filepath.Join(dir, "tools", store.StandQueryTool))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseURL != "http://127.0.0.1:9999/v1" || cfg.Model != "test-model" || cfg.APIKey != "sk-local-test" || cfg.Concurrency != 8 || cfg.TimeoutSeconds != 30 || cfg.Language != "ja-JP" {
		t.Fatalf("saved config = %+v", cfg)
	}
	// Repository itself must not contain the key (config is only in app data).
	if _, err := os.Stat(filepath.Join(dir, "tools", store.StandQueryTool, "config.json")); err != nil {
		t.Fatalf("config.json not written: %v", err)
	}

	// Invalid protocol path yields a clear error state and blocks generation.
	a.sq.protocolPath.Set(filepath.Join(dir, "missing-protocol.json"))
	a.sqReloadProtocol()
	if a.sq.protocol != nil || !strings.Contains(a.sq.protocolState.Peek(), "协议错误") {
		t.Fatalf("broken protocol state = %q protocol=%v", a.sq.protocolState.Peek(), a.sq.protocol)
	}
	// Restore embedded protocol.
	a.sq.protocolPath.Set("")
	a.sqReloadProtocol()
	if a.sq.protocol == nil {
		t.Fatal("embedded protocol should reload")
	}

	// Switching back keeps the original table-convert tool page.
	a.setTool(store.ConvertTool)
	tt.Frame()
	if !tt.HasText("从一张源表开始") {
		t.Fatalf("table-convert empty state missing: %v", tt.Texts())
	}
}

func TestStandQueryGenerateCacheExport(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var req struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		sys := ""
		if len(req.Messages) > 0 {
			sys = req.Messages[0].Content
		}
		content := `{"type":"simple","stand_query":"打开车窗"}`
		if !strings.Contains(sys, "open_window") {
			content = `{"type":"simple","stand_query":"未知"}`
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": content}}},
		})
	}))
	defer srv.Close()

	src := filepath.Join(dir, "input.csv")
	csv := "uid,text,service,intent,type,lang\n" +
		`u1,Wie spät ist es?,chat,,,` + "\n" +
		`u2,öffne Wetter,weather,open_weather,simple,de` + "\n" +
		`u3,Öffne das Fenster,carControl,open_window,simple,de` + "\n"
	if err := os.WriteFile(src, []byte(csv), 0o644); err != nil {
		t.Fatal(err)
	}
	tbl, err := converter.Load(src)
	if err != nil {
		t.Fatal(err)
	}

	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	a.setTool(store.StandQueryTool)
	tt.Frame()
	a.sq.baseURL.Set(srv.URL)
	a.sq.model.Set("fake-model")
	a.sq.apiKey.Set("test-key")
	a.sq.concurrency.Set("2")
	a.sq.timeout.Set("5")
	a.sqApplyTable(tbl)
	tt.Frame()
	if a.sq.uidCol.Peek() != "uid" || a.sq.textCol.Peek() != "text" || a.sq.svcCol.Peek() != "service" || a.sq.intentCol.Peek() != "intent" || a.sq.typeCol.Peek() != "type" || a.sq.langCol.Peek() != "lang" {
		t.Fatalf("auto mapping = uid %q text %q svc %q intent %q type %q lang %q", a.sq.uidCol.Peek(), a.sq.textCol.Peek(), a.sq.svcCol.Peek(), a.sq.intentCol.Peek(), a.sq.typeCol.Peek(), a.sq.langCol.Peek())
	}
	if !tt.HasText("列映射") || !tt.HasText("开始生成") || !tt.HasText("uid 列（拼接上下文）") || !tt.HasText("text 列（必填）") {
		t.Fatalf("page after import missing controls/labels: %v", tt.Texts())
	}

	// Request starts with a confirmation dialog showing the estimate.
	a.sqRequestStart(false)
	tt.Frame()
	for _, want := range []string{"确认开始生成", "3 行", "预计调用模型次数", "1 次", "fake-model"} {
		if !tt.HasText(want) {
			t.Errorf("confirm dialog lacks %q: %v", want, tt.Texts())
		}
	}
	if err := tt.Click("确认开始"); err != nil {
		t.Fatalf("confirm start: %v", err)
	}
	waitFor(t, tt, func() bool {
		return !a.sq.running.Peek() && len(a.sq.resultsRows()) == 3 && a.sq.progress.Peek().Done == 3
	})
	if calls.Load() != 1 {
		t.Fatalf("model calls = %d, want 1", calls.Load())
	}
	rows := a.sq.resultsRows()
	if rows[0].Status != standquery.StatusSkipped || rows[0].StandQuery != "" {
		t.Fatalf("chat row = %+v", rows[0])
	}
	if rows[1].Status != standquery.StatusOK || rows[1].StandQuery != "打开天气" {
		t.Fatalf("weather page row = %+v", rows[1])
	}
	if rows[2].Status != standquery.StatusOK || rows[2].StandQuery != "打开车窗" {
		t.Fatalf("car row = %+v", rows[2])
	}
	if !tt.HasText("生成进度") {
		t.Fatalf("result panel missing: %v", tt.Texts())
	}
	// The rendered preview must reflect the final snapshot, not only the state slice.
	if !tt.HasText("打开车窗") || !tt.HasText("打开天气") {
		t.Fatalf("result preview did not update: %v", tt.Texts())
	}
	if tt.HasText("待生成") {
		t.Fatalf("result preview still shows pending rows: %v", tt.Texts())
	}

	// Export keeps existing type in place and appends the missing result columns.
	out := filepath.Join(dir, "out.xlsx")
	if err := a.sqExportTo(out); err != nil {
		t.Fatal(err)
	}
	exported, err := converter.Load(out)
	if err != nil {
		t.Fatal(err)
	}
	wantHeaders := []string{"uid", "text", "service", "intent", "type", "lang", "stand_query", "status", "issues"}
	if len(exported.Fields) != len(wantHeaders) {
		t.Fatalf("exported headers = %v", exported.Fields)
	}
	for i, w := range wantHeaders {
		if exported.Fields[i].Name != w {
			t.Fatalf("header %d = %q, want %q", i, exported.Fields[i].Name, w)
		}
	}
	if len(exported.Rows) != 3 || exported.Rows[2][6] != "打开车窗" || exported.Rows[1][6] != "打开天气" || exported.Rows[0][7] != "skipped" {
		t.Fatalf("exported rows = %v", exported.Rows)
	}

	// A second run hits the cache for the only model row.
	a.sqRequestStart(false)
	tt.Frame()
	if a.sq.plan.Peek().CacheHits != 1 || a.sq.plan.Peek().Calls != 0 {
		t.Fatalf("plan = %+v, want 1 cache hit and 0 calls", a.sq.plan.Peek())
	}
	if err := tt.Click("确认开始"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool {
		return !a.sq.running.Peek() && len(a.sq.resultsRows()) == 3 && a.sq.progress.Peek().Done == 3
	})
	if calls.Load() != 1 {
		t.Fatalf("cache run made extra calls: %d", calls.Load())
	}
	if !a.sq.resultsRows()[2].UsedCache {
		t.Fatalf("row should come from cache: %+v", a.sq.resultsRows()[2])
	}

	// Regenerate clears the cache and calls the model again.
	a.sqRequestStart(true)
	tt.Frame()
	if a.sq.plan.Peek().CacheHits != 0 || a.sq.plan.Peek().Calls != 1 {
		t.Fatalf("regenerate plan = %+v, want 1 call and no cache hits", a.sq.plan.Peek())
	}
	if err := tt.Click("确认开始"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool {
		return !a.sq.running.Peek() && a.sq.progress.Peek().Done == 3
	})
	if calls.Load() != 2 {
		t.Fatalf("regenerate calls = %d, want 2", calls.Load())
	}

	// Run records were written under tools/stand-query/runs/.
	ids, err := store.ListRuns(store.StandQueryTool)
	if err != nil || len(ids) == 0 {
		t.Fatalf("run records = %v, err=%v", ids, err)
	}
}

func TestStandQueryCancelStopsUI(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-block:
		case <-r.Context().Done():
			return
		}
	}))
	defer func() {
		close(block)
		srv.Close()
	}()
	src := filepath.Join(dir, "in.csv")
	_ = os.WriteFile(src, []byte("uid,text,service,intent,type\nu1,Öffne,carControl,open_window,simple\n"), 0o644)
	tbl, err := converter.Load(src)
	if err != nil {
		t.Fatal(err)
	}
	a := New()
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	a.setTool(store.StandQueryTool)
	tt.Frame()
	a.sq.baseURL.Set(srv.URL)
	a.sq.model.Set("fake")
	a.sq.apiKey.Set("k")
	a.sq.timeout.Set("30")
	a.sqApplyTable(tbl)
	tt.Frame()
	a.sqRequestStart(false)
	tt.Frame()
	if err := tt.Click("确认开始"); err != nil {
		t.Fatal(err)
	}
	// Wait until the request is in flight, then click cancel.
	deadline := time.Now().Add(2 * time.Second)
	for a.sq.running.Peek() == false && time.Now().Before(deadline) {
		tt.Frame()
		time.Sleep(10 * time.Millisecond)
	}
	for i := 0; i < 20; i++ {
		tt.Frame()
		if _, ok := tt.Find("取消生成"); ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := tt.Click("取消生成"); err != nil {
		t.Fatalf("click cancel: %v", err)
	}
	waitFor(t, tt, func() bool { return !a.sq.running.Peek() })
	if a.sq.resultsRows()[0].Status != standquery.StatusFailed {
		t.Fatalf("canceled row = %+v", a.sq.resultsRows()[0])
	}
}

func TestStandQueryManualColumnMapping(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	a.setTool(store.StandQueryTool)
	tt.Frame()
	src := filepath.Join(dir, "mapped.csv")
	content := "编号,话语,服务,意图,类型,语种\n" +
		`u1,Hallo,musicX,play,simple,de` + "\n"
	if err := os.WriteFile(src, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	tbl, err := converter.Load(src)
	if err != nil {
		t.Fatal(err)
	}
	a.sqApplyTable(tbl)
	tt.Frame()
	// Auto-match knows the standard Chinese aliases; otherwise the user maps them manually.
	a.sq.uidCol.Set("编号")
	a.sq.textCol.Set("话语")
	a.sq.svcCol.Set("服务")
	a.sq.intentCol.Set("意图")
	a.sq.typeCol.Set("类型")
	a.sq.langCol.Set("语种")
	rows, err := a.sqBuildRows()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].UID != "u1" || rows[0].Text != "Hallo" || rows[0].Service != "musicX" || rows[0].Intent != "play" || rows[0].Type != "simple" || rows[0].Lang != "de" {
		t.Fatalf("mapped rows = %+v", rows)
	}
	a.sq.textCol.Set("")
	if _, err := a.sqBuildRows(); err == nil {
		t.Fatal("missing required text mapping should fail")
	}
}

func minimalProtocolFileBytes(standQuery bool, templates []string) []byte {
	doc := map[string]any{
		"schema": "intent_protocol/v9",
		"services": map[string]any{
			"demo": map[string]any{
				"summary": "演示服务",
				"allowed_slots": map[string]any{
					"poi": map[string]any{"zh": "地点", "indexed": true, "扣槽": true, "抽槽": true, "zh_pool": []string{"上海"}},
				},
				"intents": map[string]any{
					"go": map[string]any{
						"status": "active", "zh": "去某地",
						"types": []any{map[string]any{
							"type": "simple", "stand_query": standQuery, "description": "导航去某地",
							"templates": templates, "slots": []any{}, "slot_values": map[string]any{},
							"nlu": "", "nlu_values": "", "infinite_slot_examples": []any{}, "fc_supported": true,
						}},
					},
				},
			},
		},
	}
	b, _ := json.MarshalIndent(doc, "", "  ")
	return b
}

func TestStandQueryProtocolImportExportRestore(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	a.setTool(store.StandQueryTool)
	tt.Frame()
	builtinHash := a.sq.protocol.Hash
	if a.sq.protocol.Source != standquery.SourceBuiltin {
		t.Fatalf("initial source = %q", a.sq.protocol.Source)
	}
	if !strings.Contains(a.sq.protocolState.Peek(), "内置协议快照") || !strings.Contains(a.sq.protocolState.Peek(), builtinHash[:12]) {
		t.Fatalf("protocol state = %q", a.sq.protocolState.Peek())
	}

	// Settings dialog offers the protocol actions and full hash.
	if err := tt.Click("工具设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, want := range []string{"导入协议…", "导出协议…", "恢复内置协议", "Hash：" + builtinHash} {
		if !tt.HasText(want) {
			t.Errorf("settings lacks %q: %v", want, tt.Texts())
		}
	}

	// Invalid file fails clearly and leaves the builtin protocol active.
	badPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badPath, []byte(`{"schema":"nope","services":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.sqImportProtocolFrom(badPath); err == nil {
		t.Fatal("invalid protocol import should fail")
	}
	if a.sq.protocol == nil || a.sq.protocol.Hash != builtinHash {
		t.Fatalf("invalid import changed active protocol: %+v", a.sq.protocol)
	}
	if _, err := os.Stat(standquery.ImportedProtocolPath(filepath.Join(dir, "tools", store.StandQueryTool))); !os.IsNotExist(err) {
		t.Fatalf("invalid import wrote protocol.json: %v", err)
	}

	// Import a valid modified protocol; it takes effect immediately and is shown.
	goodPath := filepath.Join(dir, "modified.json")
	goodBytes := minimalProtocolFileBytes(false, []string{"导航到<poi>"})
	if err := os.WriteFile(goodPath, goodBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.sqImportProtocolFrom(goodPath); err != nil {
		t.Fatalf("import valid protocol: %v", err)
	}
	tt.Frame()
	importedHash := a.sq.protocol.Hash
	if importedHash == builtinHash || a.sq.protocol.Source != standquery.SourceImported {
		t.Fatalf("imported protocol = source %q hash %q", a.sq.protocol.Source, importedHash)
	}
	if !strings.Contains(a.sq.protocolState.Peek(), "已导入协议") || !strings.Contains(a.sq.protocolState.Peek(), importedHash[:12]) {
		t.Fatalf("state after import = %q", a.sq.protocolState.Peek())
	}
	if !strings.Contains(a.sq.protocolInfo.Peek(), importedHash) {
		t.Fatalf("protocol info lacks full hash: %q", a.sq.protocolInfo.Peek())
	}
	if a.sq.protocolPath.Peek() != "" {
		t.Fatalf("external path should be cleared after import: %q", a.sq.protocolPath.Peek())
	}
	// Imported protocol behavior drives planning: stand_query=false -> skipped.
	plan := standquery.BuildPlan(a.sq.protocol, []standquery.RowInput{{Text: "去上海", Service: "demo", Intent: "go", Type: "simple"}}, "de", false)
	if plan.Rows[0].Action != standquery.ActionSkip {
		t.Fatalf("imported behavior not active: %+v", plan.Rows[0])
	}

	// Export current protocol as formatted JSON and re-import it.
	exportPath := filepath.Join(dir, "exported.json")
	if err := a.sqExportProtocolTo(exportPath); err != nil {
		t.Fatalf("export protocol: %v", err)
	}
	exported, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(exported), "intent_protocol/v9") || !strings.Contains(string(exported), "\n  ") {
		t.Fatalf("exported protocol not formatted: %s", exported[:120])
	}
	if err := a.sqImportProtocolFrom(exportPath); err != nil {
		t.Fatalf("re-import exported protocol: %v", err)
	}
	if a.sq.protocol.Hash != importedHash {
		t.Fatalf("roundtrip hash = %q, want %q", a.sq.protocol.Hash, importedHash)
	}

	// Restore builtin via the settings button and make sure it persists.
	if err := tt.Click("恢复内置协议"); err != nil {
		t.Fatalf("restore builtin: %v", err)
	}
	tt.Frame()
	if a.sq.protocol == nil || a.sq.protocol.Source != standquery.SourceBuiltin || a.sq.protocol.Hash != builtinHash {
		t.Fatalf("restored protocol = %+v", a.sq.protocol)
	}
	if !strings.Contains(a.sq.protocolState.Peek(), "内置协议快照") {
		t.Fatalf("state after restore = %q", a.sq.protocolState.Peek())
	}
	if _, err := os.Stat(standquery.ImportedProtocolPath(filepath.Join(dir, "tools", store.StandQueryTool))); !os.IsNotExist(err) {
		t.Fatalf("protocol.json still exists after restore: %v", err)
	}

	// Restart (new App) keeps an imported protocol active because it is persisted locally.
	if err := a.sqImportProtocolFrom(goodPath); err != nil {
		t.Fatal(err)
	}
	a2 := New()
	tt2 := ui.NewTester(a2.View, 1400, 900)
	tt2.Frame()
	a2.setTool(store.StandQueryTool)
	waitFor(t, tt2, func() bool { return a2.sq.protocol != nil })
	if a2.sq.protocol.Source != standquery.SourceImported || a2.sq.protocol.Hash != importedHash {
		t.Fatalf("restart did not restore imported protocol: %+v", a2.sq.protocol)
	}
}

func TestStandQueryPreviewClearsOnNewTable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	a.setTool(store.StandQueryTool)
	tt.Frame()
	oldTable, err := converter.Load(writeTempCSV(t, dir, "old.csv", "uid,text,service,intent\nu1,Öffne,carControl,open_window\n"))
	if err != nil {
		t.Fatal(err)
	}
	a.sqApplyTable(oldTable)
	a.sq.resultData = []standquery.Result{{StandQuery: "旧结果文本", Type: "simple", Status: standquery.StatusOK}}
	a.sqPublishResults()
	tt.Frame()
	if !tt.HasText("旧结果文本") {
		t.Fatalf("old preview not rendered: %v", tt.Texts())
	}
	newTable, err := converter.Load(writeTempCSV(t, dir, "new.csv", "uid,text,service,intent\nu2,Hallo,chat,\n"))
	if err != nil {
		t.Fatal(err)
	}
	a.sqApplyTable(newTable)
	tt.Frame()
	if tt.HasText("旧结果文本") {
		t.Fatalf("old preview remained after importing a new table: %v", tt.Texts())
	}
	if tt.HasText("尚未生成") == false {
		t.Fatalf("new table should show empty result state: %v", tt.Texts())
	}
}

func TestActiveToolRestoredOnReopen(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	a.setTool(store.StandQueryTool)
	tt.Frame()
	if a.tool.Peek() != store.StandQueryTool {
		t.Fatalf("active tool = %q", a.tool.Peek())
	}
	// A fresh App reads the saved tool from app.json and opens the stand_query page.
	a2 := New()
	if a2.tool.Peek() != store.StandQueryTool {
		t.Fatalf("restored tool = %q, want %q", a2.tool.Peek(), store.StandQueryTool)
	}
	tt2 := ui.NewTester(a2.View, 1400, 900)
	tt2.Frame()
	waitFor(t, tt2, func() bool { return a2.sq.inited && !a2.busy.Peek() })
	if !tt2.HasText("stand_query 生成") || !tt2.HasText("从一张表格开始") {
		t.Fatalf("restored page texts missing: %v", tt2.Texts())
	}
	// Switching back to table-convert also persists.
	a2.setTool(store.ConvertTool)
	a3 := New()
	if a3.tool.Peek() != store.ConvertTool {
		t.Fatalf("tool after switching back = %q", a3.tool.Peek())
	}
}

func writeTempCSV(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
