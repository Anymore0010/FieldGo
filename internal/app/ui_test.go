package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRuleMenuAndSettings(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	tt := ui.NewTester(a.View, 1400, 800)
	tt.Frame()

	if err := tt.Click("规则"); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	for _, want := range []string{"导出规则…", "导入规则…", "客户订单示例", "恢复默认规则", "上次规则"} {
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
	if !tt.HasText("界面缩放") || !tt.HasText("跟随系统") || !tt.HasText("深色") {
		t.Fatalf("settings texts: %v", tt.Texts())
	}
	if err := tt.Click("125%"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.zoomPercent.Peek(); got != 125 {
		t.Fatalf("zoom = %v, want 125", got)
	}
	if err := tt.Click("深色"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.appearance.Peek(); got != 2 {
		t.Fatalf("appearance = %v, want dark", got)
	}
}

func TestTitlebarFitsNarrow(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	for _, w := range []int{700, 500, 360} {
		tt := ui.NewTester(a.View, float32(w), 700)
		tt.Frame()
		for _, name := range []string{"打开表格", "导出转换结果", "设置", "帮助", "最小化", "最大化", "关闭"} {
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
	for _, name := range []string{"外观", "界面缩放", "完成"} {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("%s missing", name)
		}
		if r.X < -1 || r.X+r.W > 361 || r.Y < -1 || r.Y+r.H > 501 {
			t.Errorf("%s at %v exceeds viewport", name, r)
		}
	}
}

func TestPreviewHeaderAdaptsToSidePane(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	a := New()
	tt := ui.NewTester(a.View, 1400, 800)
	tt.Frame()
	if err := tt.Click("新表"); err != nil {
		t.Fatal(err)
	}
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
	r, ok := tt.Find("实时预览")
	if !ok || r.X+r.W > 701 {
		t.Fatalf("preview header out of bounds: %v %v", r, ok)
	}
}
