package app

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Anymore0010/FieldGo/internal/converter"
	"github.com/Anymore0010/FieldGo/internal/standquery"
	"github.com/Anymore0010/FieldGo/internal/store"
)

var (
	iconRefresh = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M20 11a8 8 0 1 0-2.3 5.7"/><path d="M20 4v7h-7"/></svg>`))
	iconPlay    = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M8 5.5v13l10-6.5z"/></svg>`))
)

// sqProgress is the live counters shown during a batch run.
type sqProgress struct {
	Done     int
	Total    int
	OK       int
	Repaired int
	Failed   int
	Skipped  int
	Running  bool
	Canceled bool
}

type sqPlanInfo struct {
	Total       int
	Skipped     int
	Calls       int
	CacheHits   int
	Model       string
	Concurrency int
}

// sqPreviewRow is one input row shown in the live preview table.
type sqPreviewRow struct {
	UID     string
	Text    string
	Service string
	Intent  string
	Type    string
	Lang    string
	Context string
}

// sqPreviewKey decides when the preview table is rebuilt: only when the
// input table or a column mapping changes. Result updates never rebuild it,
// so scroll position and mounted rows stay in place.
type sqPreviewKey struct {
	Table       *converter.Table
	UID         string
	Text        string
	Service     string
	Intent      string
	Type        string
	Lang        string
	DefaultLang string
	LangMap     string
}

// standQueryState holds the stand_query tool's signals and run state.
type standQueryState struct {
	table         *ui.Signal[*converter.Table]
	progress      *ui.Signal[sqProgress]
	running       *ui.Signal[bool]
	settingsOpen  *ui.Signal[bool]
	confirmOpen   *ui.Signal[bool]
	plan          *ui.Signal[sqPlanInfo]
	protocolState *ui.Signal[string]
	protocolInfo  *ui.Signal[string]

	baseURL      *ui.Signal[string]
	model        *ui.Signal[string]
	apiKey       *ui.Signal[string]
	concurrency  *ui.Signal[string]
	timeout      *ui.Signal[string]
	protocolPath *ui.Signal[string]
	lang         *ui.Signal[string]
	ignoreEntity *ui.Signal[bool]
	langMapText  *ui.Signal[string]
	contextTexts []string
	previewRows  []sqPreviewRow
	rowResults   []*ui.Signal[standquery.Result]
	previewTable *ui.TableElement[int, int]

	uidCol    *ui.Signal[string]
	textCol   *ui.Signal[string]
	svcCol    *ui.Signal[string]
	intentCol *ui.Signal[string]
	typeCol   *ui.Signal[string]
	langCol   *ui.Signal[string]

	protocol    *standquery.Protocol
	protocolErr string
	inited      bool

	pendingRows       []standquery.RowInput
	pendingTable      *converter.Table
	pendingPath       string
	pendingConfig     standquery.Config
	pendingPlan       standquery.BatchPlan
	pendingClearCache bool

	resultData []standquery.Result

	cancelMu sync.Mutex
	cancel   context.CancelFunc
}

func newStandQueryState() *standQueryState {
	def := standquery.DefaultConfig()
	return &standQueryState{
		table:         ui.NewSignal[*converter.Table](nil),
		progress:      ui.NewSignal(sqProgress{}),
		running:       ui.NewSignal(false),
		settingsOpen:  ui.NewSignal(false),
		confirmOpen:   ui.NewSignal(false),
		plan:          ui.NewSignal(sqPlanInfo{}),
		protocolState: ui.NewSignal(""),
		protocolInfo:  ui.NewSignal(""),
		baseURL:       ui.NewSignal(def.BaseURL),
		model:         ui.NewSignal(def.Model),
		apiKey:        ui.NewSignal(""),
		concurrency:   ui.NewSignal(strconv.Itoa(def.Concurrency)),
		timeout:       ui.NewSignal(strconv.Itoa(def.TimeoutSeconds)),
		protocolPath:  ui.NewSignal(""),
		lang:          ui.NewSignal(def.Language),
		ignoreEntity:  ui.NewSignal(false),
		langMapText:   ui.NewSignal(""),
		uidCol:        ui.NewSignal(""),
		textCol:       ui.NewSignal(""),
		svcCol:        ui.NewSignal(""),
		intentCol:     ui.NewSignal(""),
		typeCol:       ui.NewSignal(""),
		langCol:       ui.NewSignal(""),
	}
}

func (a *App) sqToolDir() string {
	dir, err := store.ToolDir(store.StandQueryTool)
	if err != nil {
		return ""
	}
	return dir
}

// clearResults drops generated results but keeps the preview table mounted;
// each row signal returns to the pending placeholder.
func (sq *standQueryState) clearResults() {
	sq.resultData = nil
	sq.syncRowResults()
}

func (sq *standQueryState) resultsRows() []standquery.Result {
	return sq.resultData
}

// syncRowResults pushes resultData into the per-row result signals without
// rebuilding the table.
func (sq *standQueryState) syncRowResults() {
	for i, sig := range sq.rowResults {
		if i < len(sq.resultData) {
			sig.Set(sq.resultData[i])
		} else {
			sig.Set(standquery.Result{})
		}
	}
}

func (sq *standQueryState) previewKey() sqPreviewKey {
	return sqPreviewKey{
		Table:       sq.table.Get(),
		UID:         sq.uidCol.Get(),
		Text:        sq.textCol.Get(),
		Service:     sq.svcCol.Get(),
		Intent:      sq.intentCol.Get(),
		Type:        sq.typeCol.Get(),
		Lang:        sq.langCol.Get(),
		DefaultLang: sq.lang.Get(),
		LangMap:     standquery.FormatValueMapText(standquery.ParseValueMapText(sq.langMapText.Get())),
	}
}

// sqLangValueMap parses the editable lang value-map text.
func (sq *standQueryState) sqLangValueMap() map[string]string {
	return standquery.ParseValueMapText(sq.langMapText.Peek())
}

// resolveLangCell resolves a lang column cell using the user's value map and
// built-in language lookup. Unresolvable non-empty cells are returned as-is so
// planning reports them as an unknown language.
func (sq *standQueryState) resolveLangCell(raw string, custom map[string]string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if code, ok := standquery.ResolveLang(raw, custom); ok {
		return code
	}
	return raw
}

func (sq *standQueryState) gatherConfig() standquery.Config {
	cfg := standquery.DefaultConfig()
	cfg.BaseURL = sq.baseURL.Peek()
	cfg.Model = sq.model.Peek()
	cfg.APIKey = sq.apiKey.Peek()
	cfg.Concurrency, _ = strconv.Atoi(strings.TrimSpace(sq.concurrency.Peek()))
	cfg.TimeoutSeconds, _ = strconv.Atoi(strings.TrimSpace(sq.timeout.Peek()))
	cfg.ProtocolPath = sq.protocolPath.Peek()
	cfg.Language = sq.lang.Peek()
	cfg.IgnoreEntity = sq.ignoreEntity.Peek()
	cfg.UIDColumn = sq.uidCol.Peek()
	cfg.TextColumn = sq.textCol.Peek()
	cfg.ServiceColumn = sq.svcCol.Peek()
	cfg.IntentColumn = sq.intentCol.Peek()
	cfg.TypeColumn = sq.typeCol.Peek()
	cfg.LangColumn = sq.langCol.Peek()
	cfg.LangValueMap = standquery.ParseValueMapText(sq.langMapText.Peek())
	cfg.Normalize()
	return cfg
}

func (sq *standQueryState) applyConfig(cfg standquery.Config) {
	sq.baseURL.Set(cfg.BaseURL)
	sq.model.Set(cfg.Model)
	sq.apiKey.Set(cfg.APIKey)
	sq.concurrency.Set(strconv.Itoa(cfg.Concurrency))
	sq.timeout.Set(strconv.Itoa(cfg.TimeoutSeconds))
	sq.protocolPath.Set(cfg.ProtocolPath)
	sq.lang.Set(NormalizeLangOrDe(cfg.Language))
	sq.ignoreEntity.Set(cfg.IgnoreEntity)
	sq.uidCol.Set(cfg.UIDColumn)
	sq.textCol.Set(cfg.TextColumn)
	sq.svcCol.Set(cfg.ServiceColumn)
	sq.intentCol.Set(cfg.IntentColumn)
	sq.typeCol.Set(cfg.TypeColumn)
	sq.langCol.Set(cfg.LangColumn)
	sq.langMapText.Set(standquery.FormatValueMapText(cfg.LangValueMap))
}

func NormalizeLangOrDe(lang string) string { return standquery.NormalizeLang(lang) }

func languageOptions() []string {
	codes := make([]string, len(standquery.Languages))
	for i, l := range standquery.Languages {
		codes[i] = l.Code
	}
	return codes
}

func languageOptionLabel(code string) string {
	return standquery.LanguageLabel(code) + " (" + code + ")"
}

func (a *App) sqSaveConfigQuiet() {
	dir := a.sqToolDir()
	if dir == "" {
		return
	}
	_ = standquery.SaveConfig(dir, a.sq.gatherConfig())
}

// ensureStandQuery loads config, protocol and the previous input table once.
func (a *App) ensureStandQuery() {
	sq := a.sq
	if sq.inited {
		return
	}
	sq.inited = true
	dir := a.sqToolDir()
	if dir != "" {
		if cfg, err := standquery.LoadConfig(dir); err == nil {
			sq.applyConfig(cfg)
		} else if a.c != nil {
			a.toastError("读取工具配置失败：" + err.Error())
		}
	}
	a.sqReloadProtocol()
	proj, err := store.LoadProject(store.StandQueryTool, store.DefaultProjectID)
	if err == nil && len(proj.Inputs) > 0 && strings.TrimSpace(proj.Inputs[0]) != "" {
		path := proj.Inputs[0]
		a.busy.Set(true)
		go func() {
			t, err := converter.Load(path)
			a.c.Post(func() {
				a.busy.Set(false)
				if err != nil {
					a.toastError("恢复输入表失败：" + err.Error())
					return
				}
				a.sqApplyTable(t)
				a.sqSaveProject(path)
			})
		}()
	}
}

func shortHash(h string) string {
	if len(h) > 12 {
		return h[:12] + "…"
	}
	return h
}

func (a *App) sqReloadProtocol() {
	sq := a.sq
	path := strings.TrimSpace(sq.protocolPath.Peek())
	p, err := standquery.LoadEffectiveProtocol(a.sqToolDir(), path)
	if err != nil {
		sq.protocol = nil
		sq.protocolErr = err.Error()
		sq.protocolState.Set("协议错误：" + err.Error())
		sq.protocolInfo.Set("协议错误：" + err.Error())
		return
	}
	sq.protocol = p
	sq.protocolErr = ""
	active := 0
	for name := range p.Services {
		active += p.ActiveIntentCount(name)
	}
	origin := p.SourceLabel()
	if p.Source == standquery.SourceExternal {
		origin += " " + p.SourcePath
	} else if p.Source == standquery.SourceImported {
		origin += " (" + filepath.Base(p.SourcePath) + ")"
	}
	sq.protocolState.Set(fmt.Sprintf("%s · %s · hash %s · %d 个 service · %d 个 active intent", origin, p.Schema, shortHash(p.Hash), len(p.Services), active))
	sq.protocolInfo.Set(fmt.Sprintf("来源：%s\nSchema：%s\nHash：%s\nServices：%d · active intents：%d", origin, p.Schema, p.Hash, len(p.Services), active))
}

// sqProtocolInfo returns the multi-line protocol summary shown in tooltips and settings.
func (a *App) sqProtocolInfo() string {
	return a.sq.protocolInfo.Get()
}

// sqImportProtocolFrom validates and imports a protocol file, then makes it
// the active protocol. Invalid files leave the current protocol untouched.
func (a *App) sqImportProtocolFrom(path string) error {
	if _, err := standquery.ImportProtocolFile(a.sqToolDir(), path); err != nil {
		return err
	}
	a.sq.protocolPath.Set("")
	a.sqReloadProtocol()
	a.sqSaveConfigQuiet()
	return nil
}

func (a *App) sqChooseImportProtocol() {
	if a.busy.Get() {
		return
	}
	a.busy.Set(true)
	parent := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   parent,
			Title:    "导入 intent_protocol.json",
			Multiple: false,
			Filters:  []mygo.FileFilter{{Name: "协议 JSON", Extensions: []string{"json"}}},
		})
		if err != nil || len(paths) == 0 {
			a.c.Post(func() {
				a.busy.Set(false)
				if err != nil {
					a.toastError("无法打开文件选择器：" + err.Error())
				}
			})
			return
		}
		if _, err := standquery.ImportProtocolFile(a.sqToolDir(), paths[0]); err != nil {
			msg := err.Error()
			a.c.Post(func() {
				a.busy.Set(false)
				a.toastError("导入协议失败：" + msg)
			})
			return
		}
		a.c.Post(func() {
			a.busy.Set(false)
			a.sq.protocolPath.Set("")
			a.sqReloadProtocol()
			a.sqSaveConfigQuiet()
			a.toast("已导入协议并生效")
		})
	}()
}

func (a *App) sqExportProtocolTo(path string) error {
	if a.sq.protocol == nil {
		return fmt.Errorf("当前没有生效的协议")
	}
	return standquery.ExportProtocol(a.sq.protocol, path)
}

func (a *App) sqChooseExportProtocol() {
	if a.busy.Get() {
		return
	}
	if a.sq.protocol == nil {
		a.toastError("当前没有生效的协议")
		return
	}
	p := a.sq.protocol
	a.busy.Set(true)
	parent := a.win
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      parent,
			Title:       "导出当前协议",
			DefaultPath: "intent_protocol.json",
			Filters:     []mygo.FileFilter{{Name: "协议 JSON", Extensions: []string{"json"}}},
		})
		if err != nil || path == "" {
			a.c.Post(func() {
				a.busy.Set(false)
				if err != nil {
					a.toastError("无法保存：" + err.Error())
				}
			})
			return
		}
		if filepath.Ext(path) == "" {
			path += ".json"
		}
		if err := standquery.ExportProtocol(p, path); err != nil {
			msg := err.Error()
			a.c.Post(func() {
				a.busy.Set(false)
				a.toastError("导出协议失败：" + msg)
			})
			return
		}
		a.c.Post(func() {
			a.busy.Set(false)
			a.toast("已导出当前协议：" + filepath.Base(path))
		})
	}()
}

func (a *App) sqRestoreBuiltinProtocol() {
	if err := standquery.RestoreBuiltinProtocol(a.sqToolDir()); err != nil {
		a.toastError("恢复内置协议失败：" + err.Error())
		return
	}
	a.sq.protocolPath.Set("")
	a.sqReloadProtocol()
	a.sqSaveConfigQuiet()
	if a.sq.protocol == nil {
		a.toastError("恢复内置协议失败：" + a.sq.protocolErr)
		return
	}
	a.toast("已恢复内置协议")
}

func (a *App) sqApplyTable(t *converter.Table) {
	sq := a.sq
	sq.table.Set(t)
	sq.clearResults()
	sq.progress.Set(sqProgress{})
	// type is never auto-selected; a new table starts unmapped until the
	// user picks a column manually.
	sq.typeCol.Set("")
	a.sqAutoMatchColumns(t)
	a.sqRefreshContexts()
	sq.confirmOpen.Set(false)
	if a.c != nil {
		a.sqSaveConfigQuiet()
	}
}

// sqRefreshContexts precomputes each row's canonical cumulative uid/text
// context for the preview and lets a mapping change show the right context.
func (a *App) sqRefreshContexts() {
	sq := a.sq
	t := sq.table.Peek()
	if t == nil || len(t.Rows) == 0 {
		sq.contextTexts = nil
		return
	}
	textIdx := t.Column(sq.textCol.Peek())
	if textIdx < 0 {
		sq.contextTexts = nil
		return
	}
	uidIdx := t.Column(sq.uidCol.Peek())
	rows := make([]standquery.RowInput, len(t.Rows))
	for i, row := range t.Rows {
		rows[i] = standquery.RowInput{
			UID:  cellAt(row, uidIdx),
			Text: cellAt(row, textIdx),
		}
	}
	contexts := standquery.BuildContexts(rows)
	texts := make([]string, len(contexts))
	for i, ctx := range contexts {
		if ctx.Err == "" {
			texts[i] = standquery.RenderMessages(ctx.Turns)
		}
	}
	sq.contextTexts = texts
}

func (a *App) sqMissingRequiredMapping(t *converter.Table, key sqPreviewKey) []string {
	var missing []string
	for _, req := range []struct{ label, name string }{
		{"text", key.Text},
		{"service", key.Service},
		{"intent", key.Intent},
	} {
		name := strings.TrimSpace(req.name)
		if name == "" {
			missing = append(missing, req.label)
		} else if t.Column(name) < 0 {
			missing = append(missing, fmt.Sprintf("%s（列 %q 不存在）", req.label, name))
		}
	}
	return missing
}

// sqPreviewBody renders the live preview table for the current input table
// and column mapping. It rebuilds only when sqPreviewKey changes; result
// updates drive per-row signals inside the mounted cells.
func (a *App) sqPreviewBody(key sqPreviewKey) {
	sq := a.sq
	t := key.Table
	if t == nil || len(t.Fields) == 0 {
		sq.previewRows = nil
		sq.contextTexts = nil
		sq.rowResults = nil
		sq.previewTable = nil
		return
	}
	missing := a.sqMissingRequiredMapping(t, key)
	if len(missing) > 0 {
		sq.previewRows = nil
		sq.contextTexts = nil
		sq.rowResults = nil
		sq.previewTable = nil
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
			ui.Column().Style(s.Gap(6), s.Align(s.Center), s.MaxWidth(520)).Children(func() {
				ui.Text("请先完成必需列映射：text、service、intent").Style(s.FontSize(12.5), s.FontWeight(s.Semibold))
				ui.Text("缺少："+strings.Join(missing, "、")+"。uid、type、lang 可选；映射完成后这里会实时预览每行上下文与结果占位。").Style(hintStyle, s.TextAlign(s.Center))
			})
		})
		return
	}
	col := func(name string) int {
		if strings.TrimSpace(name) == "" {
			return -1
		}
		return t.Column(name)
	}
	uidIdx, textIdx, svcIdx, intentIdx, typeIdx, langIdx := col(key.UID), col(key.Text), col(key.Service), col(key.Intent), col(key.Type), col(key.Lang)
	langMap := sq.sqLangValueMap()
	rows := make([]standquery.RowInput, len(t.Rows))
	for i, row := range t.Rows {
		rows[i] = standquery.RowInput{
			UID:     cellAt(row, uidIdx),
			Text:    cellAt(row, textIdx),
			Service: cellAt(row, svcIdx),
			Intent:  cellAt(row, intentIdx),
			Type:    cellAt(row, typeIdx),
			Lang:    sq.resolveLangCell(cellAt(row, langIdx), langMap),
		}
	}
	contexts := standquery.BuildContexts(rows)
	previewRows := make([]sqPreviewRow, len(rows))
	contextTexts := make([]string, len(rows))
	for i := range rows {
		contextText := ""
		if contexts[i].Err == "" {
			contextText = standquery.RenderMessages(contexts[i].Turns)
		}
		contextTexts[i] = contextText
		previewRows[i] = sqPreviewRow{
			UID:     rows[i].UID,
			Text:    rows[i].Text,
			Service: rows[i].Service,
			Intent:  rows[i].Intent,
			Type:    rows[i].Type,
			Lang:    rows[i].Lang,
			Context: contextText,
		}
	}
	sigs := make([]*ui.Signal[standquery.Result], len(rows))
	for i := range sigs {
		var init standquery.Result
		if i < len(sq.resultData) {
			init = sq.resultData[i]
		}
		sigs[i] = ui.NewSignalFunc[standquery.Result](init, nil)
	}
	sq.previewRows = previewRows
	sq.contextTexts = contextTexts
	sq.rowResults = sigs

	if len(previewRows) == 0 {
		sq.previewTable = nil
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
			ui.Text("输入表没有数据行").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
		})
		return
	}
	items := make([]int, len(previewRows))
	for i := range items {
		items[i] = i
	}
	cols := sqPreviewColumns()
	mutedCell := func(v string, size float32) {
		if strings.TrimSpace(v) == "" {
			ui.Text("—").Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted))
			return
		}
		ui.Text(v).Style(s.FontSize(size), s.SingleLine(true)).Tooltip(v)
	}
	tbl := ui.Table(items, func(i int) int { return i }, cols, func(i, col int) {
		row := previewRows[i]
		resSig := sigs[i]
		switch col {
		case 0:
			ui.Text(strconv.Itoa(i+1)).Style(monoStyle, s.TextColor(s.Palette.TextMuted))
		case 1:
			mutedCell(row.UID, 11)
		case 2:
			mutedCell(row.Text, 11)
		case 3:
			if strings.TrimSpace(row.Context) == "" {
				ui.Text("—").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			} else {
				ui.Text(row.Context).Style(s.FontSize(11), s.MaxLines(2)).Tooltip(row.Context)
			}
		case 4:
			mutedCell(row.Lang, 11)
		case 5:
			mutedCell(row.Service, 11)
		case 6:
			mutedCell(row.Intent, 11)
		case 7:
			mutedCell(row.Type, 11)
		case 8:
			ui.Text(func() string {
				v := resSig.Get().StandQuery
				if strings.TrimSpace(v) == "" {
					return "—"
				}
				return v
			}).Style(s.FontSize(11.5), s.SingleLine(true), s.Dynamic(func() s.Attr {
				if strings.TrimSpace(resSig.Get().StandQuery) == "" {
					return s.Of(s.TextColor(s.Palette.TextMuted))
				}
				return s.Of()
			})).Tooltip(func() string { return resSig.Get().StandQuery })
		case 9:
			ui.Text(func() string {
				v := resSig.Get().Type
				if v == "" {
					return "—"
				}
				return v
			}).Style(s.FontSize(11), s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
		case 10:
			ui.Text(func() string {
				label := resSig.Get().Status
				if label == "" {
					label = "待生成"
				}
				return statusLabelZh(label)
			}).Style(s.FontSize(11), s.SingleLine(true)).Style(s.Dynamic(func() s.Attr {
				status := resSig.Get().Status
				switch status {
				case standquery.StatusOK:
					return s.Of(s.TextColor(s.Palette.Success))
				case standquery.StatusRepaired:
					return s.Of(s.TextColor(s.Palette.Warning))
				case standquery.StatusFailed:
					return s.Of(s.TextColor(s.Palette.Danger))
				case standquery.StatusGenerating:
					return s.Of(s.TextColor(s.Palette.Accent))
				default:
					return s.Of(s.TextColor(s.Palette.TextMuted))
				}
			})).Tooltip(func() string {
				if v := resSig.Get().Status; v != "" {
					if v == standquery.StatusGenerating {
						return "生成中"
					}
					return v
				}
				return "待生成"
			})
		case 11:
			ui.Text(func() string {
				r := resSig.Get()
				if len(r.Issues) == 0 {
					return "—"
				}
				return strings.Join(r.Issues, "；")
			}).Style(s.FontSize(11), s.SingleLine(true)).Style(s.Dynamic(func() s.Attr {
				if resSig.Get().Status == standquery.StatusFailed {
					return s.Of(s.TextColor(s.Palette.Danger))
				}
				return s.Of(s.TextColor(s.Palette.TextMuted))
			})).Tooltip(func() string { return strings.Join(resSig.Get().Issues, "\n") })
		}
	}).RowHeight(44).VirtualColumns().RowLabel(func(i int) string {
		return fmt.Sprintf("第 %d 行", i+1)
	}).Label("stand_query 结果预览").Style(s.Width(s.Fill), s.Grow(1))
	sq.previewTable = tbl
}

// sqPreviewColumns is the result table's column layout:
// # | uid | text | 输入上下文 | lang | service | intent | type | stand_query | type（结果） | status | issues
func sqPreviewColumns() []ui.TableColumn {
	return []ui.TableColumn{
		{Title: "#", Width: 44, RowHeader: true, Fixed: true, Frozen: true},
		{Title: "uid", ID: "uid", Width: 90, MinWidth: 56},
		{Title: "text", ID: "text", Width: 180, MinWidth: 80},
		{Title: "输入上下文", ID: "context", Width: 230, MinWidth: 120},
		{Title: "lang", ID: "lang", Width: 78, MinWidth: 56},
		{Title: "service", ID: "service", Width: 110, MinWidth: 70},
		{Title: "intent", ID: "intent", Width: 130, MinWidth: 80},
		{Title: "type", ID: "input_type", Width: 84, MinWidth: 56},
		{Title: "stand_query", ID: "stand_query", Width: 280, MinWidth: 160},
		{Title: "type（结果）", ID: "result_type", Width: 92, MinWidth: 70},
		{Title: "status", ID: "status", Width: 88, MinWidth: 72},
		{Title: "issues", ID: "issues", Width: 260, MinWidth: 120},
	}
}

func normalizeColumnName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	repl := strings.NewReplacer("_", "", "-", "", " ", "", "（", "", "）", "", "(", "", ")", "")
	return repl.Replace(s)
}

func matchColumn(fields []converter.Field, aliases ...string) string {
	wanted := map[string]bool{}
	for _, a := range aliases {
		wanted[normalizeColumnName(a)] = true
	}
	for _, f := range fields {
		if wanted[normalizeColumnName(f.Name)] {
			return f.Name
		}
	}
	return ""
}

func (a *App) sqAutoMatchColumns(t *converter.Table) {
	if t == nil || len(t.Fields) == 0 {
		return
	}
	sq := a.sq
	assign := func(sig *ui.Signal[string], aliases ...string) {
		cur := sig.Peek()
		if cur != "" && t.Column(cur) >= 0 {
			return
		}
		matched := matchColumn(t.Fields, aliases...)
		if matched == "" {
			matched = ""
		}
		sig.Set(matched)
	}
	assign(sq.uidCol, "uid", "user_id", "userid", "会话id", "会话编号")
	assign(sq.textCol, "text", "text对比环境", "text_1对比环境", "用户文本", "用户话语", "文本")
	assign(sq.svcCol, "service", "service标注", "服务")
	assign(sq.intentCol, "intent", "intent标注", "意图")
	// type is intentionally not auto-matched: it defaults to unmapped and is
	// chosen manually by the user.
	assign(sq.langCol, "lang", "language", "语种", "语言")
}

func (a *App) sqSaveProject(path string) {
	p := store.Project{ID: store.DefaultProjectID, Name: "stand_query 生成", Tool: store.StandQueryTool}
	if strings.TrimSpace(path) != "" {
		p.Inputs = []string{path}
	}
	_ = store.SaveProject(store.StandQueryTool, p)
	_ = store.SaveWorkspace(store.StandQueryTool, store.Workspace{ActiveProject: store.DefaultProjectID, Tab: 1})
}

// sqChooseImport asks for an input table and loads it into the stand_query tool.
func (a *App) sqChooseImport() {
	if a.busy.Get() {
		return
	}
	a.busy.Set(true)
	parent := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   parent,
			Title:    "打开输入表",
			Multiple: false,
			Filters: []mygo.FileFilter{
				{Name: "表格与 JSON", Extensions: []string{"xlsx", "xlsm", "xltx", "xls", "csv", "tsv", "txt", "jsonl", "ndjson", "json"}},
				{Name: "Excel 工作簿", Extensions: []string{"xlsx", "xlsm", "xltx", "xls"}},
				{Name: "CSV / TSV", Extensions: []string{"csv", "tsv", "txt"}},
				{Name: "JSON Lines", Extensions: []string{"jsonl", "ndjson", "json"}},
			},
		})
		if err != nil || len(paths) == 0 {
			a.c.Post(func() {
				a.busy.Set(false)
				if err != nil {
					a.toastError("无法打开文件选择器：" + err.Error())
				}
			})
			return
		}
		a.loadSQPaths(paths)
	}()
}

func (a *App) sqImportPaths(paths []string) {
	if a.busy.Get() || len(paths) == 0 {
		return
	}
	a.busy.Set(true)
	go a.loadSQPaths(paths)
}

// loadSQPaths must run with busy already true.
func (a *App) loadSQPaths(paths []string) {
	tables := make([]*converter.Table, 0, len(paths))
	for _, path := range paths {
		t, err := converter.Load(path)
		if err != nil {
			msg := err.Error()
			a.c.Post(func() {
				a.busy.Set(false)
				a.toastError("导入失败：" + msg)
			})
			return
		}
		tables = append(tables, t)
	}
	t := converter.MergeTables(tables)
	first := paths[0]
	a.c.Post(func() {
		a.busy.Set(false)
		a.sqApplyTable(t)
		a.sqSaveProject(first)
		a.toast(fmt.Sprintf("已导入 %d 行 · %d 列 · 请检查列映射", len(t.Rows), len(t.Fields)))
	})
}

func (a *App) sqColumnIndexes() (uid, text, svc, intent, typ, lang int, err error) {
	t := a.sq.table.Peek()
	if t == nil || len(t.Fields) == 0 {
		return 0, 0, 0, 0, 0, 0, fmt.Errorf("请先打开输入表")
	}
	col := func(name string, required bool, label string) (int, error) {
		if name == "" {
			if required {
				return -1, fmt.Errorf("请先映射 %s 列", label)
			}
			return -1, nil
		}
		idx := t.Column(name)
		if idx < 0 {
			if required {
				return -1, fmt.Errorf("%s 列 %q 不在当前表中", label, name)
			}
			return -1, nil
		}
		return idx, nil
	}
	if uid, err = col(a.sq.uidCol.Peek(), false, "uid"); err != nil {
		return
	}
	if text, err = col(a.sq.textCol.Peek(), true, "text"); err != nil {
		return
	}
	if svc, err = col(a.sq.svcCol.Peek(), true, "service"); err != nil {
		return
	}
	if intent, err = col(a.sq.intentCol.Peek(), true, "intent"); err != nil {
		return
	}
	if typ, err = col(a.sq.typeCol.Peek(), false, "type"); err != nil {
		return
	}
	if lang, err = col(a.sq.langCol.Peek(), false, "lang"); err != nil {
		return
	}
	return
}

func cellAt(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return row[idx]
}

func (a *App) sqBuildRows() ([]standquery.RowInput, error) {
	t := a.sq.table.Peek()
	uid, text, svc, intent, typ, lang, err := a.sqColumnIndexes()
	if err != nil {
		return nil, err
	}
	langMap := a.sq.sqLangValueMap()
	rows := make([]standquery.RowInput, len(t.Rows))
	for i, row := range t.Rows {
		rows[i] = standquery.RowInput{
			UID:     cellAt(row, uid),
			Text:    cellAt(row, text),
			Service: cellAt(row, svc),
			Intent:  cellAt(row, intent),
			Type:    cellAt(row, typ),
			Lang:    a.sq.resolveLangCell(cellAt(row, lang), langMap),
		}
	}
	return rows, nil
}

func (a *App) sqRequestStart(clearCache bool) {
	sq := a.sq
	if sq.running.Peek() {
		return
	}
	dir := a.sqToolDir()
	if dir != "" {
		_ = standquery.SaveConfig(dir, sq.gatherConfig())
	}
	if sq.protocol == nil {
		a.sqReloadProtocol()
	}
	if sq.protocol == nil {
		a.toastError("协议加载失败：" + sq.protocolErr)
		return
	}
	cfg := sq.gatherConfig()
	if strings.TrimSpace(cfg.APIKey) == "" {
		a.toastError("请先在工具设置中填写 API Key")
		sq.settingsOpen.Set(true)
		return
	}
	rows, err := a.sqBuildRows()
	if err != nil {
		a.toastError(err.Error())
		return
	}
	a.sqRefreshContexts()
	plan := standquery.BuildPlan(sq.protocol, rows, cfg.Language, cfg.IgnoreEntity)
	calls := 0
	hits := 0
	var cache *standquery.Cache
	if !clearCache {
		cache, _ = standquery.OpenCache(dir)
	}
	for i, rp := range plan.Rows {
		if rp.Action != standquery.ActionCall {
			continue
		}
		rowLang := strings.TrimSpace(rows[i].Lang)
		if rowLang == "" {
			rowLang = cfg.Language
		}
		key := standquery.CacheKey(rp.Context, strings.TrimSpace(rows[i].Service), strings.TrimSpace(rows[i].Intent), rp.Type, standquery.NormalizeLang(rowLang), sq.protocol.Hash, cfg.Model, cfg.IgnoreEntity)
		if cache != nil {
			if _, ok := cache.Get(key); ok {
				hits++
				continue
			}
		}
		calls++
	}
	sq.pendingRows = rows
	sq.pendingTable = sq.table.Peek()
	sq.pendingPath = ""
	if sq.pendingTable != nil {
		sq.pendingPath = sq.pendingTable.Path
	}
	sq.pendingConfig = cfg
	sq.pendingPlan = plan
	sq.pendingClearCache = clearCache
	sq.plan.Set(sqPlanInfo{
		Total:       plan.Total,
		Skipped:     plan.Skipped,
		Calls:       calls,
		CacheHits:   hits,
		Model:       cfg.Model,
		Concurrency: cfg.Concurrency,
	})
	sq.confirmOpen.Set(true)
}

func (a *App) sqConfirmStart() {
	sq := a.sq
	sq.confirmOpen.Set(false)
	if sq.running.Peek() || sq.protocol == nil || sq.pendingTable == nil {
		return
	}
	if sq.pendingClearCache {
		_ = standquery.ClearCache(a.sqToolDir())
		sq.pendingClearCache = false
	}
	cfg := sq.pendingConfig
	p := sq.protocol
	rows := sq.pendingRows
	table := sq.pendingTable
	path := sq.pendingPath
	dir := a.sqToolDir()
	cache, _ := standquery.OpenCache(dir)
	ctx, cancel := context.WithCancel(context.Background())
	sq.cancelMu.Lock()
	sq.cancel = cancel
	sq.cancelMu.Unlock()
	sq.resultData = make([]standquery.Result, len(rows))
	sq.syncRowResults()
	sq.progress.Set(sqProgress{Total: len(rows), Running: true})
	sq.running.Set(true)
	started := time.Now()
	client := standquery.NewClient(standquery.ClientConfig{
		BaseURL: cfg.BaseURL,
		Model:   cfg.Model,
		APIKey:  cfg.APIKey,
		Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
	})
	go func() {
		results := standquery.Run(ctx, p, rows, standquery.RunOptions{
			DefaultLang:  cfg.Language,
			IgnoreEntity: cfg.IgnoreEntity,
			Model:        cfg.Model,
			Client:       client,
			Cache:        cache,
			Concurrency:  cfg.Concurrency,
			OnRowStart: func(index int) {
				a.c.Post(func() {
					a.sqOnRowStart(index)
				})
			},
			OnResult: func(index int, res standquery.Result, done, total int) {
				a.c.Post(func() {
					a.sqOnResult(index, res, done, total)
				})
			},
		})
		a.c.Post(func() {
			a.sqFinish(results, started, table, path)
		})
	}()
}

// sqOnRowStart marks a row as in-flight ("生成中") while its model call runs.
func (a *App) sqOnRowStart(index int) {
	sq := a.sq
	if index >= 0 && index < len(sq.rowResults) {
		sq.rowResults[index].Set(standquery.Result{Status: standquery.StatusGenerating})
	}
}

func (a *App) sqOnResult(index int, res standquery.Result, done, total int) {
	sq := a.sq
	if index >= 0 && index < len(sq.resultData) {
		sq.resultData[index] = res
	}
	if index >= 0 && index < len(sq.rowResults) {
		sq.rowResults[index].Set(res)
	}
	p := sq.progress.Peek()
	p.Done = done
	if p.Total == 0 {
		p.Total = total
	}
	p.Running = true
	switch res.Status {
	case standquery.StatusOK:
		p.OK++
	case standquery.StatusRepaired:
		p.Repaired++
	case standquery.StatusSkipped:
		p.Skipped++
	default:
		p.Failed++
	}
	sq.progress.Set(p)
}

// sqPublishResults pushes the current resultData into the per-row signals
// without rebuilding the table, so scroll position is preserved.
func (a *App) sqPublishResults() {
	sq := a.sq
	if len(sq.resultData) == 0 {
		sq.clearResults()
		return
	}
	sq.syncRowResults()
}

func (a *App) sqFinish(results []standquery.Result, started time.Time, table *converter.Table, inputPath string) {
	sq := a.sq
	sq.resultData = make([]standquery.Result, len(results))
	copy(sq.resultData, results)
	a.sqPublishResults()
	canceled := false
	sq.cancelMu.Lock()
	if sq.cancel != nil {
		sq.cancel()
		sq.cancel = nil
	}
	sq.cancelMu.Unlock()
	prog := sqProgress{Total: len(results)}
	issuesRows := 0
	for _, r := range results {
		switch r.Status {
		case standquery.StatusOK:
			prog.OK++
		case standquery.StatusRepaired:
			prog.Repaired++
		case standquery.StatusSkipped:
			prog.Skipped++
		default:
			prog.Failed++
			if len(r.Issues) == 1 && r.Issues[0] == "已取消" {
				canceled = true
			}
		}
		if len(r.Issues) > 0 {
			issuesRows++
		}
	}
	prog.Done = len(results)
	prog.Running = false
	prog.Canceled = canceled
	sq.progress.Set(prog)
	sq.running.Set(false)

	status := "ok"
	if len(results) > 0 && prog.Failed == len(results) {
		status = "failed"
	} else if canceled || prog.Failed > 0 {
		status = "partial"
	}
	run := store.Run{
		Project:    store.DefaultProjectID,
		Tool:       store.StandQueryTool,
		Status:     status,
		StartedAt:  started,
		FinishedAt: time.Now(),
		Items: []store.RunItem{{
			Inputs: []string{inputPath},
			Rows:   len(results),
			Issues: issuesRows,
		}},
	}
	_ = store.SaveRun(store.StandQueryTool, run)
	if canceled {
		a.toast("已取消生成，保留已完成的行")
		return
	}
	a.toast(fmt.Sprintf("生成完成：成功 %d（修复 %d）· 失败 %d · 跳过 %d", prog.OK, prog.Repaired, prog.Failed, prog.Skipped))
}

func (a *App) sqCancelRun() {
	sq := a.sq
	if !sq.running.Peek() {
		return
	}
	sq.cancelMu.Lock()
	if sq.cancel != nil {
		sq.cancel()
	}
	sq.cancelMu.Unlock()
	p := sq.progress.Peek()
	p.Canceled = true
	sq.progress.Set(p)
}

func (a *App) sqChooseExport() {
	sq := a.sq
	if sq.running.Peek() {
		a.toastError("生成进行中，请等待完成或取消后再导出")
		return
	}
	if sq.table.Peek() == nil || len(sq.table.Peek().Fields) == 0 {
		a.toastError("请先打开输入表")
		return
	}
	if len(sq.resultData) == 0 {
		a.toastError("请先生成 stand_query")
		return
	}
	t := sq.table.Peek()
	results := append([]standquery.Result(nil), sq.resultData...)
	headers := make([]string, len(t.Fields))
	for i, f := range t.Fields {
		headers[i] = f.Name
	}
	rows := t.Rows
	base := strings.TrimSuffix(t.Name, filepath.Ext(t.Name))
	if base == "" {
		base = "结果"
	}
	defaultPath := base + "_stand_query.xlsx"
	if t.Path != "" {
		defaultPath = filepath.Join(filepath.Dir(t.Path), defaultPath)
	}
	parent := a.win
	inputPath := t.Path
	a.busy.Set(true)
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      parent,
			Title:       "导出 stand_query 结果",
			DefaultPath: defaultPath,
			Filters: []mygo.FileFilter{
				{Name: "Excel 工作簿", Extensions: []string{"xlsx"}},
				{Name: "CSV", Extensions: []string{"csv"}},
				{Name: "JSON Lines", Extensions: []string{"jsonl"}},
			},
		})
		if err != nil || path == "" {
			a.c.Post(func() {
				a.busy.Set(false)
				if err != nil {
					a.toastError("无法保存：" + err.Error())
				}
			})
			return
		}
		if filepath.Ext(path) == "" {
			path += ".xlsx"
		}
		err = standquery.Export(path, headers, rows, results)
		if err == nil {
			failed, issueRows := 0, 0
			for _, r := range results {
				if r.Status == standquery.StatusFailed {
					failed++
				}
				if len(r.Issues) > 0 {
					issueRows++
				}
			}
			status := "ok"
			if len(results) > 0 && failed == len(results) {
				status = "failed"
			} else if failed > 0 {
				status = "partial"
			}
			_ = store.SaveRun(store.StandQueryTool, store.Run{
				Project:    store.DefaultProjectID,
				Tool:       store.StandQueryTool,
				Status:     status,
				StartedAt:  time.Now(),
				FinishedAt: time.Now(),
				Items:      []store.RunItem{{Inputs: []string{inputPath}, Output: path, Rows: len(results), Issues: issueRows}},
			})
		}
		a.c.Post(func() {
			a.busy.Set(false)
			if err != nil {
				a.toastError("导出失败：" + err.Error())
				return
			}
			a.c.ToastAction(fmt.Sprintf("已导出 %s", filepath.Base(path)), "在文件夹中显示", func() {
				mygo.Shell.ShowItemInFolder(path)
			})
		})
	}()
}

// sqExportTo is the synchronous export path used by tests and headless callers.
func (a *App) sqExportTo(path string) error {
	sq := a.sq
	t := sq.table.Peek()
	if t == nil {
		return fmt.Errorf("没有输入表")
	}
	if len(sq.resultData) == 0 {
		return fmt.Errorf("还没有生成结果")
	}
	headers := make([]string, len(t.Fields))
	for i, f := range t.Fields {
		headers[i] = f.Name
	}
	return standquery.Export(path, headers, t.Rows, sq.resultData)
}

func (a *App) sqSaveSettings() {
	sq := a.sq
	cfg := sq.gatherConfig()
	sq.applyConfig(cfg)
	dir := a.sqToolDir()
	if dir != "" {
		if err := standquery.SaveConfig(dir, cfg); err != nil {
			a.toastError("保存配置失败：" + err.Error())
			return
		}
	}
	a.sqReloadProtocol()
	if sq.protocol == nil {
		a.toastError("已保存配置，但" + sq.protocolState.Peek())
	} else {
		a.toast("工具设置已保存")
	}
	sq.settingsOpen.Set(false)
}

func (a *App) sqOnMappingChanged() {
	a.sqRefreshContexts()
	a.sqSaveConfigQuiet()
}

// standQueryView is the whole page of the stand_query tool.
func (a *App) standQueryView() {
	sq := a.sq
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10), s.Gap(10), s.Background(s.Palette.Background)).Children(func() {
		// Header / actions.
		ui.Column().Style(panelStyle, s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Padding(10, 12), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Text("stand_query 生成").Style(s.FontSize(14), s.FontWeight(s.Semibold))
				ui.Text(func() string { return sq.protocolState.Get() }).Style(s.FontSize(10.5), s.SingleLine(true), s.MaxWidth(420)).Style(s.Dynamic(func() s.Attr {
					if strings.HasPrefix(sq.protocolState.Get(), "协议错误") {
						return s.Of(s.TextColor(s.Palette.Danger))
					}
					return s.Of(s.TextColor(s.Palette.TextMuted))
				})).Tooltip(func() string { return a.sqProtocolInfo() })
				ui.Spacer()
				ui.Button("").Label("工具设置").Style(tableActionStyle).OnClick(func() { sq.settingsOpen.Set(true) }).Children(func() {
					ui.Icon(iconGear).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
					ui.Text("工具设置")
				})
				ui.Button("").Label("重新生成").Style(tableActionStyle).Disabled(func() bool { return sq.running.Get() }).OnClick(func() { a.sqRequestStart(true) }).Children(func() {
					ui.Icon(iconRefresh).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
					ui.Text("重新生成")
				})
				ui.PrimaryButton("").Label("开始生成").Style(s.Height(28), s.Padding(4, 12), s.FontSize(11.5)).Disabled(func() bool { return sq.running.Get() || a.busy.Get() }).OnClick(func() { a.sqRequestStart(false) }).Children(func() {
					ui.Icon(iconPlay).Style(s.Width(13), s.Height(13))
					ui.Text("开始生成")
				})
				ui.Show(func() bool { return sq.running.Get() }, func() {
					ui.Button("").Label("取消生成").Style(tableActionStyle).OnClick(a.sqCancelRun).Children(func() {
						ui.Icon(iconClose).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
						ui.Text("取消生成")
					})
				})
			})
			ui.Divider()
			// Mapping row. DynamicOn rebuilds the choices when a table is loaded.
			ui.DynamicOn(sq.table.Get, func(_ *converter.Table) {
				ui.Column().Style(s.Padding(8, 12, 10, 12), s.Gap(6)).Children(func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
						ui.Text("列映射").Style(s.FontSize(11.5), s.FontWeight(s.Semibold))
						ui.Text("同一 uid 的多行按顺序拼接 text 作为多轮上下文（uid 留空则每行独立单轮）；text / service / intent 必填；lang、uid、type 可选（type 默认不选）").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
					})
					ui.Text("lang 列支持裸值（de、de-DE、德语、German）和 &language=xx_XX 自定义参数；自定义列值映射在「工具设置」中编辑。").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
					var opts []string
					opts = append(opts, "")
					if t := sq.table.Get(); t != nil {
						for _, f := range t.Fields {
							opts = append(opts, f.Name)
						}
					}
					colSelect := func(label string, sig *ui.Signal[string], required bool) {
						cur := sig.Peek()
						list := append([]string(nil), opts...)
						found := false
						for _, o := range list {
							if o == cur {
								found = true
								break
							}
						}
						if !found {
							list = append(list, cur)
						}
						ui.Column().Style(s.Gap(2)).Children(func() {
							ui.Text(label).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
							ui.SelectNamed(sig, list, func(v string) string {
								if v == "" {
									if required {
										return "（请选择）"
									}
									return "（未映射）"
								}
								return v
							}).Label(label).Style(inputStyle, s.Width(140), s.MinWidth(0)).OnChange(a.sqOnMappingChanged)
						})
					}
					ui.Row().Style(s.Gap(10), s.Align(s.End), s.Wrap(true)).Children(func() {
						colSelect("lang 列（可选）", sq.langCol, false)
						colSelect("uid 列（拼接上下文）", sq.uidCol, false)
						colSelect("text 列（必填）", sq.textCol, true)
						colSelect("service 列（必填）", sq.svcCol, true)
						colSelect("intent 列（必填）", sq.intentCol, true)
						colSelect("type 列（可选）", sq.typeCol, false)
						ui.Column().Style(s.Gap(2)).Children(func() {
							ui.Text("默认语言").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
							ui.SelectNamed(sq.lang, languageOptions(), languageOptionLabel).Label("默认语言").Style(inputStyle, s.Width(150)).OnChange(a.sqOnMappingChanged)
						})
					})
				})
			})
		})

		// Empty state or results workspace.
		ui.Show(func() bool { return sq.table.Get() == nil || len(sq.table.Get().Fields) == 0 }, func() {
			ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface), s.Radius(11)).Children(func() {
				ui.Column().Style(s.Gap(10), s.Align(s.Center), s.MaxWidth(420)).Children(func() {
					ui.Text("从一张表格开始").Style(s.FontSize(17), s.FontWeight(s.Semibold))
					ui.Text("打开含 uid、text、service、intent（可选 type、lang）列的 Excel / CSV / JSONL 表，按 uid 拼接 text 上下文，逐行生成 stand_query 并做确定性校验。").Style(hintStyle, s.TextAlign(s.Center))
					ui.PrimaryButton("打开输入表").Style(s.Height(34), s.Padding(6, 16)).Disabled(a.busy).OnClick(a.sqChooseImport)
				})
			})
		}, func() {
			a.sqResultPanel()
		})
	})
}

func (a *App) sqResultPanel() {
	sq := a.sq
	ui.Column().Style(panelStyle, s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Row().Style(panelHeadStyle, s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
			ui.Text("生成进度").Style(s.FontSize(13), s.FontWeight(s.Semibold))
			ui.Text(func() string {
				p := sq.progress.Get()
				if p.Total == 0 {
					t := sq.table.Get()
					if t == nil {
						return "未加载输入表"
					}
					return fmt.Sprintf("%d 行待生成", len(t.Rows))
				}
				return fmt.Sprintf("完成 %d/%d · 成功 %d · 修复 %d · 失败 %d · 跳过 %d", p.Done, p.Total, p.OK, p.Repaired, p.Failed, p.Skipped)
			}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.ProgressBar(func() float64 {
				p := sq.progress.Get()
				if p.Total == 0 {
					return 0
				}
				return float64(p.Done) / float64(p.Total)
			}).Style(s.Width(140), s.Height(8))
			ui.Show(func() bool {
				p := sq.progress.Get()
				return p.Running || p.Canceled
			}, func() {
				ui.Text(func() string {
					p := sq.progress.Get()
					if p.Running && p.Canceled {
						return "正在取消…"
					}
					if p.Running {
						return "生成中…"
					}
					return "已取消"
				}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
			ui.Spacer()
			ui.Text(func() string {
				return fmt.Sprintf("模型 %s · 并发 %s", sq.model.Get(), sq.concurrency.Get())
			}).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
		})
		ui.DynamicOn(func() sqPreviewKey { return sq.previewKey() }, func(key sqPreviewKey) {
			a.sqPreviewBody(key)
		})
	})
}

func statusLabelZh(status string) string {
	switch status {
	case standquery.StatusGenerating:
		return "生成中"
	case standquery.StatusOK:
		return "成功"
	case standquery.StatusRepaired:
		return "已修复"
	case standquery.StatusFailed:
		return "失败"
	case standquery.StatusSkipped:
		return "跳过"
	default:
		return status
	}
}

func (a *App) standQueryDialogs() {
	sq := a.sq
	ui.Dialog(sq.settingsOpen, func(panel ui.Element) {
		panel.Label("stand_query 工具设置").Style(s.Width(520), s.Padding(18))
		ui.Column().Style(s.Gap(9)).Children(func() {
			ui.Text("LLM 与协议设置").Style(s.FontSize(15), s.FontWeight(s.Semibold))
			ui.Text("配置保存在应用数据目录 tools/stand-query/config.json，API Key 只保存在本机。").Style(hintStyle)
			ui.Column().Style(s.Gap(6)).Children(func() {
				ui.Text("Base URL（OpenAI 兼容）").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				ui.TextInput(sq.baseURL).Placeholder("https://api.deepseek.com/v1").Label("Base URL").Style(s.Width(s.Fill))
				ui.Text("模型").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				ui.TextInput(sq.model).Placeholder("deepseek-flash").Label("模型").Style(s.Width(s.Fill))
				ui.Text("API Key").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				ui.TextInput(sq.apiKey).Password(true).Placeholder("sk-...").Label("API Key").Style(s.Width(s.Fill))
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
						ui.Text("并发数（1–16）").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						ui.TextInput(sq.concurrency).Placeholder("4").Label("并发数").Style(s.Width(s.Fill))
					})
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
						ui.Text("超时（秒）").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						ui.TextInput(sq.timeout).Placeholder("60").Label("超时").Style(s.Width(s.Fill))
					})
				})
				ui.Text("协议文件路径（留空使用已导入协议或内置快照）").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				ui.TextInput(sq.protocolPath).Placeholder("例如 D:/.../intent_protocol.json").Label("协议文件路径").Style(s.Width(s.Fill))
				ui.Column().Style(cardStyle, s.Gap(5)).Children(func() {
					ui.Text(func() string { return sq.protocolInfo.Get() }).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Wrap(true)).Selectable()
					ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
						ui.Button("导入协议…").Style(s.Height(28), s.FontSize(11.5)).Disabled(a.busy).OnClick(a.sqChooseImportProtocol)
						ui.Button("导出协议…").Style(s.Height(28), s.FontSize(11.5)).Disabled(a.busy).OnClick(a.sqChooseExportProtocol)
						ui.Button("恢复内置协议").Style(s.Height(28), s.FontSize(11.5)).Disabled(a.busy).OnClick(a.sqRestoreBuiltinProtocol)
					})
				})
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text("默认语言").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					ui.SelectNamed(sq.lang, languageOptions(), languageOptionLabel).Label("默认语言设置").Style(inputStyle, s.Width(180))
					ui.Checkbox(sq.ignoreEntity, "默认允许槽值不在原文（可被行级覆盖）").Style(s.FontSize(10.5))
				})
				ui.Column().Style(s.Gap(3)).Children(func() {
					ui.Text("lang 列值映射（原值=目标语种/中文名，每行一条；也支持 Tab 或逗号分隔；支持 &language=... 参数中的 language 值，优先于内置归一）").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
					ui.TextArea(sq.langMapText).Placeholder("例如：de_DE=de-DE\n自定义源值=德语").Label("lang 列值映射").Style(s.Height(64), s.FontSize(11), s.Padding(4, 8))
				})
			})
			ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button("取消").Style(s.Height(28)).OnClick(func() {
					// Restore the saved config so cancelled edits do not leak.
					if dir := a.sqToolDir(); dir != "" {
						if cfg, err := standquery.LoadConfig(dir); err == nil {
							sq.applyConfig(cfg)
						}
					}
					sq.settingsOpen.Set(false)
				})
				ui.PrimaryButton("保存").Style(s.Height(28)).OnClick(a.sqSaveSettings)
			})
		})
	})

	ui.Dialog(sq.confirmOpen, func(panel ui.Element) {
		panel.Label("确认开始生成").Style(s.Width(430), s.Padding(18))
		info := sq.plan.Get()
		ui.Column().Style(s.Gap(9)).Children(func() {
			ui.Text("确认发起批量生成？").Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.Text("以下为本次批量处理的预估；点击「确认开始」后才会发起网络请求。").Style(hintStyle)
			ui.Column().Style(cardStyle, s.Gap(5)).Children(func() {
				row := func(label, val string) {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
						ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						ui.Text(val).Style(s.FontSize(12), s.FontWeight(s.Semibold))
					})
				}
				row("总行数", fmt.Sprintf("%d 行", info.Total))
				row("跳过 / 不调用模型", fmt.Sprintf("%d 行（stand_query=false、协议固定话术或预校验失败）", info.Skipped))
				row("缓存命中", fmt.Sprintf("%d 行", info.CacheHits))
				row("预计调用模型次数", fmt.Sprintf("%d 次（不含修复重试）", info.Calls))
				row("模型", info.Model)
				row("并发数", fmt.Sprintf("%d", info.Concurrency))
			})
			ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button("取消").Style(s.Height(28)).OnClick(func() { sq.confirmOpen.Set(false) })
				ui.PrimaryButton("确认开始").Style(s.Height(28)).OnClick(a.sqConfirmStart)
			})
		})
	})
}
