// Package app is the window: a source-field rail, a stack of rule cards, and a
// live preview table. Everything is MyGo's native UI; there is no webview.
package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Anymore0010/fieldgo/internal/converter"
)

const (
	// previewLimit bounds live conversion work. Export always converts every
	// row; the preview only converts what it can show.
	previewLimit = 100
	appVersion   = "0.1.0"
)

// App is the single window's state.
type App struct {
	c   *ui.Context
	win *mygo.Window

	table   *ui.Signal[*converter.Table]
	rules   *ui.Signal[[]*RuleModel]
	preview *ui.Signal[*converter.Preview]
	layout  *ui.Signal[int]

	query         *ui.Signal[string]
	newQuery      *ui.Signal[string]
	activeSource  *ui.Signal[string]
	activeRule    *ui.Signal[string]
	collapsed     *ui.Signal[bool]
	collapseAlpha *ui.Animated
	busy          *ui.Signal[bool]
	dropOver      *ui.Signal[bool]

	aboutOpen     *ui.Signal[bool]
	shortcutsOpen *ui.Signal[bool]
	settingsOpen  *ui.Signal[bool]
	zoomPercent   *ui.Signal[float64]
	appearance    *ui.Signal[int]
	tab           *ui.Signal[int]

	seq           int64
	sourcePaths   []string
	sessionSample string
	sessionMerge  string
	rulesPath     string
	savedRules    []converter.Rule
	savedName     string
	ready         bool
	rulesDirty    bool
	persistTimer  *time.Timer
	persistMu     sync.Mutex
	settingsTimer *time.Timer
	settingsMu    sync.Mutex
	settingsDirty bool
	pageEl        ui.Element
	pageSet       bool
	pageScroll    *ui.ScrollState
	tabThumb      *ui.Signal[ui.Point]
	draggingThumb *ui.Signal[bool]
	tabKeepScroll bool
	vw            *ui.Signal[float32]
	vh            *ui.Signal[float32]
	settingsPage  *ui.Signal[int]
	tool          *ui.Signal[string]
}

// New prepares an empty first screen. The last source table is restored by
// restoreSession after the first view is built.
func New() *App {
	st := loadSettings()
	a := &App{
		table:         ui.NewSignal[*converter.Table](nil),
		rules:         ui.NewSignalFunc([]*RuleModel{}, nil),
		preview:       ui.NewSignal(&converter.Preview{}),
		layout:        ui.NewSignal(1),
		query:         ui.NewSignal(""),
		newQuery:      ui.NewSignal(""),
		activeSource:  ui.NewSignal(""),
		activeRule:    ui.NewSignal(""),
		collapsed:     ui.NewSignal(false),
		busy:          ui.NewSignal(false),
		dropOver:      ui.NewSignal(false),
		aboutOpen:     ui.NewSignal(false),
		shortcutsOpen: ui.NewSignal(false),
		settingsOpen:  ui.NewSignal(false),
		pageScroll:    ui.NewScrollState(),
		tabThumb:      ui.NewSignal(ui.Point{}),
		draggingThumb: ui.NewSignal(false),
		settingsPage:  ui.NewSignal(0),
		tool:          ui.NewSignal("table"),
		vw:            ui.NewSignal(float32(0)),
		vh:            ui.NewSignal(float32(0)),
		zoomPercent:   ui.NewSignal(st.Zoom * 100),
		appearance:    ui.NewSignal(appearanceIndex(st.Appearance)),
		tab:           ui.NewSignal(0),
	}
	return a
}

// SetWindow gives the app the window returned by NewWindow.
func (a *App) SetWindow(w *mygo.Window) {
	a.win = w
	w.OnClose(func(*mygo.CloseEvent) {
		a.persistNow()
		a.saveSettingsNow()
		a.saveSessionNow()
	})
}

// ToggleCollapsed hides or shows the three middle columns.
func (a *App) ToggleCollapsed() {
	a.collapsed.Set(!a.collapsed.Peek())
	a.c.Post(a.realignTab)
}

// Focus brings the window forward for a second launch.
func (a *App) Focus() {
	if a.win != nil {
		a.win.Focus()
	}
}

func (a *App) nextID() string {
	a.seq++
	return fmt.Sprintf("n%d", a.seq)
}

func (a *App) currentTable() *converter.Table {
	t := a.table.Peek()
	if t == nil {
		return &converter.Table{}
	}
	return t
}

func (a *App) applyTable(t *converter.Table, rules []converter.Rule) {
	a.table.Set(t)
	a.query.Set("")
	a.newQuery.Set("")
	a.activeSource.Set("")
	a.setRules(rules)
	a.refresh()
	a.layout.Update(func(v int) int { return v + 1 })
}

func (a *App) setRules(rules []converter.Rule) {
	t := a.currentTable()
	seen := map[string]bool{}
	models := make([]*RuleModel, len(rules))
	for i, r := range rules {
		if r.ID == "" || seen[r.ID] {
			r.ID = a.nextID()
		}
		seen[r.ID] = true
		models[i] = newRuleModel(a, r, t.Fields)
		models[i].pos = i
	}
	a.rules.Set(models)
}

func (a *App) reindex() {
	for i, r := range a.rules.Peek() {
		r.pos = i
	}
}

func (a *App) snapshotRules() []converter.Rule {
	models := a.rules.Peek()
	out := make([]converter.Rule, len(models))
	for i, m := range models {
		out[i] = m.toConverter()
	}
	return out
}

// refresh compiles the rules and converts the preview rows. Calling it after a
// parameter edit updates only the cells; callers that changed a header or the
// rule count also bump layout.
func (a *App) refresh() {
	t := a.currentTable()
	rules := a.snapshotRules()
	runner := converter.Compile(t.Fields, rules)
	a.preview.Set(runner.Preview(t.Rows, previewLimit))
	a.schedulePersist()
}

func (a *App) layoutChanged() {
	a.refresh()
	a.layout.Update(func(v int) int { return v + 1 })
}

func (a *App) cellsChanged() {
	a.refresh()
}

func (a *App) previewAt(row, col int) converter.Cell {
	p := a.preview.Get()
	if p == nil || row < 0 || row >= len(p.Rows) || col < 0 || col >= len(p.Rows[row]) {
		return converter.Cell{}
	}
	return p.Rows[row][col]
}

func (a *App) sampleAt(pos int) converter.Cell {
	p := a.preview.Get()
	if p == nil || pos < 0 || pos >= len(p.Samples) {
		return converter.Cell{}
	}
	return p.Samples[pos]
}

// hasSourceFile reports whether there is a real file behind the current table.
func (a *App) hasSourceFile() bool {
	if len(a.sourcePaths) > 0 {
		return true
	}
	t := a.table.Get()
	return t != nil && t.Path != ""
}

// OpenSourceExternally opens the source workbook(s) in the system default app.
func (a *App) OpenSourceExternally() {
	paths := append([]string(nil), a.sourcePaths...)
	if len(paths) == 0 {
		if t := a.currentTable(); t != nil && t.Path != "" {
			paths = append(paths, t.Path)
		}
	}
	if len(paths) == 0 {
		a.toastError("当前源表没有可打开的文件")
		return
	}
	for _, p := range paths {
		if err := mygo.Shell.OpenPath(p); err != nil {
			a.toastError("无法打开源表：" + err.Error())
			return
		}
	}
}

func (a *App) toast(text string) {
	if a.c == nil {
		return
	}
	a.c.AddToast(ui.Toast{Title: text})
}

func (a *App) toastError(text string) {
	if a.c == nil {
		return
	}
	a.c.AddToast(ui.Toast{Title: text, Type: "error"})
}

// ChooseImport opens the system file picker and loads the chosen workbook.
func (a *App) ChooseImport() {
	if a.busy.Get() {
		return
	}
	a.busy.Set(true)
	parent := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   parent,
			Title:    "打开源表",
			Multiple: true,
			Filters: []mygo.FileFilter{
				{Name: "表格与 JSON", Extensions: []string{"xlsx", "xlsm", "xltx", "xls", "csv", "tsv", "txt", "jsonl", "ndjson", "json"}},
				{Name: "Excel 工作簿", Extensions: []string{"xlsx", "xlsm", "xltx", "xls"}},
				{Name: "CSV / TSV", Extensions: []string{"csv", "tsv", "txt"}},
				{Name: "JSON Lines", Extensions: []string{"jsonl", "ndjson", "json"}},
			},
		})
		if err != nil {
			a.c.Post(func() {
				a.busy.Set(false)
				a.toastError("无法打开文件选择器：" + err.Error())
			})
			return
		}
		if len(paths) == 0 {
			a.c.Post(func() {
				a.busy.Set(false)
			})
			return
		}
		a.loadPaths(paths, 0, "")
	}()
}

// ImportPaths loads one or more dropped files and merges them into the source table.
func (a *App) ImportPaths(paths []string) {
	if a.busy.Get() || len(paths) == 0 {
		return
	}
	a.busy.Set(true)
	go a.loadPaths(paths, 0, "")
}

func (a *App) rulesCompatibleFor(fields []converter.Field) bool {
	return len(a.savedRules) > 0 && rulesCompatible(fields, a.savedRules)
}

// loadPaths must run with busy already true.
func (a *App) loadPaths(paths []string, tab int, restoreMerge string) {
	tables := make([]*converter.Table, 0, len(paths))
	for _, path := range paths {
		t, err := converter.Load(path)
		if err != nil {
			msg := err.Error()
			a.c.Post(func() {
				a.busy.Set(false)
				a.ready = true
				a.toastError("导入失败：" + msg)
			})
			return
		}
		tables = append(tables, t)
	}
	sameSchema := len(tables) <= 1 || converter.SameFieldSet(tables)
	if !sameSchema && restoreMerge != "rows" {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:        a.win,
			Type:          mygo.MessageWarning,
			Title:         "源表列结构不同",
			Message:       "这些源表的列结构不一致。",
			Detail:        "按行号横向合并会把每张表的第 1 行、第 2 行……拼成同一行，不做主键匹配；第二张起的列名会带文件名前缀。",
			Buttons:       []string{"取消", "按行号合并"},
			DefaultButton: 0,
			CancelButton:  0,
		})
		if err != nil || res.Button != 1 {
			a.c.Post(func() {
				a.busy.Set(false)
				a.toast("已取消导入")
			})
			return
		}
	}
	t := converter.MergeTables(tables)
	mode := "追加行"
	merge := "append"
	if !sameSchema {
		mode = "按行号横向合并"
		merge = "rows"
	}
	rules := converter.DefaultRules(t.Fields)
	appliedSaved := false
	if a.rulesCompatibleFor(t.Fields) {
		rules = a.savedRules
		appliedSaved = true
	}
	a.c.Post(func() {
		a.sourcePaths = append([]string(nil), paths...)
		a.sessionSample = ""
		a.sessionMerge = merge
		a.applyTable(t, rules)
		a.tab.Set(tab)
		a.busy.Set(false)
		a.ready = true
		a.saveSessionNow()
		a.schedulePersist()
		prefix := fmt.Sprintf("已导入 %d 行 · %d 个字段", len(t.Rows), len(t.Fields))
		if len(paths) > 1 {
			prefix = fmt.Sprintf("已合并 %d 张源表（%s）· %d 行 · %d 个字段", len(paths), mode, len(t.Rows), len(t.Fields))
		}
		if appliedSaved {
			prefix += " · 已应用上次规则"
		}
		a.toast(prefix)
	})
}

// ChooseExport asks where to write, then converts every row off the UI thread.
func (a *App) ChooseExport() {
	if a.busy.Get() {
		return
	}
	if len(a.currentTable().Fields) == 0 {
		a.toastError("请先打开源表")
		return
	}
	if len(a.rules.Peek()) == 0 {
		a.toastError("请先新建输出列")
		return
	}
	t := a.currentTable()
	rules := a.snapshotRules()
	defaultPath := defaultExportPath(t)
	parent := a.win
	a.busy.Set(true)
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      parent,
			Title:       "导出新表",
			DefaultPath: defaultPath,
			Filters: []mygo.FileFilter{
				{Name: "Excel 工作簿", Extensions: []string{"xlsx"}},
				{Name: "CSV", Extensions: []string{"csv"}},
				{Name: "JSON Lines", Extensions: []string{"jsonl"}},
			},
		})
		if err != nil {
			a.c.Post(func() {
				a.busy.Set(false)
				a.toastError("无法保存：" + err.Error())
			})
			return
		}
		if path == "" {
			a.c.Post(func() {
				a.busy.Set(false)
			})
			return
		}
		if filepath.Ext(path) == "" {
			path += ".xlsx"
		}
		runner := converter.Compile(t.Fields, rules)
		_, issues, err := converter.Save(path, runner, t.Rows)
		a.c.Post(func() {
			a.busy.Set(false)
			if err != nil {
				a.toastError("导出失败：" + err.Error())
				return
			}
			msg := fmt.Sprintf("已导出 %s", filepath.Base(path))
			if issues > 0 {
				msg = fmt.Sprintf("已导出 %s · %d 个单元格有校验问题", filepath.Base(path), issues)
			}
			a.c.ToastAction(msg, "在文件夹中显示", func() {
				mygo.Shell.ShowItemInFolder(path)
			})
		})
	}()
}

func defaultExportPath(t *converter.Table) string {
	base := strings.TrimSuffix(t.Name, filepath.Ext(t.Name))
	if base == "" {
		base = "新表"
	}
	name := base + "_新表.xlsx"
	if t.Path != "" {
		return filepath.Join(filepath.Dir(t.Path), name)
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, name)
	}
	return name
}

// rulesStorePath is the app-data file that keeps the current rules between
// launches.
func (a *App) rulesStorePath() (string, error) {
	dir, err := dataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "rules.json"), nil
}

func (a *App) loadPersistedRules() {
	path, err := a.rulesStorePath()
	if err != nil {
		return
	}
	set, err := converter.LoadRuleSet(path)
	if err != nil {
		return
	}
	a.savedRules = set.Rules
	a.savedName = set.Name
}

// scheduleSettingsSave keeps a rapid slider drag from writing settings.json on
// every step.
func (a *App) scheduleSettingsSave() {
	if a.c == nil {
		return
	}
	a.settingsDirty = true
	a.settingsMu.Lock()
	if a.settingsTimer != nil {
		a.settingsTimer.Stop()
	}
	a.settingsTimer = time.AfterFunc(300*time.Millisecond, func() {
		a.c.Post(a.saveSettingsNow)
	})
	a.settingsMu.Unlock()
}

func (a *App) saveSettingsNow() {
	if !a.settingsDirty {
		return
	}
	a.settingsMu.Lock()
	if a.settingsTimer != nil {
		a.settingsTimer.Stop()
		a.settingsTimer = nil
	}
	a.settingsMu.Unlock()
	if err := saveSettings(a.zoomPercent.Peek(), appearanceName(a.appearance.Peek())); err == nil {
		a.settingsDirty = false
	}
}

// schedulePersist writes the current rules to app data after a short pause, so
// typing a mapping does not write the file on every key.
func (a *App) schedulePersist() {
	if !a.ready || a.c == nil {
		return
	}
	a.rulesDirty = true
	a.persistMu.Lock()
	defer a.persistMu.Unlock()
	if a.persistTimer != nil {
		a.persistTimer.Stop()
	}
	a.persistTimer = time.AfterFunc(450*time.Millisecond, func() {
		a.c.Post(a.persistNow)
	})
}

func (a *App) persistNow() {
	if !a.ready || !a.rulesDirty {
		return
	}
	a.persistMu.Lock()
	if a.persistTimer != nil {
		a.persistTimer.Stop()
		a.persistTimer = nil
	}
	a.persistMu.Unlock()
	rules := a.snapshotRules()
	if len(rules) == 0 {
		return
	}
	path, err := a.rulesStorePath()
	if err != nil {
		return
	}
	name := a.savedName
	if name == "" || name == "上次规则" {
		name = "上次规则"
	}
	if err := converter.SaveRuleSet(path, name, rules); err == nil {
		a.savedRules = rules
		a.savedName = name
		a.rulesDirty = false
	}
}

// rulesCompatible reports whether every rule can read the table's headers.
func rulesCompatible(fields []converter.Field, rules []converter.Rule) bool {
	if len(rules) == 0 {
		return false
	}
	p := converter.Compile(fields, rules).Preview(nil, 0)
	return len(p.RuleErrors) == 0
}

// ApplySavedRules applies the rules kept in app data, even if some columns are
// missing: the rule cards show what could not be mapped.
func (a *App) ApplySavedRules() {
	if len(a.savedRules) == 0 {
		a.toastError("应用数据中还没有保存的规则")
		return
	}
	a.setRules(a.savedRules)
	a.layoutChanged()
	a.tab.Set(1)
	a.toast("已应用上次规则")
}

// SaveRules writes the current mappings to a JSON rule set that can be
// loaded over another table with the same headers.
func (a *App) ExportRules() {
	if a.busy.Get() {
		return
	}
	rules := a.snapshotRules()
	if len(rules) == 0 {
		a.toastError("没有可保存的规则")
		return
	}
	parent := a.win
	defaultPath := a.rulesPath
	if defaultPath == "" {
		defaultPath = converter.RuleSetPath(a.currentTable())
	}
	a.busy.Set(true)
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      parent,
			Title:       "导出规则",
			DefaultPath: defaultPath,
			Filters:     []mygo.FileFilter{{Name: "规则文件", Extensions: []string{"json"}}},
		})
		if err != nil {
			a.c.Post(func() {
				a.busy.Set(false)
				a.toastError("无法保存规则：" + err.Error())
			})
			return
		}
		if path == "" {
			a.c.Post(func() {
				a.busy.Set(false)
			})
			return
		}
		if filepath.Ext(path) == "" {
			path += ".json"
		}
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		err = converter.SaveRuleSet(path, name, rules)
		a.c.Post(func() {
			a.busy.Set(false)
			if err != nil {
				a.toastError("保存规则失败：" + err.Error())
				return
			}
			a.rulesPath = path
			a.c.ToastAction("规则已保存", "在文件夹中显示", func() {
				mygo.Shell.ShowItemInFolder(path)
			})
		})
	}()
}

// LoadRules applies a saved rule set to the current table. Fields are matched
// by header name; a missing field is shown as a rule error, not hidden.
func (a *App) ImportRules() {
	if a.busy.Get() {
		return
	}
	parent := a.win
	a.busy.Set(true)
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  parent,
			Title:   "导入规则",
			Filters: []mygo.FileFilter{{Name: "规则文件", Extensions: []string{"json"}}},
		})
		if err != nil || len(paths) == 0 {
			a.c.Post(func() {
				a.busy.Set(false)
				if err != nil {
					a.toastError("无法打开规则文件：" + err.Error())
				}
			})
			return
		}
		set, err := converter.LoadRuleSet(paths[0])
		a.c.Post(func() {
			a.busy.Set(false)
			if err != nil {
				a.toastError("载入规则失败：" + err.Error())
				return
			}
			a.setRules(set.Rules)
			a.layoutChanged()
			a.tab.Set(0)
			a.rulesPath = paths[0]
			a.toast(fmt.Sprintf("已载入 %d 条规则", len(set.Rules)))
		})
	}()
}

func (a *App) LoadCustomerSample() {
	t, err := converter.NewCustomerSample()
	if err != nil {
		a.toastError("示例数据载入失败：" + err.Error())
		return
	}
	a.sourcePaths = nil
	a.sessionSample = "customer"
	a.sessionMerge = ""
	a.applyTable(t, converter.CustomerSampleRules())
	a.tab.Set(0)
	a.ready = true
	a.saveSessionNow()
	a.toast("已载入客户订单示例")
}

func (a *App) AddRule() {
	t := a.currentTable()
	name := a.uniqueOutputName("新字段")
	r := converter.Rule{
		ID:        a.nextID(),
		Source:    "",
		Target:    name,
		Transform: converter.TransformConstant,
	}
	m := newRuleModel(a, r, t.Fields)
	m.autoTarget = true
	models := append(append([]*RuleModel(nil), a.rules.Peek()...), m)
	for i, model := range models {
		model.pos = i
	}
	a.rules.Set(models)
	a.activeRule.Set(m.id)
	a.layoutChanged()
	a.c.Post(func() {
		if n := len(a.rules.Peek()); n > 0 {
			if el := a.rules.Peek()[n-1].targetEl; el != nil {
				el.Focus()
			}
		}
	})
}

func (a *App) uniqueOutputName(base string) string {
	used := map[string]bool{}
	for _, m := range a.rules.Peek() {
		used[strings.TrimSpace(m.target.Peek())] = true
	}
	if !used[base] {
		return base
	}
	for i := 2; ; i++ {
		name := fmt.Sprintf("%s %d", base, i)
		if !used[name] {
			return name
		}
	}
}

func (a *App) DeleteRule(id string) {
	if a.activeRule.Peek() == id {
		a.activeRule.Set("")
	}
	models := a.rules.Peek()
	out := make([]*RuleModel, 0, len(models))
	for _, m := range models {
		if m.id != id {
			out = append(out, m)
		}
	}
	if len(out) == len(models) {
		return
	}
	for i, m := range out {
		m.pos = i
	}
	a.rules.Set(out)
	a.layoutChanged()
}

func (a *App) ResetRules() {
	a.setRules(converter.DefaultRules(a.currentTable().Fields))
	a.layoutChanged()
	a.toast("已恢复默认规则")
}

// SetActiveSource toggles the highlight and scrolls the first rule that reads
// the field into view.
func (a *App) SetActiveSource(name string) {
	if a.activeSource.Peek() == name {
		a.activeSource.Set("")
		return
	}
	a.activeSource.Set(name)
	for _, m := range a.rules.Peek() {
		if m.usesField(name) && m.cardSet {
			m.card.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, Animation: &ui.Smooth, NearestContainer: true})
			break
		}
	}
}
