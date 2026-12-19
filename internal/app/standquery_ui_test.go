package app

import (
	"encoding/json"
	"fmt"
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
	for _, want := range []string{"LLM 与协议设置", "Base URL", "API Key", "协议文件路径", "并发数", "lang 列值映射"} {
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
	a.sq.langMapText.Set("de_DE=de-DE\ncustom=德语")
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
	if cfg.Schema != standquery.ConfigSchema || cfg.LangValueMap["de_DE"] != "de-DE" || cfg.LangValueMap["custom"] != "de-DE" {
		t.Fatalf("saved lang value map = %+v schema=%q", cfg.LangValueMap, cfg.Schema)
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
	if a.sq.uidCol.Peek() != "uid" || a.sq.textCol.Peek() != "text" || a.sq.svcCol.Peek() != "service" || a.sq.intentCol.Peek() != "intent" || a.sq.typeCol.Peek() != "" || a.sq.langCol.Peek() != "lang" {
		t.Fatalf("auto mapping = uid %q text %q svc %q intent %q type %q lang %q (type must stay unmapped)", a.sq.uidCol.Peek(), a.sq.textCol.Peek(), a.sq.svcCol.Peek(), a.sq.intentCol.Peek(), a.sq.typeCol.Peek(), a.sq.langCol.Peek())
	}
	if !tt.HasText("列映射") || !tt.HasText("开始生成") || !tt.HasText("uid 列（拼接上下文）") || !tt.HasText("text 列（必填）") {
		t.Fatalf("page after import missing controls/labels: %v", tt.Texts())
	}
	// The preview table appears immediately after mappings match, before any
	// run is requested, with canonical context and pending result placeholders.
	if !tt.HasText("输入上下文") || !tt.HasText("stand_query") || !tt.HasText("待生成") || !tt.HasText("用户:Öffne das Fenster") || !tt.HasText("open_weather") {
		t.Fatalf("live preview missing after import: %v", tt.Texts())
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
	if len(rows) != 1 || rows[0].UID != "u1" || rows[0].Text != "Hallo" || rows[0].Service != "musicX" || rows[0].Intent != "play" || rows[0].Type != "simple" || rows[0].Lang != "de-DE" {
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
	if !tt.HasText("用户:Hallo") || !tt.HasText("待生成") {
		t.Fatalf("new table should show a fresh pending preview: %v", tt.Texts())
	}
	if tt.HasText("尚未生成") {
		t.Fatalf("new table preview should be live instead of empty: %v", tt.Texts())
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

func TestStandQueryStartupSkipsConvertSessionRestore(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	src := filepath.Join(dir, "convert-src.csv")
	if err := os.WriteFile(src, []byte("a,b\n1,2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := saveUserRule(store.ConvertTool, "my-conv-rule", "我的转换规则", []converter.Rule{{ID: "r1", Source: "a", Target: "A", Transform: "none"}}); err != nil {
		t.Fatal(err)
	}
	if err := saveSession(store.ConvertTool, sessionState{Sources: []string{src}, Tab: 1, Merge: "append", RuleID: "my-conv-rule"}); err != nil {
		t.Fatal(err)
	}
	if err := saveSettings(100, "system", store.StandQueryTool); err != nil {
		t.Fatal(err)
	}
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	for range 10 {
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
	}
	if a.tool.Peek() != store.StandQueryTool {
		t.Fatalf("active tool = %q, want stand_query", a.tool.Peek())
	}
	// The hidden table-convert session must not be loaded or announced.
	if a.table.Peek() != nil || len(a.sourcePaths) != 0 || a.ruleID != "" {
		t.Fatalf("convert session loaded during stand_query startup: table=%v paths=%v rule=%q", a.table.Peek(), a.sourcePaths, a.ruleID)
	}
	for _, banned := range []string{"已导入", "已应用规则"} {
		if tt.HasText(banned) {
			t.Fatalf("stand_query startup showed table-convert message %q: %v", banned, tt.Texts())
		}
	}
	// Closing before ever opening table-convert must not overwrite its saved session.
	a.saveSessionNow()
	stored := loadSession(store.ConvertTool)
	if len(stored.Sources) != 1 || stored.Sources[0] != src || stored.RuleID != "my-conv-rule" || stored.Tab != 1 || stored.Merge != "append" {
		t.Fatalf("stored convert session was overwritten: %+v", stored)
	}
	// Switching to table-convert restores the original source/rule/tab once.
	a.setTool(store.ConvertTool)
	if a.tool.Peek() != store.ConvertTool {
		t.Fatalf("tool after switch = %q, want table-convert", a.tool.Peek())
	}
	for range 100 {
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		if len(a.currentTable().Rows) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	got := a.currentTable()
	if len(got.Rows) != 1 || len(got.Fields) != 2 {
		t.Fatalf("table-convert session not restored on switch: %+v", got)
	}
	if a.ruleID != "my-conv-rule" || a.ruleName != "我的转换规则" {
		t.Fatalf("rule not restored: %q %q", a.ruleID, a.ruleName)
	}
	if a.tab.Peek() != 1 {
		t.Fatalf("restored tab = %d, want 1", a.tab.Peek())
	}
	if len(a.sourcePaths) != 1 || a.sourcePaths[0] != src {
		t.Fatalf("restored sources = %v", a.sourcePaths)
	}
}

func TestStandQueryLivePreviewMappingAndTooltip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	a.setTool(store.StandQueryTool)
	tt.Frame()
	src := writeTempCSV(t, dir, "mapped-preview.csv",
		"编号,话语,服务,意图,类型,语种\n"+
			"u1,Öffne das Fenster,carControl,open_window,simple,de\n"+
			"u1,Das linke,carControl,open_window,simple,de\n")
	tbl, err := converter.Load(src)
	if err != nil {
		t.Fatal(err)
	}
	a.sqApplyTable(tbl)
	tt.Frame()
	// Required text mapping is missing: show a clear prompt, not a blank/crash.
	if !tt.HasText("请先完成必需列映射：text、service、intent") || !tt.HasText("缺少：text") {
		t.Fatalf("missing-mapping prompt absent: %v", tt.Texts())
	}
	// Mapping signals drive the live preview without a run or an explicit refresh.
	a.sq.uidCol.Set("编号")
	a.sq.textCol.Set("话语")
	a.sq.svcCol.Set("服务")
	a.sq.intentCol.Set("意图")
	a.sq.typeCol.Set("类型")
	a.sq.langCol.Set("语种")
	tt.Frame()
	want1 := "用户:Öffne das Fenster"
	want2 := "用户:Öffne das Fenster\n系统:\n用户:Das linke"
	if len(a.sq.previewRows) != 2 || a.sq.previewRows[0].Context != want1 || a.sq.previewRows[1].Context != want2 {
		t.Fatalf("preview contexts = %+v", a.sq.previewRows)
	}
	if !tt.HasText(want2) {
		t.Fatalf("canonical multiline context not rendered: %v", tt.Texts())
	}
	for _, want := range []string{"输入上下文", "uid", "text", "service", "intent", "type", "lang", "stand_query", "status", "issues", "carControl", "open_window", "simple", "de", "待生成"} {
		if !tt.HasText(want) {
			t.Errorf("preview lacks %q", want)
		}
	}
	// Result table column order: # | uid | text | 输入上下文 | lang | service | intent | type | stand_query | type（结果） | status | issues
	wantCols := []string{"#", "uid", "text", "输入上下文", "lang", "service", "intent", "type", "stand_query", "type（结果）", "status", "issues"}
	cols := sqPreviewColumns()
	if len(cols) != len(wantCols) {
		t.Fatalf("preview columns = %d, want %d", len(cols), len(wantCols))
	}
	for i, want := range wantCols {
		if cols[i].Title != want {
			t.Fatalf("preview column %d = %q, want %q", i, cols[i].Title, want)
		}
	}
	for _, text := range tt.Texts() {
		if strings.Contains(text, " / 系统") || strings.Contains(text, " / 用户") {
			t.Fatalf("context was flattened with slash: %q", text)
		}
	}
	// Hovering shows the complete multiline context in the tooltip as well.
	if err := tt.Hover(want2); err != nil {
		t.Fatalf("hover context cell: %v", err)
	}
	tt.Advance(700 * time.Millisecond)
	count := 0
	for _, text := range tt.Texts() {
		if text == want2 {
			count++
		}
	}
	if count < 2 {
		t.Fatalf("tooltip did not show full multiline context (count=%d): %v", count, tt.Texts())
	}
}

func TestStandQueryIncrementalResultsKeepScroll(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	a.setTool(store.StandQueryTool)
	tt.Frame()
	var b strings.Builder
	b.WriteString("uid,text,service,intent,type,lang\n")
	for i := range 60 {
		fmt.Fprintf(&b, "u%d,Text %d,carControl,open_window,simple,de\n", i, i)
	}
	tbl, err := converter.Load(writeTempCSV(t, dir, "many.csv", b.String()))
	if err != nil {
		t.Fatal(err)
	}
	a.sqApplyTable(tbl)
	tt.Frame()
	table := a.sq.previewTable
	if table == nil || len(a.sq.previewRows) != 60 {
		t.Fatalf("preview not built: table=%v rows=%d", table != nil, len(a.sq.previewRows))
	}
	table.Rows.ScrollBy(600)
	tt.Frame()
	first, _ := table.Rows.Visible()
	if first == 0 {
		t.Fatalf("table did not scroll: visible=%d", first)
	}
	a.sq.resultData = make([]standquery.Result, 60)
	a.sq.syncRowResults()
	tt.Frame()
	// A row above the viewport changes: the table must not rebuild or jump.
	a.sqOnResult(0, standquery.Result{StandQuery: "顶部结果", Type: "simple", Status: standquery.StatusOK}, 1, 60)
	tt.Frame()
	if a.sq.previewTable != table {
		t.Fatal("preview table was rebuilt on a row result update")
	}
	if got, _ := table.Rows.Visible(); got != first {
		t.Fatalf("scroll jumped after offscreen row update: first %d -> %d", first, got)
	}
	// A visible row changes in place.
	a.sqOnResult(first, standquery.Result{StandQuery: "当前可见结果", Type: "simple", Status: standquery.StatusOK}, 2, 60)
	tt.Frame()
	if a.sq.previewTable != table {
		t.Fatal("preview table was rebuilt on a visible row update")
	}
	if got, _ := table.Rows.Visible(); got != first {
		t.Fatalf("scroll jumped after visible row update: first %d -> %d", first, got)
	}
	if !tt.HasText("当前可见结果") {
		t.Fatalf("visible row result not shown: %v", tt.Texts())
	}
	// Publishing a full snapshot also updates rows in place.
	a.sq.resultData[first] = standquery.Result{StandQuery: "快照结果", Type: "simple", Status: standquery.StatusOK}
	a.sqPublishResults()
	tt.Frame()
	if a.sq.previewTable != table || !tt.HasText("快照结果") {
		t.Fatalf("snapshot update rebuilt table or missed row: tableSame=%v texts=%v", a.sq.previewTable == table, tt.Texts())
	}
	if got, _ := table.Rows.Visible(); got != first {
		t.Fatalf("scroll jumped after snapshot publish: first %d -> %d", first, got)
	}
}

func TestStandQueryIgnoreEntitySettingOnly(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	a.setTool(store.StandQueryTool)
	tt.Frame()
	tbl, err := converter.Load(writeTempCSV(t, dir, "row.csv", "uid,text,service,intent\nu1,Hallo,musicX,play\n"))
	if err != nil {
		t.Fatal(err)
	}
	a.sqApplyTable(tbl)
	tt.Frame()
	// The page mapping row no longer carries the ignore-entity checkbox.
	if tt.HasText("允许槽值不在原文（忽略实体检查）") {
		t.Fatalf("mapping row still shows the ignore-entity checkbox: %v", tt.Texts())
	}
	if _, ok := tt.Find("允许槽值不在原文（忽略实体检查）"); ok {
		t.Fatal("ignore-entity checkbox should be removed from the mapping row")
	}
	if a.sq.ignoreEntity.Peek() {
		t.Fatal("ignore entity should default to false")
	}
	// The tool settings dialog keeps the default setting and saving it works.
	if err := tt.Click("工具设置"); err != nil {
		t.Fatalf("open settings: %v", err)
	}
	tt.Frame()
	if !tt.HasText("默认允许槽值不在原文（可被行级覆盖）") {
		t.Fatalf("settings lacks ignore-entity checkbox: %v", tt.Texts())
	}
	if err := tt.Click("默认允许槽值不在原文（可被行级覆盖）"); err != nil {
		t.Fatalf("toggle ignore-entity setting: %v", err)
	}
	tt.Frame()
	if !a.sq.ignoreEntity.Peek() {
		t.Fatal("clicking the settings checkbox did not toggle ignoreEntity")
	}
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	tt.Frame()
	cfg, err := standquery.LoadConfig(filepath.Join(dir, "tools", store.StandQueryTool))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.IgnoreEntity {
		t.Fatalf("saved config ignore_entity = false: %+v", cfg)
	}
	if !a.sq.gatherConfig().IgnoreEntity {
		t.Fatal("gatherConfig should read the tool-setting ignoreEntity value")
	}
}

func TestStandQueryLangValueMappingAndMappingRow(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	a.setTool(store.StandQueryTool)
	tt.Frame()
	src := writeTempCSV(t, dir, "custom-lang.csv",
		"text,service,intent,type,自定义参数\n"+
			"Öffne das Fenster,carControl,open_window,simple,&language=de_DE&accent=mandarin\n"+
			"Open the window,carControl,open_window,simple,&language=en_us\n"+
			"Hallo,musicX,play,simple,&language=custom_lang\n"+
			"Hallo,musicX,play,simple,my_raw\n")
	tbl, err := converter.Load(src)
	if err != nil {
		t.Fatal(err)
	}
	a.sqApplyTable(tbl)
	tt.Frame()
	// Auto-match never selects type; it stays unmapped for the user to pick.
	if a.sq.typeCol.Peek() != "" {
		t.Fatalf("auto-matched type column = %q, want empty", a.sq.typeCol.Peek())
	}
	if !tt.HasText("（未映射）") {
		t.Fatalf("type select should show （未映射）: %v", tt.Texts())
	}
	// Mapping row order: lang comes before uid, and type remains selectable.
	langLabel, ok := tt.Find("lang 列（可选）")
	if !ok {
		t.Fatalf("lang mapping label missing: %v", tt.Texts())
	}
	uidLabel, ok := tt.Find("uid 列（拼接上下文）")
	if !ok {
		t.Fatalf("uid mapping label missing: %v", tt.Texts())
	}
	if langLabel.Center().X >= uidLabel.Center().X {
		t.Fatalf("lang column should be left of uid: lang=%+v uid=%+v", langLabel, uidLabel)
	}

	// Map the custom params column to lang and set user-defined value pairs.
	a.sq.textCol.Set("text")
	a.sq.svcCol.Set("service")
	a.sq.intentCol.Set("intent")
	a.sq.langCol.Set("自定义参数")
	a.sq.langMapText.Set("custom_lang=德语\nmy_raw=ja-JP")
	tt.Frame()

	rows, err := a.sqBuildRows()
	if err != nil {
		t.Fatal(err)
	}
	wantLangs := []string{"de-DE", "en-US", "de-DE", "ja-JP"}
	for i, want := range wantLangs {
		if rows[i].Lang != want {
			t.Fatalf("row %d lang = %q, want %q (rows=%+v)", i, rows[i].Lang, want, rows)
		}
	}
	if len(a.sq.previewRows) != len(rows) {
		t.Fatalf("preview rows = %d, want %d", len(a.sq.previewRows), len(rows))
	}
	for i, want := range wantLangs {
		if a.sq.previewRows[i].Lang != want {
			t.Fatalf("preview row %d lang = %q, want %q", i, a.sq.previewRows[i].Lang, want)
		}
	}
	// The value map persists through settings save and reloads into the textarea.
	if err := tt.Click("工具设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("lang 列值映射") {
		t.Fatalf("settings lacks lang value map editor: %v", tt.Texts())
	}
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	cfg, err := standquery.LoadConfig(filepath.Join(dir, "tools", store.StandQueryTool))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LangValueMap["custom_lang"] != "de-DE" || cfg.LangValueMap["my_raw"] != "ja-JP" {
		t.Fatalf("persisted lang value map = %v", cfg.LangValueMap)
	}
	a2 := New()
	tt2 := ui.NewTester(a2.View, 1400, 900)
	tt2.Frame()
	a2.setTool(store.StandQueryTool)
	waitFor(t, tt2, func() bool { return a2.sq.inited && !a2.busy.Peek() })
	if got := a2.sq.langMapText.Peek(); !strings.Contains(got, "custom_lang=de-DE") || !strings.Contains(got, "my_raw=ja-JP") {
		t.Fatalf("restored lang map text = %q", got)
	}
}

func TestStandQueryGeneratingStatus(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": `{"type":"simple","stand_query":"打开车窗"}`}}},
		})
	}))
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
		srv.Close()
	}()
	src := writeTempCSV(t, dir, "slow.csv", "uid,text,service,intent,type,lang\nu1,Öffne das Fenster,carControl,open_window,simple,de\n")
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
	waitFor(t, tt, func() bool {
		return len(a.sq.rowResults) == 1 && a.sq.rowResults[0].Get().Status == standquery.StatusGenerating
	})
	tt.Frame()
	if !tt.HasText("生成中") {
		t.Fatalf("in-flight row should show 生成中: %v", tt.Texts())
	}
	if tt.HasText("待生成") {
		t.Fatalf("in-flight row should not show 待生成: %v", tt.Texts())
	}
	close(release)
	waitFor(t, tt, func() bool {
		return !a.sq.running.Peek() && a.sq.progress.Peek().Done == 1
	})
	tt.Frame()
	rows := a.sq.resultsRows()
	if rows[0].Status != standquery.StatusOK || rows[0].StandQuery != "打开车窗" {
		t.Fatalf("completed row = %+v", rows[0])
	}
	if tt.HasText("生成中") {
		t.Fatalf("generating status remained after completion: %v", tt.Texts())
	}
	if !tt.HasText("成功") {
		t.Fatalf("completed row should show 成功: %v", tt.Texts())
	}
}

func TestStandQuerySingleExportEntry(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	a.setTool(store.StandQueryTool)
	tt.Frame()
	tbl, err := converter.Load(writeTempCSV(t, dir, "export.csv", "uid,text,service,intent\nu1,Hallo,musicX,play\n"))
	if err != nil {
		t.Fatal(err)
	}
	a.sqApplyTable(tbl)
	tt.Frame()
	counts := map[string]int{}
	for _, text := range tt.Texts() {
		if text == "导出结果" || text == "导出" {
			counts[text]++
		}
	}
	if counts["导出结果"] != 1 || counts["导出"] != 1 {
		t.Fatalf("export entries = %v, want one title-bar export entry (label 导出结果 / text 导出): %v", counts, tt.Texts())
	}
	// The remaining title-bar entry routes to sqChooseExport: with no results
	// it reports the same error instead of opening a save dialog.
	if err := tt.Click("导出结果"); err != nil {
		t.Fatalf("click title export: %v", err)
	}
	tt.Frame()
	if !tt.HasText("请先生成 stand_query") {
		t.Fatalf("title export did not call sqChooseExport: %v", tt.Texts())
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
