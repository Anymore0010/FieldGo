package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Anymore0010/FieldGo/internal/converter"
	"github.com/Anymore0010/FieldGo/internal/store"
)

func clickTab(t *testing.T, tt *ui.Tester, a *App, idx int) {
	t.Helper()
	name := "页签源表"
	if idx == 1 {
		name = "页签新表"
	}
	if err := tt.Click(name); err != nil {
		t.Fatalf("click %s: %v", name, err)
	}
	tt.Frame()
}

func loadTestSample(a *App) {
	t, err := converter.NewCustomerSample()
	if err == nil {
		a.applyTable(t, converter.CustomerSampleRules())
	}
}

func TestRuleMenuAndSettings(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 800)
	tt.Frame()

	if err := tt.Click("规则"); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	for _, want := range []string{"✓ 全链路表格转换", "保存当前规则", "另存为新规则…", "导出当前规则…", "导入规则…", "客户订单示例", "恢复默认规则"} {
		found := false
		for _, got := range menu {
			if got == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("rule menu %q lacks %q", menu, want)
		}
	}
	tt.CloseMenu()

	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("外观") || !tt.HasText("跟随系统") || !tt.HasText("深色") {
		t.Fatalf("settings texts: %v", tt.Texts())
	}
	a.settingsPage.Set(0)
	tt.Frame()
	if !tt.HasText("界面缩放（50 – 200）") {
		t.Fatalf("interface page missing: %v", tt.Texts())
	}
	for _, label := range []string{"50%", "75%", "100%", "125%", "150%", "200%"} {
		if !tt.HasText(label) {
			t.Fatalf("zoom preset %s missing", label)
		}
	}
	if tt.HasText("可输入任意值") {
		t.Fatalf("old zoom input hint should be removed")
		t.Fatalf("interface page missing: %v", tt.Texts())
	}
	if err := tt.Click("125%"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.zoomPercent.Peek(); got != 125 {
		t.Fatalf("zoom = %v, want 125", got)
	}
	a.settingsPage.Set(0)
	tt.Frame()
	if err := tt.Click("深色"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.appearance.Peek(); got != 2 {
		t.Fatalf("appearance = %v, want dark", got)
	}
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("新增列"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	rules := a.snapshotRules()
	last := rules[len(rules)-1]
	if last.Source != "" || last.Target != "新字段" || last.Transform != converter.TransformConstant {
		t.Fatalf("new empty column = %+v", last)
	}
	if !tt.HasText("新表字段") || !tt.HasText("新字段") {
		t.Fatalf("new table fields panel missing: %v", tt.Texts())
	}
}

func TestTitlebarFitsNarrow(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	for _, w := range []int{700, 500, 360} {
		tt := ui.NewTester(a.View, float32(w), 700)
		tt.Frame()
		for _, name := range []string{"打开源表", "导出新表", "设置", "帮助", "最小化", "最大化", "关闭"} {
			r, ok := tt.Find(name)
			if !ok {
				t.Fatalf("%d: %s missing", w, name)
			}
			if r.X < -1 || r.X+r.W > float32(w)+1 {
				t.Errorf("%d: %s at %v exceeds width", w, name, r)
			}
		}
	}
}

func TestSettingsFitsNarrow(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	tt := ui.NewTester(a.View, 360, 500)
	tt.Frame()
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, name := range []string{"外观", "数据目录", "关于", "完成"} {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("%s missing", name)
		}
		if r.X < -1 || r.X+r.W > 361 || r.Y < -1 || r.Y+r.H > 501 {
			t.Errorf("%s at %v exceeds viewport", name, r)
		}
	}
	if _, ok := tt.Find("界面"); ok {
		t.Fatal("界面 should be merged into 外观")
	}
	if !tt.HasText("界面缩放（50 – 200）") {
		t.Fatal("zoom controls should live on the 外观 page")
	}
}

func TestPreviewHeaderAdaptsToSidePane(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1800, 800)
	tt.Frame()
	clickTab(t, tt, a, 1)
	tt.Advance(600_000_000)
	if !tt.HasText("数据行") {
		t.Fatal("wide preview should show stat tiles")
	}
	tt.Resize(700, 700)
	tt.Frame()
	tt.Advance(600_000_000)
	if tt.HasText("数据行") {
		t.Fatal("narrow preview should hide stat tiles")
	}
	r, ok := tt.Find("新表预览")
	if !ok || r.X < -1 || r.X+r.W > 701 {
		t.Fatalf("preview header out of bounds after tab scroll: %v %v", r, ok)
	}
	nf, ok := tt.Find("新表字段")
	if !ok || nf.X < -1 || nf.X+nf.W > 701 {
		t.Fatalf("new fields header out of bounds after tab scroll: %v %v", nf, ok)
	}
}

func TestMultilineTargetSurvivesView(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	target := "会话uid\n(同一组会话uid相同)"
	a.setRules([]converter.Rule{{
		ID: "x1", Source: "订单号", Target: target, Transform: converter.TransformNone,
	}})
	a.refresh()
	tt := ui.NewTester(a.View, 1800, 800)
	tt.Frame()
	got := a.snapshotRules()
	if len(got) != 1 || got[0].Target != target {
		t.Fatalf("target normalized: %q", got[0].Target)
	}
	headers := converter.Header(got)
	if len(headers) != 1 || headers[0] != target {
		t.Fatalf("export header normalized: %q", headers)
	}
	if !tt.HasText("转换规则类型") {
		t.Fatal("rule card did not mount")
	}
}

func TestMultilineColumnNameDialog(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 1000)
	tt.Frame()
	if err := tt.Click("多行编辑列名"); err != nil {
		t.Fatalf("open multiline editor: %v", err)
	}
	tt.Frame()
	a.columnNameValue.Set("第一行\n第二行")
	tt.Frame()
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("save multiline name: %v", err)
	}
	tt.Frame()
	if got := a.rules.Peek()[0].target.Peek(); got != "第一行\n第二行" {
		t.Fatalf("target = %q", got)
	}
	if a.columnNameOpen.Peek() {
		t.Fatal("dialog stayed open")
	}
}

func TestJSONMappingDefaultsEmptyAndShowsKeyRows(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	m := newRuleModel(a, converter.Rule{ID: "json", Transform: converter.TransformJSON, Target: "obj"}, a.currentTable().Fields)
	m.defaultForTransform(converter.TransformJSON, a.currentTable().Fields)
	if got := len(m.jsonFields.Peek()); got != 0 {
		t.Fatalf("JSON fields should default empty, got %d", got)
	}
	m.jsonFields.Set([]string{"订单号"})
	m.jsonKeys["订单号"] = "order_id"
	a.setRules([]converter.Rule{m.toConverter()})
	a.layoutChanged()
	tt := ui.NewTester(a.View, 1800, 900)
	tt.Frame()
	if !tt.HasText("新旧字段 key 映射") {
		t.Fatal("missing key mapping header")
	}
}

func TestNewTableFieldsPanelAlwaysVisible(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	for _, w := range []int{700, 360} {
		tt := ui.NewTester(a.View, float32(w), 700)
		tt.Frame()
		if !tt.HasText("新表字段") {
			t.Fatalf("%d: new table fields panel missing", w)
		}
	}
}

func TestResizeKeepsPageScroll(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	clickTab(t, tt, a, 1)
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	before := a.pageScroll.X()
	if before <= 0 {
		t.Fatalf("expected page to scroll after switching tab, got %v", before)
	}
	w1 := a.pageWidth()
	tt.Resize(1100, 800)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if w1 == a.pageWidth() {
		t.Fatalf("expected page width to change after resize")
	}
	_, _, sideW, _, _, _, _ := a.pageMetrics()
	if got := a.pageScroll.X(); got != sideW+10 {
		t.Fatalf("page scroll after resize = %v, want %v", got, sideW+10)
	}
	if got := a.tabThumb.Peek().X; got != a.vw.Peek()/2 {
		t.Fatalf("thumb after resize = %v", got)
	}
}

func TestMaximizeControlShowsRestoreState(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	if _, ok := tt.Find("最大化"); !ok {
		t.Fatal("maximize control missing")
	}
	a.maximized.Set(true)
	tt.Frame()
	if _, ok := tt.Find("还原"); !ok {
		t.Fatalf("restore control missing when maximized: %v", tt.Texts())
	}
	if _, ok := tt.Find("最大化"); ok {
		t.Fatal("maximize control still shown when maximized")
	}
}

func TestResizeKeepsMidPagePosition(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	clickTab(t, tt, a, 0)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	bar, ok := tt.Find("页签滚动条")
	if !ok {
		t.Fatal("tab scrollbar missing")
	}
	start := ui.Point{X: bar.X + 100, Y: bar.Center().Y}
	tt.Drag(start, ui.Point{X: 600, Y: start.Y})
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	_, _, oldSide, _, _, _, _ := a.pageMetrics()
	frac := a.pageScroll.X() / (oldSide + 10)
	if frac <= 0.1 || frac >= 0.95 {
		t.Fatalf("expected a mid-page position, got frac %v", frac)
	}
	tt.Resize(1100, 800)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	half := a.vw.Peek() / 2
	_, _, sideW, _, _, _, _ := a.pageMetrics()
	if got, want := a.pageScroll.X(), frac*(sideW+10); got < want-2 || got > want+2 {
		t.Fatalf("page after resize = %v, want %v", got, want)
	}
	if got, want := a.tabThumb.Peek().X, frac*half; got < want-2 || got > want+2 {
		t.Fatalf("thumb after resize = %v, want %v", got, want)
	}
	if got, want := a.pageScroll.X()/(sideW+10), a.tabThumb.Peek().X/half; got < want-0.01 || got > want+0.01 {
		t.Fatalf("page and thumb fractions differ: %v vs %v", got, want)
	}
}

func TestTabSwitchScrollsSmoothly(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	before := a.pageScroll.X()
	clickTab(t, tt, a, 0)
	if before <= 1 {
		t.Fatalf("expected the new tab at the right, got x=%v", before)
	}
	if !a.pageAnimating {
		t.Fatal("tab switch jumped instead of scrolling")
	}
	if got := a.pageScroll.X(); got >= before {
		t.Fatalf("page did not start moving: %v -> %v", before, got)
	}
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if a.pageAnimating {
		t.Fatal("scroll animation did not finish")
	}
	if got := a.pageScroll.X(); got > 2 {
		t.Fatalf("page did not reach the source tab: %v", got)
	}
}

func TestPageScrollUpdatesTabThumbAndSurvivesResize(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	_, _, sideW, _, _, _, _ := a.pageMetrics()
	frac := float32(0.4)
	a.pageScroll.ScrollTo(frac*(sideW+10), 0)
	tt.Frame()
	tt.Frame()
	half := a.vw.Peek() / 2
	if got, want := a.tabThumb.Peek().X, frac*half; got < want-2 || got > want+2 {
		t.Fatalf("manual scroll thumb = %v, want %v", got, want)
	}
	tt.Resize(1100, 800)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	_, _, newSide, _, _, _, _ := a.pageMetrics()
	newHalf := a.vw.Peek() / 2
	if got, want := a.pageScroll.X()/(newSide+10), frac; got < want-0.01 || got > want+0.01 {
		t.Fatalf("page fraction after resize = %v, want %v", got, want)
	}
	if got, want := a.tabThumb.Peek().X/newHalf, frac; got < want-0.01 || got > want+0.01 {
		t.Fatalf("thumb fraction after resize = %v, want %v", got, want)
	}
}

func TestFieldContextMenusAndRuleCardOrder(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 1000)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	count := len(a.rules.Peek())

	if err := tt.RightClick("源表字段 订单号"); err != nil {
		t.Fatalf("source context menu: %v", err)
	}
	if err := tt.ChooseMenuItem("以此字段新建列"); err != nil {
		t.Fatalf("add from source: %v", err)
	}
	tt.Frame()
	if got := len(a.rules.Peek()); got != count+1 {
		t.Fatalf("rules after source add = %d, want %d", got, count+1)
	}
	added := a.rules.Peek()[count]
	if added.source.Peek() != "订单号" {
		t.Fatalf("new rule source = %q", added.source.Peek())
	}

	target := a.rules.Peek()[0].target.Peek()
	if err := tt.RightClick("新表字段 " + target); err != nil {
		t.Fatalf("new field context menu: %v", err)
	}
	if err := tt.ChooseMenuItem("在下方添加列"); err != nil {
		t.Fatalf("insert below: %v", err)
	}
	tt.Frame()
	if got := len(a.rules.Peek()); got != count+2 {
		t.Fatalf("rules after insert = %d, want %d", got, count+2)
	}
	if got := a.rules.Peek()[1].source.Peek(); got != "" {
		t.Fatalf("inserted rule source = %q", got)
	}
	if err := tt.RightClick("新表字段 " + target); err != nil {
		t.Fatalf("new field context menu: %v", err)
	}
	if err := tt.ChooseMenuItem("在上方添加列"); err != nil {
		t.Fatalf("insert above: %v", err)
	}
	tt.Frame()
	if got := a.rules.Peek(); len(got) != count+3 || got[0].source.Peek() != "" {
		t.Fatalf("insert above placed wrong: len=%d source=%q", len(got), got[0].source.Peek())
	}

	if _, ok := tt.Find("规则图谱"); !ok {
		t.Fatal("rule graph button missing")
	}
	source, ok := tt.Find("来源列")
	if !ok {
		t.Fatal("source selector missing")
	}
	targetRect, ok := tt.Find("输出列名")
	if !ok {
		t.Fatal("target input missing")
	}
	transform, ok := tt.Find("转换规则类型")
	if !ok {
		t.Fatal("transform selector missing")
	}
	if targetRect.Y >= source.Y || source.Y >= transform.Y {
		t.Fatalf("card order target=%v source=%v transform=%v", targetRect, source, transform)
	}
}

func TestFieldClickKeepsPageStill(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 700, 700)
	tt.Frame()
	before, ok := tt.Find("源表字段")
	if !ok {
		t.Fatal("source panel missing")
	}
	if err := tt.Click("源表字段 订单号"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500_000_000)
	tt.Frame()
	after, ok := tt.Find("源表字段")
	if !ok {
		t.Fatal("source panel missing after click")
	}
	if after.X < before.X-1 || after.X > before.X+1 {
		t.Fatalf("page jumped horizontally: %.1f -> %.1f", before.X, after.X)
	}
}

func TestFirstRunShowsOpenPrompt(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	tt := ui.NewTester(a.View, 1400, 800)
	tt.Frame()
	if !tt.HasText("从一张源表开始") || !tt.HasText("打开源表") {
		t.Fatalf("first-run prompt missing: %v", tt.Texts())
	}
	if tt.HasText("源表字段") {
		t.Fatal("first-run screen should not show the converter panes")
	}
}

func TestSessionRoundTrip(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	want := sessionState{Sources: []string{`C:\a.xlsx`, `C:\b.csv`}, Tab: 1, Merge: "rows", RuleID: builtinRuleID}
	if err := saveSession(store.ConvertTool, want); err != nil {
		t.Fatal(err)
	}
	got := loadSession(store.ConvertTool)
	if len(got.Sources) != 2 || got.Sources[1] != want.Sources[1] || got.Tab != 1 || got.Merge != "rows" || got.RuleID != builtinRuleID {
		t.Fatalf("session = %+v", got)
	}
}

func TestRestoreSessionReopensSources(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	src := filepath.Join(dir, "source.csv")
	if err := os.WriteFile(src, []byte("a,b\n1,2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := saveSession(store.ConvertTool, sessionState{Sources: []string{src}, Tab: 1, Merge: "append"}); err != nil {
		t.Fatal(err)
	}
	a := New()
	tt := ui.NewTester(a.View, 1400, 800)
	for i := 0; i < 80; i++ {
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		if len(a.currentTable().Rows) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if got := a.currentTable(); len(got.Rows) != 1 || len(got.Fields) != 2 {
		t.Fatalf("restored table = %+v", got)
	}
	if a.tab.Peek() != 1 {
		t.Fatalf("restored tab = %d", a.tab.Peek())
	}
	a.saveSessionNow()
	next := loadSession(store.ConvertTool)
	if len(next.Sources) != 1 || next.Sources[0] != src || next.Tab != 1 || next.Merge != "append" {
		t.Fatalf("saved session = %+v", next)
	}
}

func TestDesktopLayouts(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	for _, size := range [][2]float32{{1728, 936}, {1229, 655}, {1152, 612}} {
		tt := ui.NewTester(a.View, size[0], size[1])
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		for _, name := range []string{"打开源表", "导出新表", "设置", "帮助", "关闭"} {
			r, ok := tt.Find(name)
			if !ok || r.X < -1 || r.X+r.W > size[0]+1 {
				t.Fatalf("%v: %s out of bounds: %v %v", size, name, r, ok)
			}
		}
		clickTab(t, tt, a, 0)
		tt.Advance(100 * 1e6)
		clickTab(t, tt, a, 1)
		tt.Advance(100 * 1e6)
		for _, name := range []string{"新表字段", "新表预览"} {
			r, ok := tt.Find(name)
			if !ok || r.X < -1 || r.X+r.W > size[0]+1 || r.Y < -1 || r.Y+r.H > size[1]+1 {
				t.Fatalf("%v: %s out of bounds: %v %v", size, name, r, ok)
			}
		}
	}
}

func TestRestoreMixedSchemaSkipsConfirm(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	aCSV := filepath.Join(dir, "a.csv")
	bCSV := filepath.Join(dir, "b.csv")
	if err := os.WriteFile(aCSV, []byte("id\n1\n2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bCSV, []byte("score\n90\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := saveSession(store.ConvertTool, sessionState{Sources: []string{aCSV, bCSV}, Tab: 0, Merge: "rows"}); err != nil {
		t.Fatal(err)
	}
	a := New()
	tt := ui.NewTester(a.View, 1400, 800)
	for i := 0; i < 80; i++ {
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		if len(a.currentTable().Fields) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	got := a.currentTable()
	if len(got.Fields) != 2 || len(got.Rows) != 2 || got.Fields[1].Name != "b.score" {
		t.Fatalf("restored mixed table = %+v", got)
	}
}

func TestDefaultsToNewTab(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if a.tab.Peek() != 1 {
		t.Fatalf("default tab = %d", a.tab.Peek())
	}
	if got := a.pageFrac.Peek(); got != 1 {
		t.Fatalf("default page fraction = %v", got)
	}
	if got, want := a.tabThumb.Peek().X, a.vw.Peek()/2; got != want {
		t.Fatalf("default thumb = %v, want %v", got, want)
	}
}

func TestMaximizeKeepsNewTabFromNarrowWindow(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 700, 700)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	clickTab(t, tt, a, 1)
	tt.Resize(1400, 900)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if a.tab.Peek() != 1 {
		t.Fatalf("tab after maximize = %d", a.tab.Peek())
	}
	if got := a.pageFrac.Peek(); got < 0.999 {
		t.Fatalf("page fraction after maximize = %v", got)
	}
	if got, want := a.tabThumb.Peek().X, a.vw.Peek()/2; got < want-1 || got > want+1 {
		t.Fatalf("thumb after maximize = %v, want %v", got, want)
	}
	_, _, sideW, _, _, _, _ := a.pageMetrics()
	if got := a.pageScroll.X(); got < sideW+8 {
		t.Fatalf("page after maximize = %v, want ~%v", got, sideW+10)
	}
}

func TestTabsFillWidth(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	left, ok := tt.Find("页签源表")
	if !ok {
		t.Fatal("源表 tab not found")
	}
	right, ok := tt.Find("页签新表")
	if !ok {
		t.Fatal("新表 tab not found")
	}
	if left.X+left.W/2 < 330 || left.X+left.W/2 > 370 || right.X+right.W/2 < 1030 || right.X+right.W/2 > 1070 {
		t.Fatalf("tab labels not centered in their halves: left=%v right=%v", left, right)
	}
	block, ok := tt.Find("页签滚动条")
	if !ok || block.W < 680 {
		t.Fatalf("tab block is not one tab wide: %v %v", block, ok)
	}
	if block.Y+block.H < 890 {
		t.Fatalf("tab block is not at the bottom: %v", block)
	}
}

func TestTabScrollbarTracksTabs(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	clickTab(t, tt, a, 0)
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	clickTab(t, tt, a, 1)
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	half := a.vw.Peek() / 2
	if half <= 0 || a.tabThumb.Peek().X != half {
		t.Fatalf("new tab thumb = %v, want %v", a.tabThumb.Peek(), half)
	}
	if a.pageScroll.X() <= 0 {
		t.Fatal("page did not scroll for the new tab")
	}
	clickTab(t, tt, a, 0)
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if a.tabThumb.Peek().X != 0 {
		t.Fatalf("source tab thumb = %v, want 0", a.tabThumb.Peek())
	}
}

func TestRuleCardFitsNarrowWindow(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 700, 900)
	tt.Frame()
	clickTab(t, tt, a, 1)
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	for _, label := range []string{"转换规则类型", "来源列", "输出列名"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%s missing", label)
		}
		if r.X < -1 || r.X+r.W > 701 {
			t.Errorf("%s at %v exceeds 700-wide card area", label, r)
		}
	}
}

func TestCollapseHidesMiddleColumns(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	if !tt.HasText("新表字段") {
		t.Fatal("middle columns should start visible")
	}
	if err := tt.Click("收起转换规则"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !a.collapsed.Peek() || a.collapseAlpha.Get() < 0.5 {
		t.Fatal("middle columns should be collapsing")
	}
	if err := tt.Click("收起转换规则"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if a.collapsed.Peek() {
		t.Fatal("middle columns should come back")
	}
	if a.collapseAlpha.Get() > 0.1 {
		t.Fatal("collapse overlay should fade out")
	}
}

func TestTabScrollbarDragsPage(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	clickTab(t, tt, a, 0)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	bar, ok := tt.Find("页签滚动条")
	if !ok {
		t.Fatal("tab scrollbar missing")
	}
	start := ui.Point{X: bar.X + 100, Y: bar.Center().Y}
	tt.Drag(start, ui.Point{X: 1050, Y: start.Y})
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if a.pageScroll.X() <= 0 {
		t.Fatal("dragging the tab scrollbar did not scroll the page")
	}
	if a.tabThumb.Peek().X < 500 {
		t.Fatalf("tab thumb did not move: %v", a.tabThumb.Peek())
	}
}

func TestTabThumbStopsBetweenTabs(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	clickTab(t, tt, a, 0)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	bar, ok := tt.Find("页签滚动条")
	if !ok {
		t.Fatal("tab scrollbar missing")
	}
	start := ui.Point{X: bar.X + 100, Y: bar.Center().Y}
	tt.Drag(start, ui.Point{X: 600, Y: start.Y})
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	half := a.vw.Peek() / 2
	if half <= 0 {
		t.Fatal("no viewport")
	}
	if got := a.tabThumb.Peek().X; got < 450 || got > 550 {
		t.Fatalf("thumb snapped to %v, want ~500", got)
	}
	if a.pageScroll.X() <= 0 {
		t.Fatal("page did not follow the off-tab thumb")
	}
	_, _, sideW, _, _, _, _ := a.pageMetrics()
	if a.pageScroll.X() >= sideW+9 {
		t.Fatalf("page snapped to the tab endpoint: %v", a.pageScroll.X())
	}
}

func TestCollapseAtNarrowSourceHeader(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 700, 900)
	tt.Frame()
	clickTab(t, tt, a, 0)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	r, ok := tt.Find("收起转换规则")
	if !ok || r.X < -1 || r.X+r.W > 701 {
		t.Fatalf("collapse control out of bounds: %v %v", r, ok)
	}
	if err := tt.Click("收起转换规则"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !a.collapsed.Peek() {
		t.Fatal("collapse should hide the middle columns at 700 DIP")
	}
}

func TestOutputTypeIsGoneAndCompareStyleShown(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	a.setRules([]converter.Rule{{
		ID: "cmp", Source: "", Target: "比较结果", Transform: converter.TransformCompare,
		Params: converter.Params{CompareExpr: "{订单号} == A-240703"},
	}})
	a.refresh()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	if tt.HasText("输出类型") {
		t.Fatal("output type control is still present")
	}
	if !tt.HasText("结果显示") {
		t.Fatal("compare result style control is missing")
	}
}

func TestExternalOpenButtonNeedsAFile(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	if _, ok := tt.Find("用系统默认程序打开源表"); ok {
		t.Fatal("external button should be hidden for the in-memory sample")
	}

	src := a.currentTable()
	tbl := &converter.Table{
		Name: src.Name, Fields: append([]converter.Field(nil), src.Fields...),
		Rows: src.Rows, Format: src.Format, Path: filepath.Join(t.TempDir(), "source.csv"),
	}
	a.applyTable(tbl, converter.DefaultRules(tbl.Fields))
	tt = ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	if _, ok := tt.Find("用系统默认程序打开源表"); !ok {
		t.Fatal("external button missing for a file-backed table")
	}
}

func TestTransformOptionsAreRegularized(t *testing.T) {
	want := []string{
		"原样输出", "固定值", "值映射", "拆分字段", "多列拼接", "模板拼接",
		"条件比较", "JSON 对象", "去首尾空白", "压缩空白", "大小写转换", "日期格式化",
	}
	if len(transformIDs) != len(want) {
		t.Fatalf("transform count = %d", len(transformIDs))
	}
	for i, id := range transformIDs {
		if got := converter.TransformLabel(converter.Transform(id)); got != want[i] {
			t.Fatalf("option %d = %q, want %q", i, got, want[i])
		}
	}
}

func TestMappingModeSwitchesSyncBothWays(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)

	m := newRuleModel(a, converter.Rule{ID: "m", Transform: converter.TransformMap, Target: "m"}, a.currentTable().Fields)
	m.mapMode.Set("rows")
	m.mapRows.Set([]*mapRow{{seq: 1, old: ui.NewSignal("A"), new: ui.NewSignal("1")}})
	m.mapMode.Set("text")
	a.mapModeChanged(m)
	if got := m.mapping.Get(); got != "A=1" {
		t.Fatalf("rows->text = %q", got)
	}
	m.mapping.Set("A=2")
	m.mapMode.Set("rows")
	a.mapModeChanged(m)
	rows := m.mapRows.Peek()
	if len(rows) != 1 || rows[0].old.Get() != "A" || rows[0].new.Get() != "2" {
		t.Fatalf("text->rows did not parse edits: %#v", rows)
	}

	j := newRuleModel(a, converter.Rule{ID: "j", Transform: converter.TransformJSON, Target: "j"}, a.currentTable().Fields)
	j.jsonFields.Set([]string{"订单号"})
	j.jsonKeys["订单号"] = "order_id"
	j.jsonMode.Set("text")
	a.jsonModeChanged(j)
	if got := j.jsonKeyText.Get(); got != "订单号=order_id" {
		t.Fatalf("json rows->text = %q", got)
	}
	j.jsonKeyText.Set("订单号=order\n状态=status")
	j.jsonMode.Set("rows")
	a.jsonModeChanged(j)
	if got := j.jsonFields.Peek(); len(got) != 2 || got[0] != "订单号" || got[1] != "状态" {
		t.Fatalf("json text->rows fields = %#v", got)
	}
	if j.jsonKeys["订单号"] != "order" {
		t.Fatalf("json text->rows key = %q", j.jsonKeys["订单号"])
	}
}

func TestTitlebarToolSwitcher(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 800)
	tt.Frame()
	if !tt.HasText("FieldGo") || !tt.HasText("表格转换") {
		t.Fatalf("tool title missing in titlebar")
	}
	if err := tt.Click("切换工具"); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	want := map[string]bool{"✓ 表格转换": false, "更多批处理工具（即将加入）": false}
	for _, got := range menu {
		if _, ok := want[got]; ok {
			want[got] = true
		}
	}
	for label, found := range want {
		if !found {
			t.Errorf("tool menu %v lacks %q", menu, label)
		}
	}
	tt.CloseMenu()

	tt.Resize(700, 700)
	tt.Frame()
	if !tt.HasText("表格转换") {
		t.Fatalf("tool title should remain visible at 700")
	}
}

func TestDeleteUserRule(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	id := newUserRuleID()
	if err := saveUserRule(store.ConvertTool, id, "待删除规则", []converter.Rule{testRule()}); err != nil {
		t.Fatal(err)
	}
	a := New()
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	a.ready = true
	if !a.selectStoredRule(id) {
		t.Fatal("select saved rule")
	}
	a.rulesDirty = false
	a.setRules(a.savedRules)
	tt.Frame()
	a.RequestDeleteCurrentRule()
	tt.Frame()
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("confirm delete: %v", err)
	}
	tt.Frame()
	path, err := ruleFilePath(store.ConvertTool, id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("rule file still exists: %v", err)
	}
	if !a.ruleBuiltin || a.ruleName != builtinRuleName {
		t.Fatalf("active rule after delete = %q builtin=%v", a.ruleName, a.ruleBuiltin)
	}
}

func TestHelpMenuLinksDocs(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 900)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("帮助"); err != nil {
		t.Fatalf("open help menu: %v", err)
	}
	menu := tt.Menu()
	found := false
	for _, item := range menu {
		if item == "使用文档" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("help menu lacks 使用文档: %v", menu)
	}
	tt.CloseMenu()
	if !strings.Contains(docsURL, "xfchat.iflytek.com/docx/") {
		t.Fatalf("docsURL = %q", docsURL)
	}
	a.aboutOpen.Set(true)
	tt.Frame()
	if _, ok := tt.Find("使用文档"); !ok {
		t.Fatal("about dialog lacks the 使用文档 button")
	}
}

func TestSettingsDataPage(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 800)
	tt.Frame()
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	a.settingsPage.Set(1)
	tt.Frame()
	for _, want := range []string{"数据目录", "工具数据", "tools/table-convert/", "workspace.json", "projects/", "rules/", "runs/", "打开工具目录", "app.json"} {
		if !tt.HasText(want) {
			t.Errorf("data page lacks %q", want)
		}
	}
	for _, gone := range []string{"数据说明", "打开数据目录", "打开规则文件夹"} {
		if tt.HasText(gone) {
			t.Errorf("old data action %q should be gone", gone)
		}
	}
	if _, ok := tt.Find("打开工具目录"); !ok {
		t.Fatal("tool directory button missing")
	}
}

func TestSaveAndRenameUserRule(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 800)
	tt.Frame()
	a.SaveRulesAs()
	tt.Frame()
	if !tt.HasText("把当前转换规则保存为用户规则") {
		t.Fatalf("save-as dialog missing: %v", tt.Texts())
	}
	a.ruleNameValue.Set("测试规则")
	tt.Frame()
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.ruleName != "测试规则" || a.ruleBuiltin {
		t.Fatalf("active rule = %q builtin=%v", a.ruleName, a.ruleBuiltin)
	}
	list := listUserRules(store.ConvertTool)
	if len(list) != 1 || list[0].Name != "测试规则" {
		t.Fatalf("library = %+v", list)
	}
	if err := tt.Click("规则"); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range tt.Menu() {
		if item == "✓ 测试规则" {
			found = true
		}
	}
	if !found {
		t.Fatalf("rule menu lacks saved user rule: %v", tt.Menu())
	}
	tt.CloseMenu()
	a.RenameCurrentRule()
	tt.Frame()
	a.ruleNameValue.Set("重命名规则")
	tt.Frame()
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	list = listUserRules(store.ConvertTool)
	if len(list) != 1 || list[0].Name != "重命名规则" || a.ruleName != "重命名规则" {
		t.Fatalf("renamed library = %+v active=%q", list, a.ruleName)
	}
}

func TestRuleGraphInteraction(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 1000)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("规则图谱"); err != nil {
		t.Fatalf("open graph: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()

	if err := tt.Click("图谱源字段 订单号"); err != nil {
		t.Fatalf("select graph node: %v", err)
	}
	tt.Frame()
	if got := a.graphSel.Peek(); got != "L:订单号" {
		t.Fatalf("selection = %q", got)
	}
	if a.graphFlow == nil {
		t.Fatal("flow animation did not start")
	}

	if err := tt.Hover("值预览 订单号"); err != nil {
		t.Fatalf("hover preview: %v", err)
	}
	tt.Frame()
	if got := a.graphSourcePreview("订单号"); got != "A-240703" {
		t.Fatalf("source preview = %q", got)
	}
	if got := a.graphOutputPreview(0); got != "A-240703" {
		t.Fatalf("output preview = %q", got)
	}
	for i, r := range a.snapshotRules() {
		if r.Transform != converter.TransformJSON {
			continue
		}
		got := a.graphOutputPreview(i)
		if !strings.Contains(got, "\n") || !strings.Contains(got, `"订单号"`) {
			t.Fatalf("JSON preview is not formatted: %q", got)
		}
	}

	off := a.graphOffset("L:订单号")
	node, ok := tt.Find("图谱源字段 订单号")
	if !ok {
		t.Fatal("source node missing")
	}
	tt.Drag(node.Center(), ui.Point{X: node.Center().X, Y: node.Center().Y + 50})
	tt.Frame()
	if off.Peek().Y == 0 {
		t.Fatal("node drag did not move its offset")
	}
	if err := tt.Click("恢复默认布局"); err != nil {
		t.Fatalf("reset layout: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if got := off.Peek().Y; got != 0 {
		t.Fatalf("layout not restored: %v", got)
	}

	blank, ok := tt.Find("规则图谱空白")
	if !ok {
		t.Fatal("graph background missing")
	}
	tt.ClickAt(ui.Point{X: blank.Center().X, Y: blank.Y + 10})
	tt.Frame()
	if a.graphSel.Peek() != "" || a.graphFlow != nil {
		t.Fatalf("selection/flow not cleared: %q", a.graphSel.Peek())
	}
}

func TestRuleGraphFlip(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 1000)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("规则图谱"); err != nil {
		t.Fatalf("open graph: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if !a.ruleGraph.Peek() {
		t.Fatal("graph mode did not turn on")
	}
	if _, ok := tt.Find("图谱源字段 订单号"); !ok {
		t.Fatalf("graph source node missing: %v", tt.Texts())
	}
	if _, ok := tt.Find("图谱输出列 订单号"); !ok {
		t.Fatal("graph output node missing")
	}
	a1, _ := tt.Find("图谱源字段 订单号")
	a2, _ := tt.Find("图谱源字段 客户姓名")
	a3, _ := tt.Find("图谱源字段 联系电话")
	if !(a1.Y < a2.Y && a2.Y < a3.Y) {
		t.Fatalf("source nodes are not in column order: %v %v %v", a1, a2, a3)
	}
	b1, _ := tt.Find("图谱输出列 订单号")
	b2, _ := tt.Find("图谱输出列 客户姓名")
	b3, _ := tt.Find("图谱输出列 手机号")
	if !(b1.Y < b2.Y && b2.Y < b3.Y) {
		t.Fatalf("output nodes are not in column order: %v %v %v", b1, b2, b3)
	}
	if err := tt.Click("规则图谱"); err != nil {
		t.Fatalf("close graph: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if a.ruleGraph.Peek() {
		t.Fatal("graph mode did not turn off")
	}
	if _, ok := tt.Find("拖动第 1 条规则"); !ok {
		t.Fatal("rule cards did not return")
	}
}

func TestRuleGraphRefreshesAfterRulesChange(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 1000)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	// Build the graph body once so the stale case has something to go stale.
	for _, want := range []bool{true, false} {
		if err := tt.Click("规则图谱"); err != nil {
			t.Fatalf("toggle graph: %v", err)
		}
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		if got := a.ruleGraph.Peek(); got != want {
			t.Fatalf("graph mode = %v, want %v", got, want)
		}
	}
	// Swap in another rule set while the graph is hidden, exactly what the
	// rules menu does when a different example is picked.
	src := a.currentTable()
	tbl := &converter.Table{
		Name: src.Name, Fields: append([]converter.Field(nil), src.Fields...),
		Rows: src.Rows, Format: src.Format, Path: src.Path,
	}
	a.applyTable(tbl, []converter.Rule{
		{Source: "订单号", Target: "新目标甲", Transform: converter.TransformNone},
		{Source: "客户姓名", Target: "新目标乙", Transform: converter.TransformNone},
	})
	tt.Frame()

	if err := tt.Click("规则图谱"); err != nil {
		t.Fatalf("reopen graph: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.Find("图谱输出列 新目标甲"); !ok {
		t.Fatalf("graph did not pick up the new rules: %v", tt.Texts())
	}
	if _, ok := tt.Find("图谱输出列 新目标乙"); !ok {
		t.Fatalf("graph is missing the second new rule: %v", tt.Texts())
	}
	if _, ok := tt.Find("图谱输出列 订单号"); ok {
		t.Fatal("graph still shows the previous rule set")
	}
}

func TestDragRuleReorder(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 1000)
	tt.Frame()
	models := a.rules.Peek()
	if len(models) < 3 {
		t.Fatalf("rules = %d", len(models))
	}
	firstID, thirdID := models[0].id, models[2].id
	src, ok := tt.Find("拖动第 3 条规则")
	if !ok {
		t.Fatalf("third rule grip missing: %v", tt.Texts())
	}
	dst, ok := tt.Find("拖动第 1 条规则")
	if !ok {
		t.Fatal("first rule grip missing")
	}
	tt.Drag(src.Center(), dst.Center())
	tt.Frame()
	if got := a.rules.Peek(); got[0].id != thirdID || got[1].id != firstID {
		t.Fatalf("order = %v, %v", got[0].id, got[1].id)
	}
	if a.rules.Peek()[0].pos != 0 || a.snapshotRules()[0].ID != thirdID {
		t.Fatalf("reindex after drag failed: %+v", a.snapshotRules()[0])
	}
	lab1, ok1 := tt.Find("拖动第 1 条规则")
	lab3, ok3 := tt.Find("拖动第 3 条规则")
	if !ok1 || !ok3 || lab1.Y > lab3.Y {
		t.Fatalf("mounted grip labels are stale: 1 at %v, 3 at %v", lab1, lab3)
	}
	num1, ok1 := tt.Find("01")
	num3, ok3 := tt.Find("03")
	if !ok1 || !ok3 || num1.Y > num3.Y {
		t.Fatalf("mounted rule numbers are stale: 01 at %v, 03 at %v", num1, num3)
	}
}

func TestJSONFieldSelectionOrder(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	m := a.rules.Peek()[len(a.rules.Peek())-1]
	if m.transform.Peek() != "json" {
		t.Fatalf("last rule is not json: %s", m.transform.Peek())
	}
	m.jsonFields.Set(nil)
	m.jsonKeys = map[string]string{}
	tt := ui.NewTester(a.View, 1400, 1800)
	tt.Frame()
	if err := tt.Click("组合列"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"客户姓名", "订单号"} {
		if err := tt.Click(name); err != nil {
			t.Fatalf("choose %q: %v", name, err)
		}
		tt.Frame()
	}
	if got := m.jsonFields.Peek(); len(got) != 2 || got[0] != "客户姓名" || got[1] != "订单号" {
		t.Fatalf("selection order = %v", got)
	}
	if got := m.toConverter().Params.JSONFields; len(got) != 2 || got[0] != "客户姓名" {
		t.Fatalf("saved field order = %v", got)
	}
	path := filepath.Join(t.TempDir(), "json-order.json")
	if err := converter.SaveRuleSet(path, "json-order", a.snapshotRules()); err != nil {
		t.Fatal(err)
	}
	saved, err := converter.LoadRuleSet(path)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range saved.Rules {
		if r.ID != m.id {
			continue
		}
		found = true
		if !equalStrings(r.Params.JSONFields, m.jsonFields.Peek()) {
			t.Fatalf("reloaded field order = %v", r.Params.JSONFields)
		}
	}
	if !found {
		t.Fatal("JSON rule missing after reload")
	}
}

func TestDragJSONFieldReorder(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	m := a.rules.Peek()[len(a.rules.Peek())-1]
	before := append([]string(nil), m.jsonFields.Peek()...)
	if len(before) < 3 {
		t.Fatalf("json fields = %v", before)
	}
	tt := ui.NewTester(a.View, 1400, 2400)
	tt.Frame()
	src, ok := tt.Find("拖动 JSON 字段 " + before[2])
	if !ok {
		t.Fatalf("json grip missing: %v", tt.Texts())
	}
	dst, ok := tt.Find("拖动 JSON 字段 " + before[0])
	if !ok {
		t.Fatal("first json field grip missing")
	}
	tt.Drag(src.Center(), ui.Point{X: dst.Center().X, Y: dst.Y + 2})
	tt.Frame()
	got := m.jsonFields.Peek()
	want := []string{before[2], before[0], before[1]}
	if !equalStrings(got, want) {
		t.Fatalf("json order = %v, want %v", got, want)
	}
	if conv := m.toConverter().Params; conv.JSONFields[0] != before[2] {
		t.Fatalf("compile order = %v", conv.JSONFields)
	}
	if lines := strings.Split(m.jsonKeyText.Peek(), "\n"); len(lines) == 0 || !strings.HasPrefix(lines[0], before[2]+"=") {
		t.Fatalf("text mirror = %q", m.jsonKeyText.Peek())
	}
}

func TestNewFieldDragReordersRules(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 1000)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	models := a.rules.Peek()
	if len(models) < 2 {
		t.Fatalf("rules = %d", len(models))
	}
	second := models[1].target.Peek()
	first := models[0].target.Peek()
	src, ok := tt.Find("新表字段 " + second)
	if !ok {
		t.Fatalf("second field row missing: %v", tt.Texts())
	}
	dst, ok := tt.Find("新表字段 " + first)
	if !ok {
		t.Fatal("first field row missing")
	}
	start := src.Center()
	tt.PressButton(start, 0, 1)
	tt.MoveTo(ui.Point{X: start.X + 3, Y: start.Y + 3})
	tt.Frame()
	tt.MoveTo(ui.Point{X: dst.Center().X, Y: dst.Y + 2})
	tt.Frame()
	if got := a.snapshotRules(); got[0].Target != second {
		t.Fatalf("field drag order = %v, %v", got[0].Target, got[1].Target)
	}
	tt.ReleaseButton(ui.Point{X: dst.Center().X, Y: dst.Y + 2}, 0)
	tt.Frame()
	if got := a.snapshotRules(); got[0].Target != second {
		t.Fatalf("field order after release = %v", got[0].Target)
	}
}

func TestJSONFieldDeleteAndOptionsRow(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	var m *RuleModel
	for _, r := range a.rules.Peek() {
		if r.isJSON() && len(r.jsonFields.Peek()) > 0 {
			m = r
			break
		}
	}
	if m == nil {
		t.Fatal("no json rule")
	}
	field := m.jsonFields.Peek()[0]
	tt := ui.NewTester(a.View, 1400, 2400)
	tt.Frame()
	indent, ok := tt.Find("JSON 缩进")
	if !ok {
		t.Fatal("json indent missing")
	}
	parse, ok := tt.Find("解析嵌套 JSON")
	if !ok {
		t.Fatal("parse checkbox missing")
	}
	if d := indent.Center().Y - parse.Center().Y; d > 2 || d < -2 {
		t.Fatalf("json options are not on one row: %v vs %v", indent, parse)
	}
	if err := tt.Click("删除 JSON 字段 " + field); err != nil {
		t.Fatalf("delete json field: %v", err)
	}
	tt.Frame()
	if fieldIndex(m.jsonFields.Peek(), field) >= 0 {
		t.Fatalf("json field %q not removed: %v", field, m.jsonFields.Peek())
	}
}

func TestRuleTargetKeepsTypingWithCardDrag(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 2400)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	before := a.rules.Peek()[0].target.Peek()
	if err := tt.Click("输出列名"); err != nil {
		t.Fatalf("focus target: %v", err)
	}
	tt.Frame()
	tt.Type("X")
	tt.Frame()
	after := a.rules.Peek()[0].target.Peek()
	if after == before || !strings.Contains(after, "X") {
		t.Fatalf("target typing through card drag = %q (before %q)", after, before)
	}
	var jsonRule *RuleModel
	for _, m := range a.rules.Peek() {
		if m.isJSON() && len(m.jsonFields.Peek()) > 0 {
			jsonRule = m
			break
		}
	}
	if jsonRule == nil {
		t.Fatal("no json rule to type into")
	}
	field := jsonRule.jsonFields.Peek()[0]
	if err := tt.Click("JSON key"); err != nil {
		t.Fatalf("focus json key: %v", err)
	}
	tt.Frame()
	tt.Type("X")
	tt.Frame()
	if got := jsonRule.jsonKeys[field]; !strings.Contains(got, "X") {
		t.Fatalf("json key typing through row drag = %q", got)
	}
}

func TestRuleDragReordersLive(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 1000)
	tt.Frame()
	models := a.rules.Peek()
	if len(models) < 3 {
		t.Fatalf("rules = %d", len(models))
	}
	thirdID := models[2].id
	src, ok := tt.Find("拖动第 3 条规则")
	if !ok {
		t.Fatal("third rule grip missing")
	}
	dst, ok := tt.Find("拖动第 1 条规则")
	if !ok {
		t.Fatal("first rule grip missing")
	}
	tt.PressButton(src.Center(), 0, 1)
	tt.MoveTo(ui.Point{X: src.Center().X + 4, Y: src.Center().Y + 4})
	tt.Frame()
	tt.MoveTo(ui.Point{X: dst.Center().X, Y: dst.Y + 2})
	tt.Frame()
	if !a.ruleDragging {
		t.Fatal("rule drag did not start")
	}
	if got := a.rules.Peek(); got[0].id != thirdID {
		t.Fatalf("rule order did not change live: %v", got[0].id)
	}
	if !a.rules.Peek()[0].dragging.Peek() {
		t.Fatal("dragged card is not marked as dragging")
	}
	lab1, ok1 := tt.Find("拖动第 1 条规则")
	lab2, ok2 := tt.Find("拖动第 2 条规则")
	if !ok1 || !ok2 || lab1.Y >= lab2.Y {
		t.Fatalf("cards did not make way live: 1 at %v, 2 at %v", lab1, lab2)
	}
	tt.ReleaseButton(ui.Point{X: dst.Center().X, Y: dst.Y + 2}, 0)
	tt.Frame()
	if a.ruleDragging {
		t.Fatal("rule drag did not finish")
	}
	if got := a.snapshotRules()[0].ID; got != thirdID {
		t.Fatalf("order after release = %v", got)
	}
}

func TestJSONFieldDragReordersLive(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	m := a.rules.Peek()[len(a.rules.Peek())-1]
	before := append([]string(nil), m.jsonFields.Peek()...)
	if len(before) < 3 {
		t.Fatalf("json fields = %v", before)
	}
	tt := ui.NewTester(a.View, 1400, 2400)
	tt.Frame()
	src, ok := tt.Find("拖动 JSON 字段 " + before[2])
	if !ok {
		t.Fatal("third field grip missing")
	}
	dst, ok := tt.Find("拖动 JSON 字段 " + before[0])
	if !ok {
		t.Fatal("first field grip missing")
	}
	tt.PressButton(src.Center(), 0, 1)
	tt.MoveTo(ui.Point{X: src.Center().X + 3, Y: src.Center().Y + 3})
	tt.Frame()
	tt.MoveTo(ui.Point{X: dst.Center().X, Y: dst.Y + 2})
	tt.Frame()
	if !a.jsonFieldDragging {
		t.Fatal("json field drag did not start")
	}
	if got := m.jsonFields.Peek(); got[0] != before[2] {
		t.Fatalf("json order did not change live: %v", got)
	}
	moved, ok1 := tt.Find("拖动 JSON 字段 " + before[2])
	shifted, ok2 := tt.Find("拖动 JSON 字段 " + before[0])
	if !ok1 || !ok2 || moved.Y >= shifted.Y {
		t.Fatalf("json rows did not make way live: moved at %v, shifted at %v", moved, shifted)
	}
	tt.ReleaseButton(ui.Point{X: dst.Center().X, Y: dst.Y + 2}, 0)
	tt.Frame()
	if a.jsonFieldDragging {
		t.Fatal("json field drag did not finish")
	}
	if lines := strings.Split(m.jsonKeyText.Peek(), "\n"); len(lines) == 0 || !strings.HasPrefix(lines[0], before[2]+"=") {
		t.Fatalf("text mirror after drag = %q", m.jsonKeyText.Peek())
	}
}

func TestJSONModeSwitchKeepsSelectionWhenTextBlank(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	m := a.rules.Peek()[len(a.rules.Peek())-1]
	before := append([]string(nil), m.jsonFields.Peek()...)
	m.jsonMode.Set("text")
	m.jsonKeyText.Set("")
	tt := ui.NewTester(a.View, 1400, 1800)
	tt.Frame()
	if err := tt.Click("表格"); err != nil {
		t.Fatalf("rows tab: %v", err)
	}
	tt.Frame()
	if !equalStrings(m.jsonFields.Peek(), before) {
		t.Fatalf("blank text wiped selection: %v -> %v", before, m.jsonFields.Peek())
	}
}

func TestZoomBubbleShowsOnHover(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	loadTestSample(a)
	tt := ui.NewTester(a.View, 1400, 800)
	tt.Frame()
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	a.settingsPage.Set(0)
	a.zoomPercent.Set(137)
	tt.Frame()
	if err := tt.Hover("缩放比例"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("137%") {
		t.Fatalf("zoom bubble missing on hover: %v", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: 20, Y: 20})
	tt.Frame()
	if tt.HasText("137%") {
		t.Fatalf("zoom bubble should hide after leaving the slider")
	}
}
