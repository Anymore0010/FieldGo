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

	"github.com/Anymore0010/FieldGo/internal/converter"
	"github.com/Anymore0010/FieldGo/internal/store"
)

const (
	// previewLimit bounds live conversion work. Export always converts every
	// row; the preview only converts what it can show.
	previewLimit = 100
	appVersion   = "0.2.0"
	// docsURL is the online usage guide embedded in the help menu and the
	// about dialog.
	docsURL = "https://yf2ljykclb.xfchat.iflytek.com/docx/doxrz5SawHwmJeNWHITylr8hI2P"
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
	zoomHover     *ui.Signal[bool]
	zoomPress     *ui.Signal[bool]
	appearance    *ui.Signal[int]
	tab           *ui.Signal[int]

	seq           int64
	sourcePaths   []string
	sessionSample string
	sessionMerge  string
	savedRules    []converter.Rule
	ruleID        string
	ruleName      string
	ruleBuiltin   bool
	ready         bool
	// convertSessionLoaded records that the table-convert session has been
	// restored once; saveSessionNow must not overwrite the stored session
	// before that happens (for example on a stand_query startup).
	convertSessionLoaded bool
	rulesDirty           bool
	persistTimer         *time.Timer
	persistMu            sync.Mutex
	settingsTimer        *time.Timer
	settingsMu           sync.Mutex
	settingsDirty        bool
	pageEl               ui.Element
	pageSet              bool
	pageInitPending      bool
	pageScroll           *ui.ScrollState
	pageFrac             *ui.Signal[float32]
	pageAnimating        bool
	pageTarget           float32
	tabThumb             *ui.Signal[ui.Point]
	draggingThumb        *ui.Signal[bool]
	maximized            *ui.Signal[bool]
	tabKeepScroll        bool
	thumbDragged         bool
	ruleDragging         bool
	jsonFieldDragging    bool
	vw                   *ui.Signal[float32]
	vh                   *ui.Signal[float32]
	settingsPage         *ui.Signal[int]
	tool                 *ui.Signal[string]

	ruleNameOpen    *ui.Signal[bool]
	ruleNameValue   *ui.Signal[string]
	ruleNameMode    string
	columnNameOpen  *ui.Signal[bool]
	columnNameValue *ui.Signal[string]
	columnNameRule  string
	ruleDeleteOpen  *ui.Signal[bool]
	ruleGraph       *ui.Signal[bool]
	ruleFlip        *ui.Animated
	ruleFrontAlpha  *ui.Animated
	ruleBackAlpha   *ui.Animated
	graphSel        *ui.Signal[string]
	graphFlow       *ui.Animated
	graphOffsets    map[string]*ui.Signal[ui.Point]
	graphKeyCache   string
	ruleDeleteID    string
	ruleDeleteName  string

	sq *standQueryState
}

// New prepares an empty first screen. The last source table is restored by
// restoreSession after the first view is built.
func New() *App {
	// Bump the flat v1 files into projects/, library/rules/ and runs/ before
	// anything reads them.
	_ = store.Migrate()
	st := loadSettings()
	initialTool := store.ConvertTool
	if st.Tool == store.StandQueryTool || st.Tool == store.ConvertTool {
		initialTool = st.Tool
	}
	a := &App{
		table:           ui.NewSignal[*converter.Table](nil),
		rules:           ui.NewSignalFunc([]*RuleModel{}, nil),
		preview:         ui.NewSignal(&converter.Preview{}),
		layout:          ui.NewSignal(1),
		query:           ui.NewSignal(""),
		newQuery:        ui.NewSignal(""),
		activeSource:    ui.NewSignal(""),
		activeRule:      ui.NewSignal(""),
		collapsed:       ui.NewSignal(false),
		busy:            ui.NewSignal(false),
		dropOver:        ui.NewSignal(false),
		aboutOpen:       ui.NewSignal(false),
		shortcutsOpen:   ui.NewSignal(false),
		settingsOpen:    ui.NewSignal(false),
		pageScroll:      ui.NewScrollState(),
		pageFrac:        ui.NewSignal(float32(1)),
		tabThumb:        ui.NewSignal(ui.Point{}),
		draggingThumb:   ui.NewSignal(false),
		maximized:       ui.NewSignal(false),
		settingsPage:    ui.NewSignal(0),
		ruleNameOpen:    ui.NewSignal(false),
		ruleNameValue:   ui.NewSignal(""),
		columnNameOpen:  ui.NewSignal(false),
		ruleDeleteOpen:  ui.NewSignal(false),
		ruleGraph:       ui.NewSignal(false),
		graphSel:        ui.NewSignal(""),
		graphOffsets:    map[string]*ui.Signal[ui.Point]{},
		columnNameValue: ui.NewSignal(""),
		vw:              ui.NewSignal(float32(0)),
		vh:              ui.NewSignal(float32(0)),
		zoomPercent:     ui.NewSignal(st.Zoom * 100),
		zoomHover:       ui.NewSignal(false),
		zoomPress:       ui.NewSignal(false),
		appearance:      ui.NewSignal(appearanceIndex(st.Appearance)),
		tab:             ui.NewSignal(1),
		tool:            ui.NewSignal(initialTool),
		sq:              newStandQueryState(),
	}
	return a
}

// SetWindow gives the app the window returned by NewWindow.
func (a *App) SetWindow(w *mygo.Window) {
	a.win = w
	syncMaximized := func() { a.maximized.Set(w.IsMaximized()) }
	syncMaximized()
	w.OnMaximize(syncMaximized)
	w.OnRestore(syncMaximized)
	w.OnResize(syncMaximized)
	w.OnClose(func(*mygo.CloseEvent) {
		a.persistNow()
		a.saveSettingsNow()
		a.saveSessionNow()
		if a.sq != nil {
			a.sqSaveConfigQuiet()
		}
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

// activeTable returns the table of the currently active tool.
func (a *App) activeTable() *converter.Table {
	if a.tool.Peek() == store.StandQueryTool {
		return a.sq.table.Get()
	}
	return a.table.Get()
}

// setTool switches the active tool, initializes the stand_query page and
// remembers the choice for the next launch.
func (a *App) setTool(id string) {
	if id != store.StandQueryTool && id != store.ConvertTool {
		return
	}
	if a.tool.Peek() == id {
		if id == store.StandQueryTool {
			a.ensureStandQuery()
		} else {
			a.restoreSession()
		}
		return
	}
	a.tool.Set(id)
	if id == store.StandQueryTool {
		a.ensureStandQuery()
	} else {
		a.restoreSession()
	}
	_ = saveSettings(a.zoomPercent.Peek(), appearanceName(a.appearance.Peek()), id)
}

// hasSourceFile reports whether there is a real file behind the current table.
func (a *App) hasSourceFile() bool {
	if a.tool.Peek() == store.StandQueryTool {
		t := a.sq.table.Get()
		return t != nil && t.Path != ""
	}
	if len(a.sourcePaths) > 0 {
		return true
	}
	t := a.table.Get()
	return t != nil && t.Path != ""
}

// OpenDocs opens the online usage guide in the system browser.
func (a *App) OpenDocs() {
	if err := mygo.Shell.OpenExternal(docsURL); err != nil {
		a.toastError("无法打开使用文档：" + err.Error())
	}
}

// OpenSourceExternally opens the source workbook(s) in the system default app.
func (a *App) OpenSourceExternally() {
	paths := append([]string(nil), a.sourcePaths...)
	if a.tool.Peek() == store.StandQueryTool {
		paths = nil
		if t := a.sq.table.Get(); t != nil && t.Path != "" {
			paths = append(paths, t.Path)
		}
	} else if len(paths) == 0 {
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
	if a.tool.Peek() == store.StandQueryTool {
		a.sqChooseImport()
		return
	}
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
		a.loadPaths(paths, 1, "")
	}()
}

// ImportPaths loads one or more dropped files and merges them into the source table.
func (a *App) ImportPaths(paths []string) {
	if a.tool.Peek() == store.StandQueryTool {
		a.sqImportPaths(paths)
		return
	}
	if a.busy.Get() || len(paths) == 0 {
		return
	}
	a.busy.Set(true)
	go a.loadPaths(paths, 1, "")
}

func (a *App) rulesCompatibleFor(fields []converter.Field) bool {
	return len(a.savedRules) > 0 && rulesCompatible(fields, a.savedRules)
}

// loadPaths loads tables for the table-convert tool and must run with busy
// already true. Callers from the stand_query tool route to loadSQPaths before
// reaching here; restoring the hidden table-convert session does not depend on
// which tool is active.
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
		if !appliedSaved {
			a.clearActiveRule()
		}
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
			prefix += fmt.Sprintf(" · 已应用规则「%s」", a.ruleName)
		}
		a.toast(prefix)
	})
}

// ChooseExport asks where to write, then converts every row off the UI thread.
func (a *App) ChooseExport() {
	if a.tool.Peek() == store.StandQueryTool {
		a.sqChooseExport()
		return
	}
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
	inputs := append([]string(nil), a.sourcePaths...)
	if len(inputs) == 0 && t.Path != "" {
		inputs = []string{t.Path}
	}
	started := time.Now()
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
		run := store.Run{
			Project:    store.DefaultProjectID,
			Tool:       a.tool.Peek(),
			Status:     "ok",
			StartedAt:  started,
			FinishedAt: time.Now(),
			Items:      []store.RunItem{{Inputs: inputs, Output: path, Rows: len(t.Rows), Issues: issues}},
		}
		if err != nil {
			run.Status = "failed"
			run.Items[0].Error = err.Error()
		}
		_ = store.SaveRun(a.tool.Peek(), run)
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
	if err := saveSettings(a.zoomPercent.Peek(), appearanceName(a.appearance.Peek()), a.tool.Peek()); err == nil {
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

// settlePendingRules flushes a debounced save before the active rule changes, so
// the previous rule's edits cannot be written into the newly selected rule.
func (a *App) settlePendingRules() {
	a.persistMu.Lock()
	if a.persistTimer != nil {
		a.persistTimer.Stop()
		a.persistTimer = nil
	}
	a.persistMu.Unlock()
	if a.ready && a.rulesDirty {
		a.persistNow()
	}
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
	// Built-in and temporary rules are never auto-overwritten.
	if a.ruleID == "" || a.ruleBuiltin {
		a.rulesDirty = false
		return
	}
	if err := saveUserRule(a.tool.Peek(), a.ruleID, a.ruleName, rules); err == nil {
		a.savedRules = rules
		a.rulesDirty = false
	}
}

// rulesCompatible reports whether a stored rule set is valid and every field
// it references exists in the table.
func rulesCompatible(fields []converter.Field, rules []converter.Rule) bool {
	if len(rules) == 0 {
		return false
	}
	set := converter.RuleSet{Name: "当前规则", Rules: rules}
	if len(set.Validate()) > 0 {
		return false
	}
	present := make(map[string]bool, len(fields))
	for _, f := range fields {
		present[f.Name] = true
	}
	for _, name := range converter.ReferencedFields(rules) {
		if !present[name] {
			return false
		}
	}
	p := converter.Compile(fields, rules).Preview(nil, 0)
	return len(p.RuleErrors) == 0
}

// ExportRules writes the current rule set to a file the user picks.
func (a *App) ExportRules() {
	if a.busy.Get() {
		return
	}
	rules := a.snapshotRules()
	if len(rules) == 0 {
		a.toastError("没有可导出的规则")
		return
	}
	parent := a.win
	name := a.ruleName
	if name == "" {
		name = "我的规则"
	}
	defaultPath := converter.RuleSetPath(a.currentTable())
	if t := a.currentTable(); t.Path != "" {
		defaultPath = filepath.Join(filepath.Dir(t.Path), name+".json")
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
				a.toastError("无法导出规则：" + err.Error())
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
		err = converter.SaveRuleSet(path, name, rules)
		a.c.Post(func() {
			a.busy.Set(false)
			if err != nil {
				a.toastError("导出规则失败：" + err.Error())
				return
			}
			a.c.ToastAction("规则已导出", "在文件夹中显示", func() {
				mygo.Shell.ShowItemInFolder(path)
			})
		})
	}()
}

// ImportRules reads an external rule set and stores it in the user's rule
// library, the same as a rule the user created here.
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
		var id, name string
		if err == nil {
			name = uniqueRuleName(a.tool.Peek(), set.Name, "")
			id = newUserRuleID()
			err = saveUserRule(a.tool.Peek(), id, name, set.Rules)
		}
		a.c.Post(func() {
			a.busy.Set(false)
			if err != nil {
				a.toastError("导入规则失败：" + err.Error())
				return
			}
			a.settlePendingRules()
			a.savedRules = set.Rules
			a.ruleID = id
			a.ruleName = name
			a.ruleBuiltin = false
			a.rulesDirty = false
			if a.hasTable() {
				a.setRules(set.Rules)
				a.layoutChanged()
				a.tab.Set(1)
			}
			a.saveSessionNow()
			a.toast(fmt.Sprintf("已导入并保存规则「%s」", name))
		})
	}()
}

func (a *App) applyStoredRule(id string) {
	if !a.selectStoredRule(id) {
		a.toastError("无法载入该规则")
		return
	}
	a.rulesDirty = false
	if a.hasTable() {
		a.setRules(a.savedRules)
		a.layoutChanged()
		a.tab.Set(1)
	}
	a.saveSessionNow()
	a.toast(fmt.Sprintf("已应用规则「%s」", a.ruleName))
}

func (a *App) suggestedRuleName() string {
	if a.ruleBuiltin {
		return a.ruleName + " 副本"
	}
	if a.ruleName != "" {
		return a.ruleName
	}
	return "我的规则"
}

// SaveCurrentRule saves an editable user rule immediately. Built-in and
// temporary rules are first copied into the user's rule library.
func (a *App) SaveCurrentRule() {
	rules := a.snapshotRules()
	if len(rules) == 0 {
		a.toastError("没有可保存的规则")
		return
	}
	if a.ruleID == "" || a.ruleBuiltin {
		a.openRuleNameDialog("saveas", a.suggestedRuleName())
		return
	}
	if err := saveUserRule(a.tool.Peek(), a.ruleID, a.ruleName, rules); err != nil {
		a.toastError("保存规则失败：" + err.Error())
		return
	}
	a.savedRules = rules
	a.rulesDirty = false
	a.toast(fmt.Sprintf("已保存规则「%s」", a.ruleName))
}

func (a *App) SaveRulesAs() {
	if len(a.snapshotRules()) == 0 {
		a.toastError("没有可保存的规则")
		return
	}
	a.openRuleNameDialog("saveas", a.suggestedRuleName())
}

func (a *App) RenameCurrentRule() {
	if a.ruleID == "" || a.ruleBuiltin {
		a.SaveRulesAs()
		return
	}
	a.openRuleNameDialog("rename", a.ruleName)
}

func (a *App) openRuleNameDialog(mode, initial string) {
	a.ruleNameMode = mode
	a.ruleNameValue.Set(initial)
	a.ruleNameOpen.Set(true)
}

func (a *App) openColumnNameEditor(m *RuleModel) {
	a.columnNameRule = m.id
	a.columnNameValue.Set(m.target.Peek())
	a.columnNameOpen.Set(true)
}

func (a *App) ToggleRuleGraph() {
	on := !a.ruleGraph.Peek()
	a.ruleGraph.Set(on)
	if on {
		if a.graphSel.Peek() != "" && a.graphFlow == nil {
			a.graphFlow = ui.Loop(1400*time.Millisecond, ui.Linear)
		}
	}
	if !on {
		a.stopGraphFlow()
		// Keep the selection styling while the flip runs, then clear it once
		// the graph is off screen. Clearing it here restyles every node in
		// the same frame the flip starts, which shows up as a hitch.
		time.AfterFunc(300*time.Millisecond, func() {
			if !a.ruleGraph.Peek() {
				a.graphSel.Set("")
			}
		})
	}
	if a.ruleFlip == nil {
		return
	}
	target := float32(0)
	if on {
		target = 180
	}
	a.ruleFlip.Animate(target, ui.Animation{Duration: 280 * time.Millisecond, Ease: ui.EaseInOut})
	swap := ui.Animation{Duration: time.Millisecond, Delay: 140 * time.Millisecond}
	if a.ruleFrontAlpha != nil {
		if on {
			a.ruleFrontAlpha.Animate(0, swap)
			a.ruleBackAlpha.Animate(1, swap)
		} else {
			a.ruleFrontAlpha.Animate(1, swap)
			a.ruleBackAlpha.Animate(0, swap)
		}
	}
}

func (a *App) clearGraphSelection() {
	a.graphSel.Set("")
	a.stopGraphFlow()
}

func (a *App) ResetGraphLayout() {
	for _, off := range a.graphOffsets {
		off.Set(ui.Point{})
	}
}

func (a *App) graphOffset(key string) *ui.Signal[ui.Point] {
	if a.graphOffsets == nil {
		a.graphOffsets = map[string]*ui.Signal[ui.Point]{}
	}
	off := a.graphOffsets[key]
	if off == nil {
		off = ui.NewSignal(ui.Point{})
		a.graphOffsets[key] = off
	}
	return off
}

func (a *App) toggleGraphNode(key string) {
	if a.graphSel.Peek() == key {
		a.graphSel.Set("")
		a.stopGraphFlow()
		return
	}
	a.graphSel.Set(key)
	if a.graphFlow == nil {
		a.graphFlow = ui.Loop(1400*time.Millisecond, ui.Linear)
	}
}

func (a *App) stopGraphFlow() {
	if a.graphFlow != nil {
		a.graphFlow.Stop()
		a.graphFlow = nil
	}
}

func (a *App) graphPhase() float32 {
	if a.graphFlow == nil {
		return 0
	}
	return a.graphFlow.Get()
}

func (a *App) RequestDeleteCurrentRule() {
	if a.ruleID == "" || a.ruleBuiltin {
		return
	}
	a.ruleDeleteID = a.ruleID
	a.ruleDeleteName = a.ruleName
	a.ruleDeleteOpen.Set(true)
}

func (a *App) confirmDeleteRule() {
	id := a.ruleDeleteID
	a.ruleDeleteOpen.Set(false)
	if id == "" {
		return
	}
	name := a.ruleDeleteName
	a.settlePendingRules()
	if path, err := ruleFilePath(a.tool.Peek(), id); err == nil {
		_ = os.Remove(path)
	}
	if a.ruleID == id {
		a.selectDefaultRule()
		a.rulesDirty = false
		if a.hasTable() {
			a.setRules(a.savedRules)
			a.layoutChanged()
		}
		a.saveSessionNow()
	}
	a.ruleDeleteID = ""
	a.ruleDeleteName = ""
	a.toast(fmt.Sprintf("已删除规则「%s」", name))
}

func (a *App) saveColumnName() {
	for _, m := range a.rules.Peek() {
		if m.id != a.columnNameRule {
			continue
		}
		m.target.Set(a.columnNameValue.Get())
		m.autoTarget = false
		a.layoutChanged()
		break
	}
	a.columnNameOpen.Set(false)
}

func (a *App) confirmRuleName() {
	name := strings.TrimSpace(a.ruleNameValue.Get())
	if name == "" {
		a.toastError("规则名称不能为空")
		return
	}
	rules := a.snapshotRules()
	if len(rules) == 0 {
		a.toastError("没有可保存的规则")
		return
	}
	a.settlePendingRules()
	switch a.ruleNameMode {
	case "rename":
		if a.ruleID == "" || a.ruleBuiltin {
			a.toastError("内置规则不能重命名，请先另存为")
			return
		}
		name = uniqueRuleName(a.tool.Peek(), name, a.ruleID)
		if err := saveUserRule(a.tool.Peek(), a.ruleID, name, rules); err != nil {
			a.toastError("重命名失败：" + err.Error())
			return
		}
		a.ruleName = name
		a.savedRules = rules
		a.rulesDirty = false
		a.ruleNameOpen.Set(false)
		a.saveSessionNow()
		a.toast(fmt.Sprintf("已重命名为「%s」", name))
	default:
		name = uniqueRuleName(a.tool.Peek(), name, "")
		id := newUserRuleID()
		if err := saveUserRule(a.tool.Peek(), id, name, rules); err != nil {
			a.toastError("保存规则失败：" + err.Error())
			return
		}
		a.ruleID = id
		a.ruleName = name
		a.ruleBuiltin = false
		a.savedRules = rules
		a.rulesDirty = false
		a.ruleNameOpen.Set(false)
		a.saveSessionNow()
		a.toast(fmt.Sprintf("已保存为规则「%s」", name))
	}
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
	a.clearActiveRule()
	a.applyTable(t, converter.CustomerSampleRules())
	a.tab.Set(1)
	a.ready = true
	a.saveSessionNow()
	a.toast("已载入客户订单示例")
}

func (a *App) AddRule() {
	a.addRuleAt(len(a.rules.Peek()), true)
}

// AddRuleNear inserts an output column above or below the given rule.
func (a *App) AddRuleNear(id string, above bool) {
	idx := ruleIndex(a.rules.Peek(), id)
	if idx < 0 {
		idx = len(a.rules.Peek())
	} else if !above {
		idx++
	}
	a.addRuleAt(idx, false)
}

func (a *App) addRuleAt(idx int, toEnd bool) {
	t := a.currentTable()
	models := a.rules.Peek()
	if idx < 0 {
		idx = 0
	}
	if idx > len(models) {
		idx = len(models)
	}
	m := newRuleModel(a, converter.Rule{
		ID:        a.nextID(),
		Source:    "",
		Target:    a.uniqueOutputName("新字段"),
		Transform: converter.TransformConstant,
	}, t.Fields)
	m.autoTarget = true
	out := make([]*RuleModel, 0, len(models)+1)
	out = append(out, models[:idx]...)
	out = append(out, m)
	out = append(out, models[idx:]...)
	for i, model := range out {
		model.pos = i
	}
	a.rules.Set(out)
	a.activeRule.Set(m.id)
	a.layoutChanged()
	a.c.Post(func() {
		m.targetEl.Focus(ui.FocusOptions{PreventScroll: true})
		a.c.Post(func() {
			align := s.Center
			if toEnd {
				align = s.End
			}
			m.card.ScrollIntoView(ui.ScrollIntoViewOptions{
				Align: align, Animation: &ui.Smooth, NearestContainer: true,
			})
		})
	})
}

// AddRuleFromField adds a column that reads name, as the source column's
// quick-add action does.
func (a *App) AddRuleFromField(name string) {
	t := a.currentTable()
	m := newRuleModel(a, converter.Rule{
		ID:        a.nextID(),
		Source:    name,
		Target:    a.uniqueOutputName(name),
		Transform: converter.TransformNone,
	}, t.Fields)
	m.autoTarget = true
	models := append(append([]*RuleModel(nil), a.rules.Peek()...), m)
	for i, model := range models {
		model.pos = i
	}
	a.rules.Set(models)
	a.activeRule.Set(m.id)
	a.layoutChanged()
	a.c.Post(func() {
		m.targetEl.Focus(ui.FocusOptions{PreventScroll: true})
		a.c.Post(func() {
			m.card.ScrollIntoView(ui.ScrollIntoViewOptions{
				Align: s.End, Animation: &ui.Smooth, NearestContainer: true,
			})
		})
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
	a.clearActiveRule()
	a.saveSessionNow()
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
