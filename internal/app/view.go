package app

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Anymore0010/FieldGo/internal/converter"
	"github.com/Anymore0010/FieldGo/internal/store"
)

var (
	iconGrid          = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.4"/><rect x="14" y="3" width="7" height="7" rx="1.4"/><rect x="3" y="14" width="7" height="7" rx="1.4"/><rect x="14" y="14" width="7" height="7" rx="1.4" fill="currentColor"/></svg>`))
	iconFile          = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M13 3H7a1.7 1.7 0 0 0-1.7 1.7v14.6A1.7 1.7 0 0 0 7 21h10a1.7 1.7 0 0 0 1.7-1.7V8.7z"/><path d="M13 3v5.7h5.7"/></svg>`))
	iconImport        = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 15V4"/><path d="m7.5 8.5 4.5-4.5 4.5 4.5"/><path d="M4.5 15v3.5A1.5 1.5 0 0 0 6 20h12a1.5 1.5 0 0 0 1.5-1.5V15"/></svg>`))
	iconExport        = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4v11"/><path d="m7.5 10.5 4.5 4.5 4.5-4.5"/><path d="M4.5 15v3.5A1.5 1.5 0 0 0 6 20h12a1.5 1.5 0 0 0 1.5-1.5V15"/></svg>`))
	iconPlus          = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>`))
	iconTrash         = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 7h16"/><path d="M9.5 7V5.6A1.6 1.6 0 0 1 11.1 4h1.8a1.6 1.6 0 0 1 1.6 1.6V7"/><path d="M6.6 7 7.5 19a1.6 1.6 0 0 0 1.6 1.5h5.8a1.6 1.6 0 0 0 1.6-1.5L17.4 7"/><path d="M10.2 11v5.6M13.8 11v5.6"/></svg>`))
	iconGrip          = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round"><path d="M8 7h.01M16 7h.01M8 12h.01M16 12h.01M8 17h.01M16 17h.01"/></svg>`))
	iconMultiline     = ui.MustParseSVG([]byte(`<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M3 4.5h9M3 8h6M3 11.5h4"/><path d="m10.5 11.5 2-2 1.5 1.5-2 2h-1.5z"/></svg>`))
	iconGraph         = ui.MustParseSVG([]byte(`<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"><circle cx="8" cy="3" r="1.8"/><circle cx="3.2" cy="12.4" r="1.8"/><circle cx="12.8" cy="12.4" r="1.8"/><path d="m7 4.7-3 5.9M9 4.7l3 5.9M5 12.4h6"/></svg>`))
	iconArrow         = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h13"/><path d="m13 7 5 5-5 5"/></svg>`))
	iconEye           = ui.MustParseSVG([]byte(`<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round"><path d="M1.8 8s2.4-4.2 6.2-4.2S14.2 8 14.2 8s-2.4 4.2-6.2 4.2S1.8 8 1.8 8Z"/><circle cx="8" cy="8" r="1.8"/></svg>`))
	iconBendUp        = ui.MustParseSVG([]byte(`<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 13V8a3 3 0 0 1 3-3h6"/><path d="m9.5 2 3 3-3 3"/></svg>`))
	iconCheck         = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="8.6"/><path d="m8.3 12.3 2.5 2.4 4.9-5"/></svg>`))
	iconSave          = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M5 4h11l3 3v13H5z"/><path d="M8 4v6h8V4"/><path d="M8 20v-6h8v6"/></svg>`))
	iconOpen          = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7h6l2 2h10v9H3z"/><path d="M3 10h18"/></svg>`))
	iconMinus         = ui.MustParseSVG([]byte(`<svg width="12" height="12" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"><path d="M2 6h8"/></svg>`))
	iconMax           = ui.MustParseSVG([]byte(`<svg width="12" height="12" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round"><rect x="3.5" y="3.5" width="9" height="9" rx="1.5"/></svg>`))
	iconRestore       = ui.MustParseSVG([]byte(`<svg width="12" height="12" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round"><rect x="3.5" y="5.5" width="7" height="7" rx="1.2"/><path d="M5.5 3.5h5.5a1.5 1.5 0 0 1 1.5 1.5v5.5"/></svg>`))
	iconClose         = ui.MustParseSVG([]byte(`<svg width="12" height="12" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"><path d="M2.6 2.6l6.8 6.8M9.4 2.6 2.6 9.4"/></svg>`))
	iconExternal      = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M14 4h6v6M20 4l-9 9"/><path d="M18 14v5H5V6h5"/></svg>`))
	iconChevronDown   = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
	iconCollapse      = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M11 7 6 12l5 5"/><path d="M18 7l-5 5 5 5"/></svg>`))
	iconCollapseRight = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M13 7l5 5-5 5"/><path d="M6 7l5 5-5 5"/></svg>`))
	iconSun           = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><circle cx="12" cy="12" r="3.7"/><path d="M12 3v2M12 19v2M3 12h2M19 12h2M5.6 5.6l1.4 1.4M17 17l1.4 1.4M18.4 5.6 17 7M7 17l-1.4 1.4"/></svg>`))
	iconGear          = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3.2"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06-2.87 2.87-.06-.06A1.7 1.7 0 0 0 15 19.4a1.7 1.7 0 0 0-1 .6 1.7 1.7 0 0 0-.4 1.1V21H9.6v-.09a1.7 1.7 0 0 0-1.1-1.55 1.7 1.7 0 0 0-1.87.34l-.06.06-2.87-2.87.06-.06A1.7 1.7 0 0 0 4.6 15a1.7 1.7 0 0 0-1.55-1.1H3V9.9h.09A1.7 1.7 0 0 0 4.6 8.8a1.7 1.7 0 0 0-.34-1.87l-.06-.06 2.87-2.87.06.06A1.7 1.7 0 0 0 9 4.6a1.7 1.7 0 0 0 1.1-1.55V3h4v.09A1.7 1.7 0 0 0 15.2 4.6a1.7 1.7 0 0 0 1.87-.34l.06-.06 2.87 2.87-.06.06A1.7 1.7 0 0 0 19.4 9c.18.6.6 1.1 1.2 1.3H21v4h-.09a1.7 1.7 0 0 0-1.51.7z"/></svg>`))
	iconHelp          = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M9.7 9a2.4 2.4 0 0 1 4.7.7c0 1.6-2.4 1.9-2.4 3.5"/><path d="M12 17.3h.01"/></svg>`))
	iconWarn          = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3.6 21 19.6H3z"/><path d="M12 9.4v4.3"/><path d="M12 17.2h.01"/></svg>`))

	rootStyle = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Background), s.TextColor(s.Palette.Text),
		s.Direction(s.Vertical),
	)
	titlebarStyle = s.Of(
		s.Width(s.Fill), s.Height(36), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Background(s.Palette.Surface), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	toolbarStyle = s.Of(
		s.Width(s.Fill), s.Height(38), s.Padding(0, 12), s.Gap(8),
		s.Direction(s.Horizontal), s.Align(s.Center), s.MinWidth(0), s.Justify(s.SpaceBetween),
		s.Background(s.Palette.Surface), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	winBtnStyle = s.Of(
		s.Width(46), s.Height(36), s.Padding(0), s.Radius(0),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
	externalBtnStyle = s.Of(
		s.Width(22), s.Height(22), s.Padding(0), s.Radius(4),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
	winCloseStyle = s.Of(
		winBtnStyle,
		s.Hover(s.Background(s.Hex("#C42B1C")), s.TextColor(s.RGB(255, 255, 255))),
	)
	titleBtnStyle = s.Of(
		s.Height(28), s.Padding(4, 10), s.FontSize(11.5), s.Radius(5),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	brandBtnStyle = s.Of(
		s.Height(28), s.Padding(2, 6), s.Radius(6),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	titleIconBtnStyle = s.Of(
		s.Width(30), s.Height(28), s.Padding(0), s.Radius(5),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Align(s.Center), s.Justify(s.Center),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	tableActionStyle = s.Of(
		s.Height(28), s.Padding(4, 10), s.Gap(5), s.FontSize(11.5), s.Radius(6),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	panelActionStyle = s.Of(
		s.Height(26), s.Padding(3, 8), s.Gap(5), s.FontSize(11), s.Radius(6),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	panelStyle = s.Of(
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Radius(11), s.Overflow(s.Clip),
	)
	panelHeadStyle   = s.Of(s.Padding(11, 14), s.Gap(8), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	miniIconBtnStyle = s.Of(
		s.Width(24), s.Height(24), s.Padding(0), s.Radius(5),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Align(s.Center), s.Justify(s.Center),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	statTileStyle = s.Of(
		s.Padding(4, 8), s.Radius(8), s.MinWidth(48), s.Background(s.Palette.SurfaceHover),
	)
	mutedStyle = s.Of(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
	hintStyle  = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
	monoStyle  = s.Of(s.Font("Cascadia Mono"), s.FontSize(11.5))
	cardStyle  = s.Of(
		s.Padding(13), s.Gap(8),
		s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.SurfaceHover),
		s.Radius(9),
	)
	inputStyle   = s.Of(s.Height(30), s.FontSize(12), s.Padding(4, 8))
	iconBtnStyle = s.Of(
		s.Width(28), s.Height(28), s.Padding(0), s.Radius(5),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
)

var (
	transformIDs = []string{
		string(converter.TransformNone), string(converter.TransformConstant), string(converter.TransformMap),
		string(converter.TransformSplit), string(converter.TransformCombine), string(converter.TransformTemplate),
		string(converter.TransformCompare), string(converter.TransformJSON), string(converter.TransformTrim),
		string(converter.TransformCollapse), string(converter.TransformCase), string(converter.TransformDate),
	}
	dateFormats   = []string{"YYYY-MM-DD", "YYYY/MM/DD", "YYYY年MM月DD日", "YYYY-MM-DD HH:mm", "YYYY-MM-DD HH:mm:ss"}
	compareStyles = []string{"zh", "en", "10", "zhen"}
)

func transformName(v string) string { return converter.TransformLabel(converter.Transform(v)) }

// transformOptions keeps an older rule's transform selectable even when the
// UI no longer offers it.
func transformOptions(current string) []string {
	for _, id := range transformIDs {
		if id == current {
			return transformIDs
		}
	}
	if current == "" {
		return transformIDs
	}
	return append(append([]string{}, transformIDs...), current)
}

// View builds the window. It runs once; signals update the pieces that change.
func (a *App) View() {
	a.c = ui.Current()
	a.ruleFlip = ui.NewAnimated(0, ui.Smooth)
	a.ruleFrontAlpha = ui.NewAnimated(1, ui.Smooth)
	a.ruleBackAlpha = ui.NewAnimated(0, ui.Smooth)
	a.c.SetZoom(float32(a.zoomPercent.Peek() / 100))
	a.collapseAlpha = ui.AnimateTo(func() float32 {
		if a.collapsed.Get() {
			return 1
		}
		return 0
	}, ui.Smooth)
	a.applyAppearance(a.appearance.Peek())
	ui.Watch(a.zoomPercent.Get, func(z, prev float64) {
		a.c.SetZoom(float32(z / 100))
		if prev != 0 {
			a.scheduleSettingsSave()
		}
	})
	ui.Watch(a.appearance.Get, func(v, prev int) {
		a.applyAppearance(v)
		a.scheduleSettingsSave()
	})
	ui.Shortcut(ui.Cmd, ui.KeyO, a.ChooseImport)
	ui.Shortcut(ui.Cmd, ui.KeyS, a.ChooseExport)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyE, a.ExportRules)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyI, a.ImportRules)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyN, a.AddRule)
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.settingsOpen.Set(true) })

	ui.Column().Style(rootStyle).
		Style(s.Dynamic(func() s.Attr {
			if a.dropOver.Get() {
				return s.Of(s.Background(s.Palette.Selection))
			}
			return s.Of()
		})).
		OnFileDragOver(a.dropOver.Set).
		OnFileDrop(a.ImportPaths).
		Children(func() {
			a.titlebar()
			ui.Show(func() bool { return a.tool.Get() != store.StandQueryTool }, func() {
				ui.Show(a.hasTable, a.page, a.emptyState)
				ui.Show(a.hasTable, a.tabBar)
			})
			ui.Show(func() bool { return a.tool.Get() == store.StandQueryTool }, a.standQueryView)
		})
	a.dialogs()
	// settings dialog is built with the others below
	// Restore the saved rules after the first view is built: applying them
	// writes signals, which the view body must not do.
	ui.Watch(func() [2]int {
		sz := a.c.Size().Get()
		return [2]int{int(sz.Width), int(sz.Height)}
	}, func(_, _ [2]int) {
		sz := a.c.Size().Peek()
		a.vw.Set(sz.Width)
		a.vh.Set(sz.Height)
	})
	ui.Watch(a.tab.Get, func(_, _ int) {
		a.c.Post(a.scrollToTab)
	})
	ui.Watch(a.tool.Get, func(v, _ string) {
		if v == store.StandQueryTool {
			a.c.Post(a.ensureStandQuery)
		}
	})
	ui.Watch(a.vw.Get, func(_, _ float32) {
		a.c.Post(a.realignTab)
	})
	ui.Watch(a.pageScroll.X, func(x, _ float32) {
		if !a.pageSet || a.pageInitPending || a.collapsed.Peek() || a.draggingThumb.Peek() {
			return
		}
		half := a.vw.Peek() / 2
		if half <= 0 {
			return
		}
		frac := a.pageFraction(x)
		a.tabThumb.Set(ui.Point{X: frac * half})
		if a.pageAnimating {
			// The target stays canonical while the page glides there, so a
			// resize during the animation keeps the chosen tab.
			if d := frac - a.pageTarget; d < 0.01 && d > -0.01 {
				a.pageAnimating = false
				a.pageFrac.Set(a.pageTarget)
			}
			return
		}
		a.pageFrac.Set(frac)
	})
	ui.Watch(a.tabThumb.Get, func(p, _ ui.Point) {
		if !a.draggingThumb.Get() {
			return
		}
		if a.collapsed.Get() {
			return
		}
		half := a.vw.Peek() / 2
		if half <= 0 {
			return
		}
		frac := p.X / half
		a.pageFrac.Set(frac)
		_, _, sideW, _, _, _, _ := a.pageMetrics()
		a.pageScroll.ScrollTo(frac*(sideW+10), 0)
	})
	a.c.Post(func() {
		if a.tool.Peek() == store.StandQueryTool {
			a.ensureStandQuery()
			return
		}
		a.restoreSession()
	})
}

func (a *App) applyAppearance(idx int) {
	switch idx {
	case 1:
		a.c.SetTheme(lightTheme())
	case 2:
		a.c.SetTheme(darkTheme())
	default:
		a.c.SetThemes(lightTheme(), darkTheme())
	}
}

func (a *App) hasTable() bool {
	t := a.table.Get()
	return t != nil && len(t.Fields) > 0
}

func (a *App) emptyState() {
	ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
		ui.Column().Style(s.Gap(12), s.Align(s.Center), s.MaxWidth(440)).Children(func() {
			ui.Box().Style(s.Width(52), s.Height(52), s.Radius(14), s.Background(s.Palette.Accent.Alpha(0.12)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(iconGrid).Style(s.Width(26), s.Height(26), s.TextColor(s.Palette.Accent))
			})
			ui.Text(func() string {
				if a.busy.Get() {
					return "正在打开源表…"
				}
				return "从一张源表开始"
			}).Style(s.FontSize(18), s.FontWeight(s.Semibold), s.Align(s.Center))
			ui.Text(func() string {
				if a.busy.Get() {
					return "请稍候，读取文件并生成新表。"
				}
				return "打开 Excel、CSV 或 JSONL 源表，FieldGo 会基于它生成一张新的表。"
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Wrap(true), s.Align(s.Center), s.TextAlign(s.Center))
			ui.PrimaryButton("").Label("打开源表").Disabled(a.busy).Style(s.Height(36), s.Padding(6, 18)).OnClick(a.ChooseImport).Children(func() {
				ui.Icon(iconImport).Style(s.Width(15), s.Height(15))
				ui.Text("打开源表")
			})
			ui.Text("Ctrl O · .xlsx / .xls / .csv / .tsv / .jsonl").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Align(s.Center))
			ui.Text("也可以直接把文件拖到窗口里").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Align(s.Center))
			ui.Button("载入客户订单示例").Disabled(a.busy).Style(titleBtnStyle).OnClick(a.LoadCustomerSample)
		})
	})
}

type fieldgoTool struct {
	ID    string
	Title string
	Ready bool
}

var fieldgoTools = []fieldgoTool{
	{ID: store.ConvertTool, Title: "表格转换", Ready: true},
	{ID: store.StandQueryTool, Title: "stand_query 生成", Ready: true},
}

func (a *App) toolTitle() string {
	id := a.tool.Get()
	for _, t := range fieldgoTools {
		if t.ID == id {
			return t.Title
		}
	}
	return "表格转换"
}

func (a *App) toolMenu(m *ui.Menu) {
	for _, t := range fieldgoTools {
		title := t.Title
		if t.ID == a.tool.Get() {
			title = "✓ " + title
		}
		if !t.Ready {
			m.Item(title).Disabled(true)
			continue
		}
		id := t.ID
		m.Item(title).OnClick(func() { a.setTool(id) })
	}
	m.Separator()
	m.Item("更多批处理工具（即将加入）").Disabled(true)
}

func (a *App) titlebar() {
	size := a.c.Size()
	ui.Row().Style(titlebarStyle).Children(func() {
		ui.Row().Style(
			s.Height(s.Fill), s.Padding(0, 8, 0, 12),
			s.Gap(8), s.Align(s.Center), s.MinWidth(0),
		).DragWindow().Children(func() {
			ui.Button("").Label("切换工具").Menu(a.toolMenu).Style(brandBtnStyle).Tooltip("切换工具").Children(func() {
				ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(22), s.Height(22), s.Radius(5), s.Background(s.Palette.SurfaceHover), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Icon(iconGrid).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
					})
					ui.Show(func() bool { return size.Get().Width >= 760 }, func() {
						ui.Text("FieldGo").Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.NoWrap(true))
					})
					ui.Icon(iconChevronDown).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.Show(func() bool { return size.Get().Width >= 420 }, func() {
				ui.Box().Style(s.Width(1), s.Height(14), s.Background(s.Palette.Border))
				ui.Text(func() string { return a.toolTitle() }).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			})
			ui.Show(func() bool { return size.Get().Width >= 560 }, func() {
				ui.Box().Style(s.Width(1), s.Height(14), s.Background(s.Palette.Border))
				ui.Icon(iconFile).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
				ui.Text(func() string {
					t := a.activeTable()
					if t == nil || len(t.Fields) == 0 {
						return "未打开源表"
					}
					return t.Name
				}).Style(s.FontSize(11.5), s.SingleLine(true), s.MaxWidth(220))
			})
		})
		ui.Show(a.hasSourceFile, func() {
			ui.Button("").Label("用系统默认程序打开源表").Style(externalBtnStyle).Tooltip("用系统默认程序打开源表").OnClick(a.OpenSourceExternally).Children(func() {
				ui.Icon(iconExternal).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Show(func() bool {
			t := a.activeTable()
			return size.Get().Width >= 1000 && t != nil && len(t.Fields) > 0
		}, func() {
			ui.Text(func() string {
				t := a.activeTable()
				if t == nil {
					return ""
				}
				return fmt.Sprintf("%d 行 × %d 列", len(t.Rows), len(t.Fields))
			}).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
		})
		ui.Spacer().Style(s.Height(s.Fill)).DragWindow()
		a.titleActions()
		ui.Row().Style(s.NoShrink(true), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Button("").Label("最小化").Style(winBtnStyle).OnClick(func() {
				if a.win != nil {
					a.win.Minimize()
				}
			}).Children(func() {
				ui.Icon(iconMinus).Style(s.Width(12), s.Height(12))
			})
			ui.Button("").Label(func() string {
				if a.maximized.Get() {
					return "还原"
				}
				return "最大化"
			}).Style(winBtnStyle).MaximizeButton().OnClick(func() {
				if a.win != nil {
					a.win.ToggleMaximize()
				}
			}).Children(func() {
				ui.Show(a.maximized.Get, func() {
					ui.Icon(iconRestore).Style(s.Width(12), s.Height(12))
				}, func() {
					ui.Icon(iconMax).Style(s.Width(12), s.Height(12))
				})
			})
			ui.Button("").Label("关闭").Style(winCloseStyle).OnClick(func() {
				if a.win != nil {
					a.win.Close()
				}
			}).Children(func() {
				ui.Icon(iconClose).Style(s.Width(12), s.Height(12))
			})
		})
	})
}

func (a *App) titleActions() {
	size := a.c.Size()
	wide := func() bool { return size.Get().Width >= 820 }
	isSQ := func() bool { return a.tool.Get() == store.StandQueryTool }
	openLabel := func() string {
		if isSQ() {
			return "打开输入表"
		}
		return "打开源表"
	}
	exportLabel := func() string {
		if isSQ() {
			return "导出结果"
		}
		return "导出新表"
	}
	ui.Row().Style(s.Gap(6), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ui.Show(wide, func() {
			ui.Button("").Label(openLabel).Disabled(a.busy).Style(tableActionStyle).OnClick(a.ChooseImport).Children(func() {
				ui.Icon(iconImport).Style(s.Width(14), s.Height(14))
				ui.Text("打开")
			})
			ui.Button("").Label(exportLabel).Disabled(a.busy).Style(tableActionStyle).OnClick(a.ChooseExport).Children(func() {
				ui.Icon(iconExport).Style(s.Width(14), s.Height(14))
				ui.Text("导出")
			})
		}, func() {
			ui.Button("").Label(openLabel).Disabled(a.busy).Style(titleIconBtnStyle).Tooltip(openLabel).OnClick(a.ChooseImport).Children(func() {
				ui.Icon(iconImport).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
			})
			ui.Button("").Label(exportLabel).Disabled(a.busy).Style(titleIconBtnStyle).Tooltip(exportLabel).OnClick(a.ChooseExport).Children(func() {
				ui.Icon(iconExport).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Show(isSQ, func() {
			ui.Button("").Label("工具设置").Style(titleIconBtnStyle).Tooltip("工具设置").OnClick(func() { a.sq.settingsOpen.Set(true) }).Children(func() {
				ui.Icon(iconGear).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Button("").Label("设置").Style(titleIconBtnStyle).Tooltip("设置").OnClick(func() { a.settingsOpen.Set(true) }).Children(func() {
			ui.Icon(iconGear).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
		})
		ui.Button("").Label("帮助").Style(titleIconBtnStyle).Tooltip("帮助").Menu(func(m *ui.Menu) {
			m.Item("使用文档").OnClick(a.OpenDocs)
			m.Separator()
			m.Item("设置…").OnClick(func() { a.settingsOpen.Set(true) })
			m.Separator()
			m.Item("关于 FieldGo").OnClick(func() { a.aboutOpen.Set(true) })
			m.Item("键盘快捷键").OnClick(func() { a.shortcutsOpen.Set(true) })
		}).Children(func() {
			ui.Icon(iconHelp).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (a *App) tabBar() {
	ui.Box().Style(
		s.Width(s.Fill), s.Height(38), s.Background(s.Palette.Surface),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
	).OnPointer(func(e ui.PointerEvent) {
		if e.Kind != ui.PointerPress || e.Button != 0 {
			return
		}
		half := a.vw.Peek() / 2
		idx := 0
		if e.X >= half {
			idx = 1
		}
		if idx != a.tab.Peek() {
			a.tab.Set(idx)
		}
	}).Children(func() {
		ui.DynamicOn(func() int { return int(a.vw.Get()) }, func(_ int) {
			half := a.vw.Peek() / 2
			thumbW := half - 8
			if thumbW < 20 {
				thumbW = 20
			}
			ui.Box().Label("页签滚动条").Style(
				s.Position(s.Absolute), s.Left(4), s.Top(4),
				s.Width(thumbW), s.Height(30), s.Radius(9),
				s.Background(s.Palette.Selection),
			).Draggable(a.tabThumb, ui.DraggableOptions{
				Axis:      s.Horizontal,
				Bounds:    &ui.Rect{X: 0, W: half},
				Rigid:     true,
				Dragging:  a.draggingThumb,
				Animation: ui.Smooth,
				OnDragEnd: func(ui.Point) {
					a.thumbDragged = true
					a.pageAnimating = false
				},
				OnSettle: func(at ui.Point) {
					// OnSettle also runs for offsets set by the app (the page
					// watcher). Only a real drag may switch tabs.
					if !a.thumbDragged {
						return
					}
					a.thumbDragged = false
					idx := 0
					if at.X >= half/2 {
						idx = 1
					}
					if idx != a.tab.Peek() {
						a.tabKeepScroll = true
						a.tab.Set(idx)
					}
				},
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(38), s.ZIndex(1)).Children(func() {
			a.tabLabel("源表", 0)
			a.tabLabel("新表", 1)
		})
	})
}

func (a *App) tabLabel(label string, idx int) {
	ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text(label).Label("页签"+label).OnClick(func() {
			if a.tab.Peek() != idx {
				a.tab.Set(idx)
			}
		}).Style(s.FontSize(13), s.NoWrap(true)).Style(s.Dynamic(func() s.Attr {
			half := a.vw.Get() / 2
			center := a.tabThumb.Get().X + (half-8)/2 + 4
			active := (idx == 0 && center < half) || (idx == 1 && center >= half)
			if active {
				return s.Of(s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold))
			}
			return s.Of(s.TextColor(s.Palette.TextMuted))
		}))
	})
}

// page is one continuous horizontal surface: 源表 | 源表字段/转换规则/新表字段 | 新表. The tabs
// scroll to either side; the middle stays between them with a fixed width.
func (a *App) page() {
	first := !a.pageSet
	a.pageSet = true
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative)).Children(func() {
		a.carouselPage()
		ui.Show(func() bool { return a.collapsed.Get() || a.collapseAlpha.Get() > 0 }, func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill),
				s.Background(s.Transparent), s.ZIndex(10),
			).IgnoreInput(func() bool { return !a.collapsed.Get() }).Children(func() {
				ui.Show(func() bool { return a.tab.Get() == 0 }, func() {
					a.drawerReveal(true)
				}, func() {
					a.drawerReveal(false)
				})
			})
		})
	})
	if first {
		a.pageInitPending = true
		a.pageFrac.Set(float32(a.tab.Peek()))
		a.c.Post(a.realignTab)
	}
}

func (a *App) carouselPage() {
	ui.Box().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Grow(1), s.MinHeight(0),
		s.Overflow(s.ScrollX), s.Background(s.Palette.Background),
	).Ref(&a.pageEl).TrackScroll(a.pageScroll).ScrollbarAxes(false, true).Children(func() {
		ui.Box().Style(
			s.Width(func() s.Length { return s.Px(a.pageWidth()) }),
			s.Height(func() s.Length { return s.Px(a.pageHeight()) }),
		).Children(func() {
			ui.Row().Style(
				s.Width(func() s.Length { return s.Px(a.pageWidth()) }),
				s.Height(func() s.Length { return s.Px(a.pageHeight()) }),
				s.Padding(10), s.Gap(10), s.Align(s.Stretch),
			).Children(func() {
				ui.Box().Style(s.Width(func() s.Length { return s.Px(a.sideWidth()) }), s.Height(s.Fill), s.MinWidth(0)).Children(a.sourcePanel)
				ui.Box().Style(s.Width(func() s.Length { return s.Px(a.fieldsWidth()) }), s.Height(s.Fill), s.MinWidth(0)).Children(a.fieldsPanel)
				ui.Box().Style(s.Width(func() s.Length { return s.Px(a.rulesWidth()) }), s.Height(s.Fill), s.MinWidth(0)).Children(a.rulesPanel)
				ui.Box().Style(s.Width(func() s.Length { return s.Px(a.newFieldsWidth()) }), s.Height(s.Fill), s.MinWidth(0)).Children(a.newFieldsPanel)
				ui.Box().Style(s.Width(func() s.Length { return s.Px(a.sideWidth()) }), s.Height(s.Fill), s.MinWidth(0)).Children(a.previewPanel)
			})
		})
	})
}

func (a *App) drawerReveal(fromLeft bool) {
	ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Height(s.Fill),
		s.Width(func() s.Length { return s.Px(a.vw.Get() * a.collapseAlpha.Get()) }),
		s.Background(s.Palette.Background), s.Overflow(s.Clip), s.ZIndex(11),
	).Style(s.Dynamic(func() s.Attr {
		if fromLeft {
			return s.Left(0)
		}
		return s.Right(0)
	})).Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Width(func() s.Length { return s.Px(a.vw.Get()) }), s.Height(s.Fill),
			s.Padding(10),
		).Style(s.Dynamic(func() s.Attr {
			if fromLeft {
				return s.Left(0)
			}
			return s.Right(0)
		})).Children(func() {
			if fromLeft {
				a.sourcePanel()
			} else {
				a.previewPanel()
			}
		})
	})
}

func (a *App) pageHeight() float32 {
	h := a.vh.Get() - 36 - 38
	if h < 220 {
		h = 220
	}
	return h
}

func (a *App) pageWidth() float32 {
	_, _, _, _, _, pageW, _ := a.pageMetrics()
	return pageW
}

func (a *App) sideWidth() float32 {
	_, _, sideW, _, _, _, _ := a.pageMetrics()
	return sideW
}

func (a *App) rulesWidth() float32 {
	_, rulesW, _, _, _, _, _ := a.pageMetrics()
	return rulesW
}

func (a *App) fieldsWidth() float32 {
	_, _, _, fieldsW, _, _, _ := a.pageMetrics()
	return fieldsW
}

func (a *App) newFieldsWidth() float32 {
	_, _, _, _, newW, _, _ := a.pageMetrics()
	return newW
}

func (a *App) pageMetrics() (viewport, rulesW, sideW, fieldsW, newW, pageW, scrollX float32) {
	viewport = a.vw.Get()
	if viewport <= 0 {
		viewport = a.c.Size().Peek().Width
	}
	rulesW, sideW, fieldsW, newW, pageW, scrollX = pageMetricsFor(viewport)
	return
}

// ruleCardInnerWidth is the card's content width, for rows nested in Show
// branches that do not stretch with the card.
func (a *App) ruleCardInnerWidth() float32 {
	_, rulesW, _, _, _, _, _ := a.pageMetrics()
	w := rulesW - 46
	if w < 80 {
		w = 80
	}
	return w
}

func pageMetricsFor(viewport float32) (rulesW, sideW, fieldsW, newW, pageW, scrollX float32) {
	if viewport <= 0 {
		viewport = 900
	}
	avail := viewport - 50
	if avail < 300 {
		avail = 300
	}
	unit := avail / 10
	sideW = unit * 4
	fieldsW = unit * 1.8
	rulesW = unit * 2.4
	newW = unit * 1.8
	pageW = sideW*2 + fieldsW + rulesW + newW + 60
	scrollX = sideW + 10
	return
}

func (a *App) scrollToTab() {
	if a.tabKeepScroll {
		a.tabKeepScroll = false
		return
	}
	half := a.vw.Peek() / 2
	if a.collapsed.Peek() {
		a.pageAnimating = false
		if a.tab.Peek() == 0 {
			a.pageFrac.Set(0)
			a.tabThumb.Set(ui.Point{})
		} else {
			a.pageFrac.Set(1)
			a.tabThumb.Set(ui.Point{X: half})
		}
		a.pageScroll.ScrollTo(0, 0)
		return
	}
	_, _, sideW, _, _, _, _ := a.pageMetrics()
	target := float32(0)
	if a.tab.Peek() == 1 {
		target = 1
	}
	a.pageFrac.Set(target)
	cur := a.pageFraction(a.pageScroll.X())
	if d := cur - target; d < 0.01 && d > -0.01 {
		a.pageAnimating = false
		a.pageScroll.ScrollTo(target*(sideW+10), 0)
		return
	}
	a.pageTarget = target
	a.pageAnimating = true
	a.pageScroll.ScrollTo(target*(sideW+10), 0, ui.Smooth)
}

func (a *App) pageFraction(x float32) float32 {
	span := a.pageScroll.MaxX()
	if span <= 0 {
		_, _, sideW, _, _, _, _ := a.pageMetrics()
		span = sideW + 10
	}
	if span <= 0 {
		return 0
	}
	frac := x / span
	if frac < 0.005 {
		return 0
	}
	if frac > 0.995 {
		return 1
	}
	return frac
}

func (a *App) realignTab() {
	if !a.pageSet || !a.hasTable() {
		return
	}
	a.pageAnimating = false
	if a.pageInitPending {
		a.pageInitPending = false
		a.pageFrac.Set(float32(a.tab.Peek()))
	}
	half := a.vw.Peek() / 2
	if a.collapsed.Peek() {
		if a.tab.Peek() == 0 {
			a.pageFrac.Set(0)
			a.tabThumb.Set(ui.Point{})
		} else {
			a.pageFrac.Set(1)
			a.tabThumb.Set(ui.Point{X: half})
		}
		a.pageScroll.ScrollTo(0, 0)
		return
	}
	// The fraction is canonical: the same value places the content and the
	// thumb, so a resize never separates them and repeated resizes do not
	// read a scroll offset a previous resize has not applied yet.
	frac := a.pageFrac.Peek()
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	_, _, sideW, _, _, _, _ := a.pageMetrics()
	a.tabThumb.Set(ui.Point{X: frac * half})
	a.pageScroll.ScrollTo(frac*(sideW+10), 0)
}

// rulesWorkspace is the fixed middle pane: source fields, transformation
// rules, and the resulting field list.
func (a *App) newFieldsPanel() {
	ui.Column().Style(panelStyle, s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(panelHeadStyle).Children(func() {
			ui.Row().Style(s.Gap(7), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Text("新表字段").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.NoWrap(true))
				a.countBadge(func() int { return len(a.rules.Get()) })
			})
			ui.TextInput(a.newQuery).Placeholder("搜索字段").Label("搜索新表字段").Style(inputStyle)
		})
		ui.ScrollView().Style(s.Padding(8), s.Gap(1), s.Grow(1), s.MinHeight(0)).Children(func() {
			a.newFieldList()
		})
	})
}

func (a *App) newFieldList() {
	ui.For(a.rules, func(m *RuleModel) string { return m.id }, func(m *RuleModel) {
		ui.Show(func() bool { return a.newFieldMatches(m) }, func() {
			a.newFieldRow(m)
		})
	})
	ui.Show(func() bool { return !a.newFieldAnyMatch() }, func() {
		ui.Box().Style(s.Padding(18), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text("没有匹配的字段").Style(hintStyle)
		})
	})
}

func (a *App) newFieldMatches(m *RuleModel) bool {
	q := strings.ToLower(strings.TrimSpace(a.newQuery.Peek()))
	if q == "" {
		return true
	}
	name := strings.ToLower(strings.ReplaceAll(m.target.Peek(), "\n", " "))
	typ := strings.ToLower(newFieldTypeLabel(m))
	return strings.Contains(name, q) || strings.Contains(typ, q) || strings.Contains(fmt.Sprint(m.pos+1), q)
}

func (a *App) newFieldAnyMatch() bool {
	for _, m := range a.rules.Peek() {
		if a.newFieldMatches(m) {
			return true
		}
	}
	return false
}

func newFieldTypeLabel(m *RuleModel) string {
	return converter.TransformLabel(converter.Transform(m.transform.Peek()))
}

func newFieldTypeGlyph(m *RuleModel) string {
	switch converter.Transform(m.transform.Peek()) {
	case converter.TransformJSON:
		return "{}"
	case converter.TransformCompare:
		return "✓"
	case converter.TransformConstant:
		return "＝"
	case converter.TransformNumber:
		return "#"
	case converter.TransformDate:
		return "日"
	case converter.TransformTemplate:
		return "{}"
	default:
		return "Aa"
	}
}

func newFieldTypeColor(m *RuleModel) s.Color {
	switch converter.Transform(m.transform.Peek()) {
	case converter.TransformJSON, converter.TransformNumber:
		return s.Palette.Accent
	case converter.TransformCompare:
		return s.Palette.Success
	case converter.TransformDate:
		return s.Palette.Warning
	default:
		return s.Palette.TextMuted
	}
}

func (a *App) newFieldRow(m *RuleModel) {
	active := func() bool { return a.activeRule.Get() == m.id }
	label := strings.TrimSpace(m.target.Peek())
	if label == "" {
		label = "未命名"
	}
	display := strings.ReplaceAll(label, "\n", " ")
	var row ui.Element
	row = ui.Button("").Label("新表字段 "+display).Style(
		s.Width(s.Fill), s.Padding(6, 8), s.Gap(8), s.Radius(5),
		s.Background(s.Palette.Surface), s.BorderWidth(0),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Style(s.Dynamic(func() s.Attr {
		if m.dragOver.Get() {
			return s.Of(s.Background(s.Palette.Selection), s.BorderWidth(1), s.BorderColor(s.Palette.Accent))
		}
		if active() {
			return s.Of(s.Background(s.Palette.Selection))
		}
		return s.Of()
	})).OnClick(func() {
		a.activeRule.Set(m.id)
		a.focusRule(m)
	}).ContextMenu(func(menu *ui.Menu) {
		menu.Item("在上方添加列").OnClick(func() { a.AddRuleNear(m.id, true) })
		menu.Item("在下方添加列").OnClick(func() { a.AddRuleNear(m.id, false) })
	})
	row = row.Drag(ruleDrag{m.id}).OnDragging(func(on bool) {
		if on {
			a.ruleDragging = true
		} else if a.ruleDragging {
			a.finishRuleDrag()
		}
	})
	row.OnDrop(func(v ruleDrag, at ui.Point) {
		if v.id != m.id {
			r := row.Bounds()
			a.moveRuleLive(v.id, m.id, at.Y < r.Center().Y)
		}
		if a.ruleDragging {
			a.finishRuleDrag()
		}
	}).OnDragMove(func(v ruleDrag, at ui.Point) {
		if v.id == m.id {
			return
		}
		r := row.Bounds()
		a.moveRuleLive(v.id, m.id, at.Y < r.Center().Y)
	}).OnDragOver(func(v ruleDrag, over bool) {
		m.dragOver.Set(over)
	})
	row.Tooltip(func() string {
		return fmt.Sprintf("%s · 第 %d 个输出 · %s（右键添加列）", label, m.pos+1, newFieldTypeLabel(m))
	}).Children(func() {
		ui.Box().Style(
			s.Width(26), s.Height(22), s.Radius(6), s.Background(newFieldTypeColor(m).Alpha(0.13)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Text(func() string { return newFieldTypeGlyph(m) }).Style(s.FontSize(9.5), s.FontWeight(s.Semibold)).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.TextColor(newFieldTypeColor(m)))
			}))
		})
		ui.Column().Style(s.Gap(0), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(func() string { return display }).Style(s.FontSize(12.5), s.SingleLine(true))
			ui.Text(func() string {
				a.layout.Get()
				return fmt.Sprintf("第 %d 个输出 · %s", m.pos+1, newFieldTypeLabel(m))
			}).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
	})
}

func (a *App) focusRule(m *RuleModel) {
	if !m.cardSet {
		return
	}
	m.card.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, Animation: &ui.Smooth, NearestContainer: true})
}

// sourcePanel shows the imported table as it is, for reference while mapping.
func (a *App) sourcePanel() {
	ui.Column().Style(panelStyle, s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(panelHeadStyle, s.Align(s.Center), s.Gap(7)).Children(func() {
			ui.Text("源表").Style(s.FontSize(13), s.FontWeight(s.Semibold))
			a.countBadge(func() int {
				t := a.table.Get()
				if t == nil {
					return 0
				}
				return len(t.Rows)
			})
			ui.Show(func() bool { return a.sideWidth() >= 280 }, func() {
				ui.Text(func() string {
					t := a.table.Get()
					if t == nil {
						return ""
					}
					return t.Name
				}).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.MaxWidth(200), s.SingleLine(true)).Tooltip(func() string {
					t := a.table.Get()
					if t == nil {
						return ""
					}
					return t.Name
				})
				ui.Text(func() string {
					t := a.table.Get()
					if t == nil {
						return ""
					}
					if len(t.Rows) > previewLimit {
						return fmt.Sprintf("%d 列 · 预览前 %d 行", len(t.Fields), previewLimit)
					}
					return fmt.Sprintf("%d 列 · 全部 %d 行", len(t.Fields), len(t.Rows))
				}).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			})
			ui.Spacer()
			ui.Button("").Label("收起转换规则").Style(miniIconBtnStyle).Tooltip(func() string {
				if a.collapsed.Get() {
					return "展开"
				}
				return "收起"
			}).OnClick(a.ToggleCollapsed).Children(func() {
				ui.Show(func() bool { return !a.collapsed.Get() }, func() {
					ui.Icon(iconCollapseRight).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
				}, func() {
					ui.Icon(iconCollapse).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
				})
			})

		})
		ui.DynamicOn(a.layout.Get, func(_ int) {
			a.sourceTable(previewLimit)
		})
	})
}

func (a *App) sourceTable(limit int) {
	t := a.currentTable()
	if len(t.Fields) == 0 {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text("没有数据").Style(hintStyle)
		})
		return
	}
	n := len(t.Rows)
	if limit > 0 && n > limit {
		n = limit
	}
	items := make([]int, n)
	for i := range items {
		items[i] = i
	}
	cols := make([]ui.TableColumn, len(t.Fields)+1)
	cols[0] = ui.TableColumn{Title: "#", Width: 44, RowHeader: true, Fixed: true, Frozen: true}
	for i, f := range t.Fields {
		w := float32(100 + len([]rune(f.Name))*7)
		if w < 100 {
			w = 100
		}
		if w > 240 {
			w = 240
		}
		cols[i+1] = ui.TableColumn{Title: f.Name, ID: f.Name, Width: w, MinWidth: 80}
	}
	rows := t.Rows
	ui.Table(items, func(i int) int { return i }, cols, func(i, col int) {
		if col == 0 {
			ui.Text(strconv.Itoa(i+1)).Style(monoStyle, s.TextColor(s.Palette.TextMuted))
			return
		}
		v := ""
		if i < len(rows) && col-1 < len(rows[i]) {
			v = rows[i][col-1]
		}
		if strings.TrimSpace(v) == "" {
			ui.Text("—").Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
			return
		}
		ui.Text(v).Style(s.FontSize(11.5), s.SingleLine(true)).Tooltip(v)
	}).RowHeight(32).VirtualColumns().RowLabel(func(i int) string {
		return fmt.Sprintf("第 %d 行", i+1)
	}).Label("原始数据").Style(s.Width(s.Fill), s.Grow(1))
}

func (a *App) fieldsPanel() {
	ui.Column().Style(panelStyle, s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(panelHeadStyle).Children(func() {
			ui.Row().Style(s.Gap(7), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Text("源表字段").Style(s.FontSize(13), s.FontWeight(s.Semibold))
				a.countBadge(func() int { return len(a.table.Get().Fields) })
			})
			ui.TextInput(a.query).Placeholder("搜索字段").Label("搜索字段").Style(inputStyle)
		})
		ui.ScrollView().Style(s.Padding(8), s.Gap(1), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.DynamicOn(func() string {
				return fmt.Sprintf("%d|%s", a.layout.Get(), a.query.Get())
			}, func(_ string) {
				a.fieldList()
			})
		})
	})
}

func (a *App) fieldList() {
	t := a.currentTable()
	q := strings.ToLower(strings.TrimSpace(a.query.Peek()))
	var items []converter.Field
	for _, f := range t.Fields {
		if q == "" || strings.Contains(strings.ToLower(f.Name), q) || strings.Contains(strings.ToLower(fmt.Sprint(f.Column+1)), q) {
			items = append(items, f)
		}
	}
	if len(items) == 0 {
		ui.Box().Style(s.Padding(18), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text("没有匹配的字段").Style(hintStyle)
		})
		return
	}
	ui.For(items, func(f converter.Field) int { return f.Column }, func(f converter.Field) {
		a.fieldRow(f)
	})
}

func (a *App) fieldRow(f converter.Field) {
	active := func() bool { return a.activeSource.Get() == f.Name }
	usage := func() int {
		p := a.preview.Get()
		if p == nil {
			return 0
		}
		return p.Usage[f.Name]
	}
	ui.Button("").Label("源表字段 "+f.Name).Style(
		s.Width(s.Fill), s.Padding(6, 8), s.Gap(8), s.Radius(5),
		s.Background(s.Palette.Surface), s.BorderWidth(0),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Style(s.Dynamic(func() s.Attr {
		if active() {
			return s.Of(s.Background(s.Palette.Selection))
		}
		return s.Of()
	})).OnClick(func() {
		a.SetActiveSource(f.Name)
	}).ContextMenu(func(menu *ui.Menu) {
		menu.Item("以此字段新建列").OnClick(func() { a.AddRuleFromField(f.Name) })
	}).Tooltip(func() string {
		return fmt.Sprintf("%s · 第 %d 列 · 被 %d 条规则引用（右键新建列）", f.Name, f.Column+1, usage())
	}).Children(func() {
		ui.Box().Style(
			s.Width(26), s.Height(22), s.Radius(6), s.Background(typeColor(f.Type).Alpha(0.13)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Text(typeGlyph(f.Type)).Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(typeColor(f.Type)))
		})
		ui.Column().Style(s.Gap(0), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(f.Name).Style(s.FontSize(12.5), s.SingleLine(true))
			ui.Text(fmt.Sprintf("第 %d 列 · %s", f.Column+1, converter.TypeLabel(f.Type))).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Text(func() string {
			n := usage()
			if n == 0 {
				return "—"
			}
			return fmt.Sprintf("%d×", n)
		}).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	})
}

func typeGlyph(t converter.ValueType) string {
	switch t {
	case converter.TypeInteger:
		return "01"
	case converter.TypeNumber:
		return "#"
	case converter.TypeDate:
		return "日"
	case converter.TypeBoolean:
		return "✓"
	}
	return "Aa"
}

func compareStyleLabel(v string) string {
	switch v {
	case "en":
		return "True / False"
	case "10":
		return "1 / 0"
	case "zhen":
		return "真 / 假"
	default:
		return "是 / 否"
	}
}

func typeColor(t converter.ValueType) s.Color {
	switch t {
	case converter.TypeInteger, converter.TypeNumber:
		return s.Palette.Accent
	case converter.TypeDate:
		return s.Palette.Warning
	case converter.TypeBoolean:
		return s.Palette.Success
	}
	return s.Palette.TextMuted
}

func (a *App) ruleMenu(m *ui.Menu) {
	builtin := builtinRuleName
	if a.ruleID == builtinRuleID {
		builtin = "✓ " + builtin
	}
	m.Item(builtin).OnClick(func() { a.applyStoredRule(builtinRuleID) })
	m.Separator()
	users := listUserRules(a.tool.Peek())
	if len(users) == 0 {
		m.Item("还没有自己的规则").Disabled(true)
	}
	for _, info := range users {
		id := info.ID
		label := info.Name
		if a.ruleID == id {
			label = "✓ " + label
		}
		m.Item(label).OnClick(func() { a.applyStoredRule(id) })
	}
	m.Separator()
	hasRules := len(a.rules.Peek()) > 0
	m.Item("保存当前规则").Disabled(!hasRules).OnClick(a.SaveCurrentRule)
	m.Item("另存为新规则…").Disabled(!hasRules).OnClick(a.SaveRulesAs)
	m.Item("重命名当前规则…").Disabled(a.ruleID == "" || a.ruleBuiltin).OnClick(a.RenameCurrentRule)
	m.Item("删除当前规则…").Disabled(a.ruleID == "" || a.ruleBuiltin).OnClick(a.RequestDeleteCurrentRule)
	m.Item("导出当前规则…").Disabled(a.busy.Peek()).OnClick(a.ExportRules)
	m.Item("导入规则…").Disabled(a.busy.Peek()).OnClick(a.ImportRules)
	m.Separator()
	m.Item("恢复默认规则").OnClick(a.ResetRules)
	m.Item("客户订单示例").OnClick(a.LoadCustomerSample)
}

func (a *App) rulesPanel() {
	ui.Column().Style(panelStyle, s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(panelHeadStyle, s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text("转换规则").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.NoWrap(true))
			a.countBadge(func() int { return len(a.rules.Get()) })
			ui.Button("").Label("规则图谱").Style(miniIconBtnStyle).Tooltip(func() string {
				if a.ruleGraph.Get() {
					return "返回规则列表"
				}
				return "查看规则图谱"
			}).Style(s.Dynamic(func() s.Attr {
				if a.ruleGraph.Get() {
					return s.Of(s.Background(s.Palette.Selection))
				}
				return s.Of()
			})).OnClick(a.ToggleRuleGraph).Children(func() {
				ui.Icon(iconGraph).Style(s.Width(13), s.Height(13)).Style(s.Dynamic(func() s.Attr {
					if a.ruleGraph.Get() {
						return s.Of(s.TextColor(s.Palette.Accent))
					}
					return s.Of(s.TextColor(s.Palette.TextMuted))
				}))
			})
			ui.Spacer()
			ui.Show(func() bool { return !a.ruleGraph.Get() }, func() {
				ui.MenuButton("规则", a.ruleMenu).Disabled(a.busy).Style(panelActionStyle)
				ui.Button("").Label("新增列").Style(panelActionStyle).Tooltip("新增一个空值输出列").OnClick(a.AddRule).Children(func() {
					ui.Icon(iconPlus).Style(s.Width(13), s.Height(13))
					ui.Text("新增列")
				})
			}, func() {
				ui.Button("恢复默认布局").Style(panelActionStyle).Tooltip("恢复图谱各节点的默认位置").OnClick(a.ResetGraphLayout)
			})
		})
		ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Position(s.Relative), s.Overflow(s.Clip)).Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).
				Style(ui.LiveOpacity(a.ruleFrontAlpha)).
				IgnoreInput(func() bool { return a.ruleGraph.Get() }).
				Style(ui.LivePose(func() s.Transform {
					return s.Transform{
						RotateY: a.ruleFlip.Get(), Perspective: 1000,
						OriginX: s.Frac(0.5), OriginY: s.Frac(0.5),
					}
				})).Children(func() {
				ui.ScrollView().Style(s.Padding(10), s.Gap(10), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.For(a.rules, func(m *RuleModel) string { return m.id }, func(m *RuleModel) {
						a.ruleCard(m)
					})
					ui.Show(func() bool { return len(a.rules.Get()) == 0 }, func() {
						ui.Box().Style(s.Padding(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Column().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
								ui.Text("还没有转换规则").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
								ui.Text("点右上角「新增列」，再从源字段中选择数据").Style(hintStyle)
							})
						})
					})
				})
			})
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).
				Style(ui.LiveOpacity(a.ruleBackAlpha)).
				IgnoreInput(func() bool { return !a.ruleGraph.Get() }).
				Style(ui.LivePose(func() s.Transform {
					return s.Transform{
						RotateY: a.ruleFlip.Get() - 180, Perspective: 1000,
						OriginX: s.Frac(0.5), OriginY: s.Frac(0.5),
					}
				})).Children(func() {
				a.ruleGraphPanel()
			})
		})
	})
}

func (a *App) ruleGraphPanel() {
	ui.DynamicOn(func() string {
		return fmt.Sprintf("%d|%d|%s", int(a.rulesWidth()), int(a.pageHeight()), a.ruleGraphKey())
	}, func(_ string) {
		a.ruleGraphBody()
	})
}

// ruleGraphKey is the DynamicOn key of the graph body. While the graph is
// hidden it returns the last built key, so editing rules in the card list does
// not rebuild a panel nobody sees; switching the graph on reads the rules
// again, which subscribes this memo and keeps the graph live from then on.
func (a *App) ruleGraphKey() string {
	if !a.ruleGraph.Get() {
		if a.graphKeyCache != "" {
			return a.graphKeyCache
		}
		return "hidden"
	}
	var b strings.Builder
	for _, m := range a.rules.Get() {
		r := m.toConverter()
		b.WriteString(r.Target)
		b.WriteByte(0x1f)
		for _, f := range converter.ReferencedFields([]converter.Rule{r}) {
			b.WriteString(f)
			b.WriteByte(0x1e)
		}
		b.WriteByte(0x1d)
	}
	a.graphKeyCache = b.String()
	return a.graphKeyCache
}

type graphEdge struct{ from, to int }

func (a *App) graphOffsetKey(leftKeys, rightKeys []string) string {
	var b strings.Builder
	for _, k := range leftKeys {
		fmt.Fprintf(&b, "%.1f,", a.graphOffset(k).Get().Y)
	}
	for _, k := range rightKeys {
		fmt.Fprintf(&b, "%.1f,", a.graphOffset(k).Get().Y)
	}
	return b.String()
}

func graphSVG(w, h float32, body string) string {
	return fmt.Sprintf(`<svg width="%g" height="%g" viewBox="0 0 %g %g" fill="none" stroke-linecap="round">%s</svg>`, w, h, w, h, body)
}

func (a *App) graphSourcePreview(field string) string {
	t := a.currentTable()
	if len(t.Rows) == 0 {
		return "—"
	}
	for _, f := range t.Fields {
		if f.Name != field {
			continue
		}
		if f.Column < len(t.Rows[0]) {
			v := strings.TrimSpace(t.Rows[0][f.Column])
			if v == "" {
				return "—"
			}
			return v
		}
	}
	return "—"
}

func (a *App) graphOutputPreview(idx int) string {
	c := a.sampleAt(idx)
	if c.Err != "" {
		return "⚠ " + c.Err
	}
	v := strings.TrimSpace(c.Text)
	if v == "" {
		return "—"
	}
	return v
}

func (a *App) ruleGraphBody() {
	rules := a.snapshotRules()
	if len(rules) == 0 {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text("还没有转换规则").Style(hintStyle)
		})
		return
	}
	targets := make([]string, len(rules))
	rightKeys := make([]string, len(rules))
	seen := map[string]bool{}
	var fields []string
	for ri, r := range rules {
		targets[ri] = strings.TrimSpace(strings.ReplaceAll(r.Target, "\n", " "))
		if targets[ri] == "" {
			targets[ri] = "未命名"
		}
		id := r.ID
		if id == "" {
			id = fmt.Sprintf("row-%d", ri)
		}
		rightKeys[ri] = "R:" + id
		for _, f := range converter.ReferencedFields([]converter.Rule{r}) {
			if !seen[f] {
				seen[f] = true
				fields = append(fields, f)
			}
		}
	}
	columnOrder := map[string]int{}
	for _, f := range a.currentTable().Fields {
		columnOrder[f.Name] = f.Column
	}
	sort.SliceStable(fields, func(i, j int) bool {
		oi, oki := columnOrder[fields[i]]
		oj, okj := columnOrder[fields[j]]
		if oki && okj {
			return oi < oj
		}
		if oki != okj {
			return oki
		}
		return false
	})
	fieldIdx := map[string]int{}
	for i, f := range fields {
		fieldIdx[f] = i
	}
	var edges []graphEdge
	for ri, r := range rules {
		for _, f := range converter.ReferencedFields([]converter.Rule{r}) {
			edges = append(edges, graphEdge{from: fieldIdx[f], to: ri})
		}
	}
	leftKeys := make([]string, len(fields))
	for i, f := range fields {
		leftKeys[i] = "L:" + f
	}
	w := a.rulesWidth() - 20
	if w < 240 {
		w = 240
	}
	const nodeH float32 = 24
	const headerH float32 = 24
	const minStep float32 = 30
	avail := a.pageHeight() - 115
	if avail < 140 {
		avail = 140
	}
	n := len(rules)
	if len(fields) > n {
		n = len(fields)
	}
	need := nodeH + float32(max(0, n-1))*minStep
	areaH := avail
	if areaH < need {
		areaH = need
	}
	totalH := headerH + areaH + 10
	colW := (w - 48) / 2
	if colW < 76 {
		colW = 76
	}
	topFor := func(i, count int) float32 {
		if count <= 1 {
			return (areaH - nodeH) / 2
		}
		return float32(i) * (areaH - nodeH) / float32(count-1)
	}
	nodeTop := func(i, count int) float32 { return headerH + topFor(i, count) }
	x1, x2 := float32(colW), w-float32(colW)

	relatedNode := func(sel, key string) bool {
		if sel == "" || sel == key {
			return false
		}
		for _, e := range edges {
			if (leftKeys[e.from] == sel && rightKeys[e.to] == key) ||
				(rightKeys[e.to] == sel && leftKeys[e.from] == key) {
				return true
			}
		}
		return false
	}
	relatedEdge := func(sel string, e graphEdge) bool {
		return sel != "" && (leftKeys[e.from] == sel || rightKeys[e.to] == sel)
	}
	nodeStyle := func(key string, baseBorder s.Color) s.Attr {
		sel := a.graphSel.Get()
		if sel == "" {
			return s.Of(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(baseBorder), s.Opacity(1))
		}
		if sel == key {
			return s.Of(s.Background(s.Palette.Selection), s.BorderWidth(1), s.BorderColor(s.Palette.Accent), s.Opacity(1))
		}
		if relatedNode(sel, key) {
			ph := a.graphPhase()
			return s.Of(
				s.Background(s.Palette.Accent.Alpha(0.06+0.08*ph)),
				s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.45+0.55*ph)),
				s.Opacity(1),
			)
		}
		return s.Of(s.Opacity(0.38))
	}

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10), s.Overflow(s.Scroll)).Children(func() {
		ui.Box().Style(s.Width(w), s.Height(totalH), s.Position(s.Relative)).Children(func() {
			ui.Box().Label("规则图谱空白").Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(w), s.Height(totalH),
				s.Background(s.Transparent),
			).OnClick(func() { a.clearGraphSelection() })
			ui.Text("源表字段").Style(s.Position(s.Absolute), s.Left(0), s.Top(2), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			ui.Text("新表字段").Style(s.Position(s.Absolute), s.Left(w-colW), s.Top(2), s.FontSize(10), s.TextColor(s.Palette.TextMuted))

			lineY := func(e graphEdge) (float32, float32) {
				y1 := nodeTop(e.from, len(fields)) + nodeH/2 + a.graphOffset(leftKeys[e.from]).Get().Y
				y2 := nodeTop(e.to, len(rules)) + nodeH/2 + a.graphOffset(rightKeys[e.to]).Get().Y
				return y1, y2
			}
			ui.DynamicOn(func() string {
				return fmt.Sprintf("%g|%g|%s", w, totalH, a.graphOffsetKey(leftKeys, rightKeys))
			}, func(_ string) {
				var b strings.Builder
				for _, e := range edges {
					y1, y2 := lineY(e)
					c := (x2 - x1) * 0.45
					fmt.Fprintf(&b, `<path d="M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f" stroke="currentColor" stroke-width="1.2" stroke-opacity="0.42"/><circle cx="%.1f" cy="%.1f" r="2" fill="currentColor"/>`, x1, y1, x1+c, y1, x2-c, y2, x2, y2, x1, y1)
				}
				ui.Icon(ui.MustParseSVG([]byte(graphSVG(w, totalH, b.String())))).Style(
					s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(w), s.Height(totalH),
				).Style(s.Dynamic(func() s.Attr {
					if a.graphSel.Get() != "" {
						return s.Of(s.TextColor(s.Palette.Border))
					}
					return s.Of(s.TextColor(s.Palette.Accent))
				}))
			})

			ui.DynamicOn(func() string {
				return fmt.Sprintf("%s|%s|%.4f", a.graphSel.Get(), a.graphOffsetKey(leftKeys, rightKeys), a.graphPhase())
			}, func(_ string) {
				sel := a.graphSel.Peek()
				ph := a.graphPhase()
				var b strings.Builder
				if sel != "" {
					for _, e := range edges {
						if !relatedEdge(sel, e) {
							continue
						}
						y1, y2 := lineY(e)
						c := (x2 - x1) * 0.45
						fmt.Fprintf(&b, `<path d="M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f" stroke="currentColor" stroke-width="2.1" stroke-dasharray="7 6" stroke-dashoffset="%.1f"/><circle cx="%.1f" cy="%.1f" r="2.3" fill="currentColor"/>`,
							x1, y1, x1+c, y1, x2-c, y2, x2, y2, -ph*14, x1, y1)
						mt := 1 - ph
						bx := mt*mt*mt*x1 + 3*mt*mt*ph*(x1+c) + 3*mt*ph*ph*(x2-c) + ph*ph*ph*x2
						by := mt*mt*mt*y1 + 3*mt*mt*ph*y1 + 3*mt*ph*ph*y2 + ph*ph*ph*y2
						fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="2.4" fill="currentColor"/>`, bx, by)
					}
				}
				ui.Icon(ui.MustParseSVG([]byte(graphSVG(w, totalH, b.String())))).Style(
					s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(w), s.Height(totalH),
					s.TextColor(s.Palette.Accent),
				)
			})

			if len(fields) == 0 {
				ui.Text("当前规则没有引用源字段").Style(s.Position(s.Absolute), s.Left(colW+8), s.Top(headerH+8), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
			}
			makeNode := func(key, label, display string, colX, top float32, baseBorder s.Color, preview func() string, bold bool) {
				off := a.graphOffset(key)
				boundsH := totalH - nodeH
				if boundsH < 0 {
					boundsH = 0
				}
				ui.Box().Label(label).Tooltip(display).Style(
					s.Position(s.Absolute), s.Left(colX), s.Top(top),
					s.Width(colW), s.Height(nodeH), s.Padding(0, 6), s.Radius(5),
					s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
				).Style(s.Dynamic(func() s.Attr { return nodeStyle(key, baseBorder) })).Draggable(off, ui.DraggableOptions{
					Axis:   s.Vertical,
					Bounds: &ui.Rect{X: 0, Y: -top, W: 0, H: boundsH},
					Rigid:  true,
				}).OnClick(func() {
					a.toggleGraphNode(key)
				}).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4)).Children(func() {
						ui.Text(display).Style(s.FontSize(10.5), s.SingleLine(true), s.Grow(1)).Style(s.Dynamic(func() s.Attr {
							if bold {
								return s.Of(s.FontWeight(s.Semibold))
							}
							return s.Of()
						}))
						tipOpen := ui.NewSignal(false)
						eye := ui.Box().Label("值预览 "+display).Style(
							s.Width(14), s.Height(14), s.Align(s.Center), s.Justify(s.Center),
							s.Cursor(s.CursorPointer),
						).OnHover(func(in bool) {
							tipOpen.Set(in)
						})
						eye.Children(func() {
							ui.Icon(iconEye).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
						})
						ui.Popover(eye, tipOpen, func(panel ui.Element) {
							panel.Label("值预览")
							panel.Style(
								s.Width(340), s.MaxWidth(420), s.Padding(10),
								s.Background(s.Palette.Surface),
								s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
								s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: s.RGBA(0, 0, 0, 0.16)}),
							)
							panel.Children(func() {
								ui.Text(preview()).Style(monoStyle, s.FontSize(10.5), s.Wrap(true))
							})
						})
					})
				})
			}
			for i, f := range fields {
				name := strings.ReplaceAll(f, "\n", " ")
				f := f
				i := i
				makeNode(leftKeys[i], "图谱源字段 "+name, name, 0, nodeTop(i, len(fields)), s.Palette.Border, func() string {
					return a.graphSourcePreview(f)
				}, false)
			}
			for j, target := range targets {
				j := j
				target := target
				makeNode(rightKeys[j], "图谱输出列 "+target, target, x2, nodeTop(j, len(rules)), s.Palette.Accent, func() string {
					return a.graphOutputPreview(j)
				}, true)
			}
		})
	})
}

func (a *App) ruleCard(m *RuleModel) {
	m.shift = ui.NewAnimated(0, ui.Smooth)
	ui.Box().Style(s.Position(s.Relative), s.Width(s.Fill)).Style(ui.LivePose(ui.AnimatedPose{Y: m.shift})).Children(func() {
		a.ruleCardBody(m)
		ui.Show(m.dragging.Get, func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Radius(10), s.BorderWidth(1), s.BorderStyle(s.Dashed),
				s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
			).IgnoreInput(true)
		})
	})
}

func (a *App) ruleCardBody(m *RuleModel) {
	fields := a.currentTable().Fields
	names := make([]string, len(fields))
	for i, f := range fields {
		names[i] = f.Name
	}
	sourceIDs := append([]string{""}, names...)
	var card ui.Element
	card = ui.Column().Style(cardStyle)
	card.Style(s.Dynamic(func() s.Attr {
		if m.dragging.Get() {
			return s.Of(s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.18)}))
		}
		if m.dragOver.Get() {
			return s.Of(s.BorderColor(s.Palette.Accent))
		}
		active := a.activeSource.Get()
		if a.activeRule.Get() == m.id || (active != "" && m.usesField(active)) {
			return s.Of(s.BorderColor(s.Palette.Accent))
		}
		return s.Of()
	}))
	card = card.Drag(ruleDrag{m.id}).OnDragging(func(on bool) {
		m.dragging.Set(on)
		if on {
			a.ruleDragging = true
		} else if a.ruleDragging {
			a.finishRuleDrag()
		}
	})
	card.OnDrop(func(v ruleDrag, at ui.Point) {
		if a.ruleDragging {
			a.finishRuleDrag()
		}
	}).OnDragMove(func(v ruleDrag, at ui.Point) {
		if v.id == m.id {
			return
		}
		r := card.Bounds()
		a.moveRuleLive(v.id, m.id, at.Y < r.Center().Y)
	}).OnDragOver(func(v ruleDrag, over bool) {
		m.dragOver.Set(over)
	})
	card.Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Box().Label(func() string {
				a.layout.Get()
				return fmt.Sprintf("拖动第 %d 条规则", m.pos+1)
			}).Tooltip("拖动排序").Style(
				s.Width(14), s.Height(16), s.Radius(4),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorGrab),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Children(func() {
				ui.Icon(iconGrip).Style(s.Width(10), s.Height(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Text(func() string {
				a.layout.Get()
				return fmt.Sprintf("%02d", m.pos+1)
			}).Style(monoStyle, s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Width(18))
			ui.Box().Style(s.Position(s.Relative), s.Grow(1), s.MinWidth(80)).Children(func() {
				ti := ui.TextInput(m.target)
				ti.Placeholder("未命名输出")
				ti.Label("输出列名")
				ti.Style(inputStyle, s.Width(s.Fill), s.Padding(4, 26, 4, 8))
				ti.OnChange(func() {
					m.autoTarget = false
					a.layoutChanged()
				})
				ti.OnSubmit(func() { a.openColumnNameEditor(m) })
				m.targetEl = ti
				ui.Button("").Label("多行编辑列名").Style(
					iconBtnStyle, s.Position(s.Absolute), s.Right(2), s.Top(2),
					s.Width(24), s.Height(26),
				).Tooltip("多行编辑列名（Enter）").OnClick(func() {
					a.openColumnNameEditor(m)
				}).Children(func() {
					ui.Icon(iconMultiline).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.Button("").Label("删除规则").Style(iconBtnStyle).OnClick(func() { a.DeleteRule(m.id) }).Tooltip("删除规则").Children(func() {
				ui.Icon(iconTrash).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Row().Style(s.Gap(5), s.Align(s.Center), s.Padding(0, 0, 0, 18)).Children(func() {
			ui.Icon(iconBendUp).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
			ui.Text("源表").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			ui.Show(m.isJSON, func() {
				a.jsonFieldSelector(m, names)
			}, func() {
				ui.SelectNamed(m.source, sourceIDs, func(v string) string {
					if v == "" {
						return "无来源（空值）"
					}
					return v
				}).Label("来源列").
					Style(inputStyle, s.Grow(1), s.MinWidth(90)).
					OnChange(func() { a.sourceChanged(m) })
			})
		})
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text("转换规则").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			ui.SelectNamed(m.transform, transformOptions(m.transform.Peek()), transformName).
				Label("转换规则类型").
				Style(inputStyle, s.Grow(1), s.MinWidth(90)).
				OnChange(func() { a.transformChanged(m, fields) })
		})
		ui.Show(func() bool { return !m.isJSON() }, func() {
			ui.Column().Style(s.Gap(4), s.Padding(0, 0, 0, 2)).Children(func() {
				a.paramControls(m, names)
			})
		})
		ui.Show(m.isJSON, func() {
			ui.Row().Style(s.Width(func() float32 { return a.ruleCardInnerWidth() }), s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Text("JSON 缩进").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				ui.SelectNamed(m.jsonIndent, []string{"2", "4"}, func(v string) string {
					return v + " 空格"
				}).Label("JSON 缩进选择").Style(inputStyle, s.Height(24), s.Width(76), s.MinWidth(0), s.FontSize(10.5)).OnChange(func() { a.cellsChanged() })
				ui.Checkbox(m.parseJSON, "解析嵌套 JSON").Style(s.FontSize(10.5)).OnChange(func() { a.cellsChanged() })
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Text("新旧字段 key 映射").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				ui.Spacer()
				a.jsonModeTabs(m)
			})
			ui.Show(func() bool { return m.jsonMode.Get() == "rows" }, func() {
				ui.Show(func() bool { return len(m.jsonFields.Get()) > 0 }, func() {
					a.jsonKeyRows(m)
				}, func() {
					ui.Text("先选择组合列，再设置 key 映射").Style(hintStyle)
				})
			}, func() {
				ui.TextArea(m.jsonKeyText).Placeholder("源字段=新key，每行一条；也支持 Tab 或逗号分隔").Label("JSON key 文本映射").
					Style(s.Height(58), s.FontSize(11), s.Padding(4, 8)).OnChange(func() { a.cellsChanged() })
			})
		})
		a.paramBlocks(m)
		ui.Box().Style(s.Padding(6, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text("预览").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.Width(28), s.NoWrap(true)).Tooltip("随规则实时更新")
				ui.Text(func() string {
					a.layout.Get()
					c := a.sampleAt(m.pos)
					if c.Err != "" {
						return "⚠ " + c.Err
					}
					v := c.Short()
					if v == "" {
						return "—"
					}
					return v
				}).Style(s.FontSize(10.5), s.SingleLine(true), s.Grow(1)).Style(s.Dynamic(func() s.Attr {
					a.layout.Get()
					c := a.sampleAt(m.pos)
					if c.Err != "" {
						return s.Of(s.TextColor(s.Palette.Danger))
					}
					return s.Of(s.TextColor(s.Palette.TextMuted))
				})).Tooltip(func() string {
					a.layout.Get()
					c := a.sampleAt(m.pos)
					if c.Err != "" {
						return c.Err
					}
					return c.Text
				})
			})
		})
	})
	m.card = card
	m.cardSet = true
}

func (a *App) paramControls(m *RuleModel, names []string) {
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformTrim) }, func() {
		ui.Text("合并多余空白并去除首尾").Style(hintStyle)
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformCollapse) }, func() {
		ui.Text("合并多余空白，保留首尾").Style(hintStyle)
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformDigits) }, func() {
		ui.Text("仅保留 0-9").Style(hintStyle)
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformNumber) }, func() {
		ui.Text("清除千分位、货币符号与空格").Style(hintStyle)
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformNone) }, func() {
		ui.Text("不做处理，原值直接输出").Style(hintStyle)
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformCase) }, func() {
		ui.Text("大小写").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		ui.SelectNamed(m.caseMode, []string{"upper", "lower"}, func(v string) string {
			if v == "lower" {
				return "小写"
			}
			return "大写"
		}).Label("大小写").Style(inputStyle, s.Width(74)).OnChange(func() { a.cellsChanged() })
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformDate) }, func() {
		ui.Text("格式").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		ui.SelectNamed(m.dateFmt, dateFormats, nil).Label("日期格式").
			Style(inputStyle, s.Width(156)).OnChange(func() { a.cellsChanged() })
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformSplit) }, func() {
		ui.Text("分隔符").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		ui.TextInput(m.delim).Label("分隔符").Style(inputStyle, s.Width(52)).OnChange(func() { a.cellsChanged() })
		ui.Text("取第").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		ui.TextInput(m.splitIdx).Label("取第几段").Style(inputStyle, s.Width(42)).OnChange(func() { a.cellsChanged() })
		ui.Text("段").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformCombine) }, func() {
		ui.Text("附加").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		ui.MultiSelect(m.concat, names).Label("附加列").Placeholder("选择要拼接的列").Style(inputStyle, s.Width(180), s.Grow(1)).OnChange(func() { a.cellsChanged() })
		ui.Text("连接符").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		ui.TextInput(m.sep).Placeholder(`\n 换行`).Label("连接符").
			Tooltip(`支持 \n 换行、\t 制表符`).Style(inputStyle, s.Width(68)).OnChange(func() { a.cellsChanged() })
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformMap) }, func() {
		// The mapping gets its own row so pasted tables are readable.
	})
}

// paramBlocks are the full-width controls, inside the card but below the row.
// Each editor is wrapped in Show so changing the transform swaps it.
func (a *App) paramBlocks(m *RuleModel) {
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformMap) }, func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text("编辑方式").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			ui.Spacer()
			modeTabs(m.mapMode, []modeTab{{"rows", "表格"}, {"text", "文本"}}, func() { a.mapModeChanged(m) })
		})
		ui.Show(func() bool { return m.mapMode.Get() == "rows" }, func() {
			a.mapRowsEditor(m)
		}, func() {
			ui.TextArea(m.mapping).Placeholder("原值=新值，每行一条；也支持 Tab 或逗号分隔").Label("值映射").
				Style(s.Height(70), s.FontSize(11), s.Padding(4, 8)).OnChange(func() { a.cellsChanged() })
		})
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformTemplate) }, func() {
		ui.TextInput(m.tmpl).Placeholder("如 {service}:{intent}").Label("模板").Style(inputStyle).OnChange(func() { a.cellsChanged() })
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformConstant) }, func() {
		ui.TextInput(m.constant).Placeholder("固定值").Label("常量").Style(inputStyle).OnChange(func() { a.cellsChanged() })
	})
	ui.Show(func() bool { return m.transform.Get() == string(converter.TransformCompare) }, func() {
		ui.TextInput(m.compare).Placeholder("如 {service}:{intent} == {模型输出}").Label("比较表达式").
			Style(inputStyle).OnChange(func() { a.cellsChanged() })
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text("结果显示").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			ui.SelectNamed(m.compareStyle, compareStyles, compareStyleLabel).Label("比较结果显示").
				Style(inputStyle, s.Width(100)).OnChange(func() { a.cellsChanged() })
		})
	})
}

func (a *App) mapModeChanged(m *RuleModel) {
	if m.mapMode.Get() == "rows" {
		m.mapRows.Set(a.parseMapRows(m, m.mapping.Get()))
		a.cellsChanged()
		return
	}
	var lines []string
	for _, r := range m.mapRows.Peek() {
		old := strings.TrimSpace(r.old.Get())
		if old == "" {
			continue
		}
		lines = append(lines, old+"="+r.new.Get())
	}
	m.mapping.Set(strings.Join(lines, "\n"))
	a.cellsChanged()
}

func (a *App) parseMapRows(m *RuleModel, text string) []*mapRow {
	var rows []*mapRow
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var old, nw string
		switch {
		case strings.ContainsRune(line, '\t'):
			old, nw, _ = strings.Cut(line, "\t")
		case strings.ContainsRune(line, '='):
			old, nw, _ = strings.Cut(line, "=")
		case strings.ContainsRune(line, ','):
			old, nw, _ = strings.Cut(line, ",")
		default:
			continue
		}
		m.mapSeq++
		rows = append(rows, &mapRow{seq: m.mapSeq, old: ui.NewSignal(strings.TrimSpace(old)), new: ui.NewSignal(strings.TrimSpace(nw))})
	}
	return rows
}

func (a *App) mapRowsEditor(m *RuleModel) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.For(m.mapRows, func(r *mapRow) string { return strconv.Itoa(r.seq) }, func(r *mapRow) {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				oldInput := ui.TextInput(r.old)
				oldInput.Label("原值")
				oldInput.Placeholder("原值")
				oldInput.Style(inputStyle, s.Grow(1))
				oldInput.OnChange(func() { a.cellsChanged() })
				ui.Icon(iconArrow).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
				newInput := ui.TextInput(r.new)
				newInput.Label("新值")
				newInput.Placeholder("新值")
				newInput.Style(inputStyle, s.Grow(1))
				newInput.OnChange(func() { a.cellsChanged() })
				ui.Button("").Label("删除映射").Style(iconBtnStyle).Tooltip("删除映射").OnClick(func() {
					rows := m.mapRows.Peek()
					next := make([]*mapRow, 0, len(rows))
					for _, x := range rows {
						if x != r {
							next = append(next, x)
						}
					}
					m.mapRows.Set(next)
					a.cellsChanged()
				}).Children(func() {
					ui.Icon(iconTrash).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
		if len(m.mapRows.Peek()) == 0 {
			ui.Text("还没有映射，点下面添加").Style(hintStyle)
		}
		ui.Button("添加映射").Style(panelActionStyle).OnClick(func() {
			m.mapSeq++
			rows := append(append([]*mapRow(nil), m.mapRows.Peek()...), &mapRow{seq: m.mapSeq, old: ui.NewSignal(""), new: ui.NewSignal("")})
			m.mapRows.Set(rows)
			a.cellsChanged()
		})
	})
}

func (a *App) jsonModeChanged(m *RuleModel) {
	if m.jsonMode.Get() == "text" {
		var lines []string
		for _, f := range m.jsonFields.Peek() {
			key := m.jsonKeys[f]
			if strings.TrimSpace(key) == "" {
				key = f
			}
			lines = append(lines, f+"="+key)
		}
		m.jsonKeyText.Set(strings.Join(lines, "\n"))
		a.cellsChanged()
		return
	}
	text := m.jsonKeyText.Get()
	if strings.TrimSpace(text) == "" {
		// A blank text mirror must not wipe the ordered selection when the
		// user switches back to the rows tab.
		a.cellsChanged()
		return
	}
	var fields []string
	keys := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var field, key string
		switch {
		case strings.ContainsRune(line, '\t'):
			field, key, _ = strings.Cut(line, "\t")
		case strings.ContainsRune(line, '='):
			field, key, _ = strings.Cut(line, "=")
		case strings.ContainsRune(line, ','):
			field, key, _ = strings.Cut(line, ",")
		default:
			continue
		}
		field, key = strings.TrimSpace(field), strings.TrimSpace(key)
		if field == "" {
			continue
		}
		fields = append(fields, field)
		if key != "" {
			keys[field] = key
		}
	}
	m.jsonFields.Set(fields)
	m.jsonKeys = keys
	a.cellsChanged()
}

type modeTab struct{ id, label string }

func modeTabs(current *ui.Signal[string], tabs []modeTab, changed func()) {
	ui.Row().Style(s.Padding(2), s.Gap(2), s.Radius(7), s.Background(s.Palette.SurfaceHover)).Children(func() {
		for _, opt := range tabs {
			opt := opt
			ui.Button(opt.label).Style(
				s.Height(22), s.Padding(2, 8), s.BorderWidth(0), s.Radius(5),
				s.FontSize(10.5), s.Background(s.Transparent), s.TextColor(s.Palette.TextMuted),
			).Style(s.Dynamic(func() s.Attr {
				if current.Get() == opt.id {
					return s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold))
				}
				return s.Of()
			})).OnClick(func() {
				current.Set(opt.id)
				changed()
			})
		}
	})
}

func (a *App) jsonModeTabs(m *RuleModel) {
	modeTabs(m.jsonMode, []modeTab{{"rows", "表格"}, {"text", "文本"}}, func() { a.jsonModeChanged(m) })
}

// jsonFieldSelector chooses the JSON fields. New fields go to the end, so the
// selection order is the order compileJSON writes.
func (a *App) jsonFieldSelector(m *RuleModel, names []string) {
	pick := ui.NewSignalFunc(append([]string(nil), m.jsonFields.Peek()...), equalStrings)
	ui.WatchFunc(m.jsonFields.Get, func(v, _ []string) {
		if equalStrings(pick.Peek(), v) {
			return
		}
		pick.Set(append([]string(nil), v...))
	}, equalStrings)
	ui.MultiSelect(pick, names).Label("组合列").Placeholder("选择要组合的列").
		Style(inputStyle, s.Grow(1), s.MinWidth(90)).
		OnChange(func() {
			prev := m.jsonFields.Peek()
			next := mergeSelectionOrder(prev, pick.Peek())
			pick.Set(next)
			if equalStrings(prev, next) {
				return
			}
			m.jsonFields.Set(next)
			a.syncJSONKeyText(m)
			a.cellsChanged()
		})
}

// mergeSelectionOrder keeps the order fields were first chosen in, and adds
// newly chosen ones in the order MultiSelect reports them.
func mergeSelectionOrder(prev, next []string) []string {
	remaining := make(map[string]bool, len(next))
	for _, f := range next {
		remaining[f] = true
	}
	out := make([]string, 0, len(next))
	for _, f := range prev {
		if remaining[f] {
			out = append(out, f)
			delete(remaining, f)
		}
	}
	for _, f := range next {
		if remaining[f] {
			out = append(out, f)
			delete(remaining, f)
		}
	}
	return out
}

func (a *App) jsonKeyRows(m *RuleModel) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
		ui.For(m.jsonFields, func(name string) string { return name }, func(name string) {
			a.jsonFieldRow(m, name)
		})
	})
}

func (a *App) jsonFieldRow(m *RuleModel, name string) {
	dragging := ui.NewSignal(false)
	shift := ui.NewAnimated(0, ui.Smooth)
	if m.jsonEls == nil {
		m.jsonEls = map[string]ui.Element{}
		m.jsonShifts = map[string]*ui.Animated{}
	}
	m.jsonShifts[name] = shift
	var wrap ui.Element
	wrap = ui.Box().Style(s.Position(s.Relative), s.Width(func() float32 { return a.ruleCardInnerWidth() })).Style(ui.LivePose(ui.AnimatedPose{Y: shift})).Children(func() {
		a.jsonFieldRowBody(m, name, dragging)
		ui.Show(dragging.Get, func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Radius(6), s.BorderWidth(1), s.BorderStyle(s.Dashed),
				s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
			).IgnoreInput(true)
		})
	})
	m.jsonEls[name] = wrap
}

func (a *App) jsonFieldRowBody(m *RuleModel, name string, dragging *ui.Signal[bool]) {
	cur := m.jsonKeys[name]
	if strings.TrimSpace(cur) == "" {
		cur = name
	}
	key := ui.NewSignal(cur)
	over := ui.NewSignal(false)
	var row ui.Element
	row = ui.Row().Style(s.Width(s.Fill), s.AlignSelf(s.Stretch), s.Gap(4), s.Align(s.Center)).Style(s.Dynamic(func() s.Attr {
		if dragging.Get() {
			return s.Of(s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: s.RGBA(0, 0, 0, 0.16)}))
		}
		if over.Get() {
			return s.Of(s.Radius(6), s.Background(s.Palette.Selection))
		}
		return s.Of()
	}))
	row = row.Drag(jsonFieldDrag{rule: m.id, field: name}).OnDragging(func(on bool) {
		dragging.Set(on)
		if on {
			a.jsonFieldDragging = true
		} else if a.jsonFieldDragging {
			a.finishJSONFieldDrag(m)
		}
	})
	row.OnDrop(func(v jsonFieldDrag, at ui.Point) {
		if v.rule != m.id {
			return
		}
		over.Set(false)
		if a.jsonFieldDragging {
			a.finishJSONFieldDrag(m)
		}
	}).OnDragMove(func(v jsonFieldDrag, at ui.Point) {
		if v.rule != m.id || v.field == name {
			return
		}
		r := row.Bounds()
		a.moveJSONFieldLive(m, v.field, name, at.Y < r.Center().Y)
	}).OnDragOver(func(v jsonFieldDrag, in bool) {
		if v.rule == m.id {
			over.Set(in)
		}
	})
	row.Children(func() {
		ui.Box().Label("拖动 JSON 字段 "+name).Tooltip("拖动排序").Style(
			s.Width(12), s.Height(26), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorGrab),
		).Children(func() {
			ui.Icon(iconGrip).Style(s.Width(9), s.Height(11), s.TextColor(s.Palette.TextMuted))
		})
		ui.Show(func() bool { return a.rulesWidth() >= 260 }, func() {
			nt := ui.TextInput(ui.NewSignal(name))
			nt.ReadOnly(true)
			nt.Label("JSON 源字段 " + name)
			nt.Style(inputStyle, s.Height(26), s.FontSize(11), s.Width(96), s.MinWidth(60))
			ui.Icon(iconArrow).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
		})
		ti := ui.TextInput(key)
		ti.Label("JSON key")
		ti.Placeholder(name)
		ti.Style(inputStyle, s.Grow(1), s.MinWidth(0), s.Height(26), s.FontSize(11))
		ti.OnChange(func() {
			m.jsonKeys[name] = strings.TrimSpace(key.Get())
			a.cellsChanged()
		})
		ui.Button("").Label("删除 JSON 字段 "+name).Style(iconBtnStyle, s.Width(20), s.MinWidth(20)).Tooltip("从 JSON 中移除该字段").OnClick(func() {
			a.toggleJSONField(m, name)
		}).Children(func() {
			ui.Icon(iconTrash).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (a *App) transformChanged(m *RuleModel, fields []converter.Field) {
	t := converter.Transform(m.transform.Get())
	m.defaultForTransform(t, fields)
	if strings.TrimSpace(m.target.Get()) == "" || m.autoTarget {
		switch t {
		case converter.TransformJSON:
			m.target.Set("JSON")
			m.autoTarget = false
		case converter.TransformConstant:
			m.target.Set("固定值")
			m.autoTarget = false
		case converter.TransformCompare:
			m.target.Set("比较结果")
			m.autoTarget = false
		case converter.TransformTemplate:
			m.target.Set("拼接结果")
			m.autoTarget = false
		default:
			if m.source.Get() != "" {
				m.target.Set(m.source.Get())
				m.autoTarget = true
			}
		}
	}
	a.layoutChanged()
}

func (a *App) sourceChanged(m *RuleModel) {
	src := strings.TrimSpace(m.source.Get())
	if src == "" {
		if m.autoTarget || strings.TrimSpace(m.target.Get()) == "" {
			m.target.Set(a.uniqueOutputName("新字段"))
			m.autoTarget = true
		}
		switch converter.Transform(m.transform.Peek()) {
		case converter.TransformConstant, converter.TransformTemplate, converter.TransformJSON, converter.TransformCompare, converter.TransformCombine:
		default:
			m.transform.Set(string(converter.TransformConstant))
			m.constant.Set("")
		}
		a.layoutChanged()
		return
	}
	if converter.Transform(m.transform.Get()) == converter.TransformConstant && strings.TrimSpace(m.constant.Get()) == "" {
		m.transform.Set(string(converter.TransformNone))
	}
	if m.autoTarget || strings.TrimSpace(m.target.Get()) == "" {
		m.target.Set(src)
		m.autoTarget = true
	}
	a.layoutChanged()
}

func (a *App) previewPanel() {
	ui.Column().Style(panelStyle, s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(panelHeadStyle, s.Align(s.Center), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(7), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Button("").Label("收起转换规则").Style(miniIconBtnStyle).Tooltip(func() string {
					if a.collapsed.Get() {
						return "展开"
					}
					return "收起"
				}).OnClick(a.ToggleCollapsed).Children(func() {
					ui.Show(func() bool { return !a.collapsed.Get() }, func() {
						ui.Icon(iconCollapse).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
					}, func() {
						ui.Icon(iconCollapseRight).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
					})
				})
				ui.Text("新表预览").Style(s.FontSize(13), s.FontWeight(s.Semibold))
				ui.Show(func() bool { return a.sideWidth() >= 220 }, func() {
					ui.Text(func() string {
						p := a.preview.Get()
						if p == nil {
							return ""
						}
						if p.PreviewLen < p.TotalRows {
							return fmt.Sprintf("前 %d 行", p.PreviewLen)
						}
						return fmt.Sprintf("全部 %d 行", p.TotalRows)
					}).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				})
			})
			ui.Show(func() bool { return a.sideWidth() >= 480 }, func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					a.stat(func() string {
						t := a.table.Get()
						if t == nil {
							return "0"
						}
						return strconv.Itoa(len(t.Rows))
					}, "数据行")
					a.stat(func() string {
						p := a.preview.Get()
						if p == nil {
							return "0"
						}
						return strconv.Itoa(p.RuleCount)
					}, "新表字段")
					a.stat(func() string {
						p := a.preview.Get()
						if p == nil {
							return "0"
						}
						return strconv.Itoa(p.Issues)
					}, "校验问题")
					a.stat(func() string {
						p := a.preview.Get()
						if p == nil {
							return "100%"
						}
						return strconv.Itoa(p.Success) + "%"
					}, "通过率")
				})
			})
			ui.Spacer()
			a.previewStatus()
		})
		ui.DynamicOn(a.layout.Get, func(_ int) {
			a.previewTable()
		})
	})
}

func (a *App) stat(value func() string, label string) {
	ui.Column().Style(statTileStyle, s.Gap(0)).Children(func() {
		ui.Text(value).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.SingleLine(true))
		ui.Text(label).Style(s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	})
}

func (a *App) previewTable() {
	rules := append([]*RuleModel(nil), a.rules.Peek()...)
	p := a.preview.Peek()
	if len(rules) == 0 {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
			ui.Column().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Text("暂无可预览的字段").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
				ui.Text("先在「转换规则」中新建一列").Style(hintStyle)
			})
		})
		return
	}
	rows := 0
	if p != nil {
		rows = p.PreviewLen
	}
	items := make([]int, rows)
	for i := range items {
		items[i] = i
	}
	cols := make([]ui.TableColumn, len(rules)+1)
	cols[0] = ui.TableColumn{Title: "#", Width: 44, RowHeader: true, Fixed: true, Frozen: true}
	for i, m := range rules {
		r := m.toConverter()
		title := converter.TargetName(r)
		width := float32(104 + len([]rune(title))*7)
		if width < 110 {
			width = 110
		}
		if width > 260 {
			width = 260
		}
		if r.Transform == converter.TransformJSON {
			width = 250
		}
		cols[i+1] = ui.TableColumn{Title: title, ID: m.id, Width: width, MinWidth: 88}
	}
	ui.Table(items, func(i int) int { return i }, cols, func(i, col int) {
		if col == 0 {
			ui.Text(strconv.Itoa(i+1)).Style(monoStyle, s.TextColor(s.Palette.TextMuted))
			return
		}
		m := rules[col-1]
		isJSON := m.isJSONPeek()
		ui.Text(func() string {
			c := a.previewAt(i, col-1)
			v := c.Short()
			if c.Err != "" {
				if v == "" {
					v = "—"
				}
				return "⚠ " + v
			}
			if v == "" {
				return "—"
			}
			return v
		}).Style(s.FontSize(11.5), s.SingleLine(true)).Style(s.Dynamic(func() s.Attr {
			c := a.previewAt(i, col-1)
			if c.Err != "" {
				return s.Of(s.TextColor(s.Palette.Danger))
			}
			if isJSON {
				return s.Of(s.Font("Cascadia Mono"), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
			}
			return s.Of(s.TextColor(s.Palette.Text))
		})).Tooltip(func() string {
			c := a.previewAt(i, col-1)
			if c.Err != "" {
				return c.Err + "\n\n" + c.Text
			}
			if c.Object != nil {
				return c.Text
			}
			return c.Text
		})
	}).RowHeight(34).VirtualColumns().RowLabel(func(i int) string {
		return fmt.Sprintf("第 %d 行", i+1)
	}).Label("转换结果预览").Style(s.Width(s.Fill), s.Grow(1))
}

func (a *App) previewStatus() {
	ui.Show(func() bool { return a.preview.Get() != nil }, func() {
		ui.Box().Style(s.Padding(3, 8), s.Radius(9), s.Background(s.Palette.SurfaceHover)).Tooltip(func() string {
			p := a.preview.Get()
			if p == nil {
				return ""
			}
			if p.Issues == 0 {
				return "全部字段通过校验，可导出"
			}
			lines := []string{fmt.Sprintf("校验问题 %d", p.Issues)}
			shown := p.IssueList
			if len(shown) > 4 {
				shown = shown[:4]
			}
			for _, it := range shown {
				lines = append(lines, fmt.Sprintf("第 %d 行 · %s：%s", it.Row, it.Target, it.Msg))
			}
			if p.Issues > len(shown) {
				lines = append(lines, fmt.Sprintf("另有 %d 条未显示", p.Issues-len(shown)))
			}
			return strings.Join(lines, "\n")
		}).Children(func() {
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Dynamic(func() {
					p := a.preview.Get()
					if p == nil {
						return
					}
					if p.Issues == 0 {
						ui.Icon(iconCheck).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Success))
						ui.Show(func() bool { return a.sideWidth() >= 240 }, func() {
							ui.Text("校验通过").Style(s.FontSize(10.5), s.TextColor(s.Palette.Success), s.NoWrap(true))
						})
						return
					}
					ui.Icon(iconWarn).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Danger))
					ui.Show(func() bool { return a.sideWidth() >= 240 }, func() {
						ui.Text(fmt.Sprintf("%d 个问题", p.Issues)).Style(s.FontSize(10.5), s.TextColor(s.Palette.Danger), s.NoWrap(true))
					})
				})
			})
		})
	})
}

func (a *App) countBadge(value func() int) {
	ui.Box().Style(s.Padding(0, 6), s.Radius(9), s.Background(s.Palette.SurfaceHover)).Children(func() {
		ui.Text(func() string { return strconv.Itoa(value()) }).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	})
}

func (a *App) dialogs() {
	ui.Dialog(a.aboutOpen, func(panel ui.Element) {
		panel.Label("关于 FieldGo").Style(s.Width(410), s.Padding(20))
		ui.Column().Style(s.Gap(10)).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(34), s.Height(34), s.Radius(7), s.Background(s.Palette.SurfaceHover), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(iconGrid).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
				})
				ui.Column().Style(s.Gap(0)).Children(func() {
					ui.Text("FieldGo").Style(s.FontSize(16), s.FontWeight(s.Semibold))
					ui.Text("版本 " + appVersion + " · 原生桌面版").Style(mutedStyle)
				})
			})
			ui.Text("导入一张或多张源表，从源表字段生成一张新的输出表，实时预览并导出。").Style(s.FontSize(12), s.Wrap(true))
			ui.Text("输入：.xlsx · .xlsm · .xls · .csv · .tsv · .jsonl · .json").Style(mutedStyle, s.Wrap(true))
			ui.Text("输出：.xlsx · .csv · .tsv · .jsonl · .json").Style(mutedStyle, s.Wrap(true))
			ui.Text("内置「全链路表格转换」预设；用户规则保存在应用数据目录的 rules/，可保存、重命名、导出或导入。").Style(mutedStyle, s.Wrap(true))
			ui.Text("所有数据只在本机处理，不会上传。").Style(s.FontSize(12), s.TextColor(s.Palette.Success))
			ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button("使用文档").Style(s.Height(28)).Tooltip(docsURL).OnClick(a.OpenDocs)
				ui.PrimaryButton("知道了").OnClick(func() { a.aboutOpen.Set(false) })
			})
		})
	})
	ui.Dialog(a.shortcutsOpen, func(panel ui.Element) {
		panel.Label("键盘快捷键").Style(s.Width(400), s.Padding(20))
		ui.Column().Style(s.Gap(10)).Children(func() {
			ui.Text("键盘快捷键").Style(s.FontSize(15), s.FontWeight(s.Semibold))
			for _, row := range [][2]string{
				{"打开源表", "Ctrl O"}, {"导出新表", "Ctrl S"},
				{"导出当前规则", "Ctrl Shift E"}, {"导入规则", "Ctrl Shift I"},
				{"新增列", "Ctrl Shift N"},
				{"设置", "Ctrl ,"}, {"全屏 / 还原", "F11"}, {"关闭对话框", "Esc"},
			} {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Gap(16)).Children(func() {
					ui.Text(row[0]).Style(s.FontSize(12))
					ui.Text(row[1]).Style(monoStyle, s.TextColor(s.Palette.TextMuted))
				})
			}
			ui.Row().Style(s.Justify(s.End)).Children(func() {
				ui.PrimaryButton("关闭").OnClick(func() { a.shortcutsOpen.Set(false) })
			})
		})
	})
	ui.Dialog(a.ruleDeleteOpen, func(panel ui.Element) {
		panel.Label("删除规则").Style(s.Width(400), s.Padding(18))
		ui.Column().Style(s.Gap(10)).Children(func() {
			ui.Text(fmt.Sprintf("删除用户规则「%s」？", a.ruleDeleteName)).Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.Text("规则文件会从当前工具的 rules/ 目录删除，无法撤销；当前会切换到内置预设。").Style(hintStyle)
			ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button("取消").Style(s.Height(28)).OnClick(func() { a.ruleDeleteOpen.Set(false) })
				ui.Button("删除").Style(s.Height(28), s.TextColor(s.Palette.Danger)).OnClick(a.confirmDeleteRule)
			})
		})
	})
	ui.Dialog(a.columnNameOpen, func(panel ui.Element) {
		panel.Label("编辑输出列名").Style(s.Width(420), s.Padding(18))
		ui.Column().Style(s.Gap(10)).Children(func() {
			ui.Text("输出列名").Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.Text("列名可以换行；换行会保留在导出表头中。").Style(hintStyle)
			ui.TextArea(a.columnNameValue).Label("输出列名").Style(
				s.Width(s.Fill), s.Height(120), s.FontSize(12), s.Padding(6, 8),
			)
			ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button("取消").Style(s.Height(28)).OnClick(func() { a.columnNameOpen.Set(false) })
				ui.PrimaryButton("保存").Style(s.Height(28)).OnClick(a.saveColumnName)
			})
		})
	})
	ui.Dialog(a.ruleNameOpen, func(panel ui.Element) {
		panel.Label("规则名称").Style(s.Width(380), s.Padding(18))
		ui.Column().Style(s.Gap(10)).Children(func() {
			ui.Text(func() string {
				if a.ruleNameMode == "rename" {
					return "重命名用户规则"
				}
				return "把当前转换规则保存为用户规则"
			}).Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.Text("用户规则会保存在应用数据目录的 rules/ 中，可随时重命名、导出或继续编辑。").Style(hintStyle)
			ui.TextInput(a.ruleNameValue).Label("规则名称").Style(s.Width(s.Fill))
			ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button("取消").Style(s.Height(28)).OnClick(func() { a.ruleNameOpen.Set(false) })
				ui.PrimaryButton("保存").Style(s.Height(28)).OnClick(a.confirmRuleName)
			})
		})
	})
	a.settingsDialog()
	a.standQueryDialogs()
}

func (a *App) settingsDialog() {
	ui.Dialog(a.settingsOpen, func(panel ui.Element) {
		panel.Label("设置").Style(
			s.Width(func() s.Length {
				w := a.c.Size().Get().Width - 40
				if w > 660 {
					w = 660
				}
				if w < 300 {
					w = 300
				}
				return s.Px(w)
			}),
			s.Height(func() s.Length {
				h := a.c.Size().Get().Height - 90
				if h > 560 {
					h = 560
				}
				if h < 320 {
					h = 320
				}
				return s.Px(h)
			}),
			s.Padding(0), s.Overflow(s.Clip),
		)
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(
				s.Width(func() s.Length {
					if a.c.Size().Get().Width < 520 {
						return s.Px(132)
					}
					return s.Px(164)
				}),
				s.Height(s.Fill), s.Padding(10), s.Gap(2),
				s.Background(s.Palette.SurfaceHover),
				s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Text("设置").Style(s.FontSize(16), s.FontWeight(s.Semibold), s.Padding(4, 8, 10, 8))
				a.settingsNavItem(0, "外观", iconSun)
				a.settingsNavItem(1, "数据目录", iconOpen)
				a.settingsNavItem(2, "关于", iconHelp)
				ui.Spacer()
				ui.Text("FieldGo "+appVersion).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.Padding(4, 8))
			})
			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Padding(18, 18, 14, 18), s.Gap(10)).Children(func() {
				ui.Text(func() string {
					return []string{"外观", "数据目录", "关于"}[a.settingsPage.Get()]
				}).Style(s.FontSize(18), s.FontWeight(s.Semibold))
				ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.DynamicOn(a.settingsPage.Get, func(_ int) {
						switch a.settingsPage.Get() {
						case 0:
							a.settingsAppearance()
						case 1:
							a.settingsData()
						default:
							a.settingsAbout()
						}
					})
				})
				ui.Row().Style(s.Justify(s.End)).Children(func() {
					ui.PrimaryButton("完成").OnClick(func() { a.settingsOpen.Set(false) })
				})
			})
		})
	})
}

func (a *App) settingsNavItem(idx int, title string, icon *ui.SVG) {
	active := func() bool { return a.settingsPage.Get() == idx }
	ui.Button("").Label(title).Style(
		s.Width(s.Fill), s.Height(34), s.Padding(4, 8), s.Gap(8), s.Radius(7),
		s.Background(s.Transparent), s.BorderWidth(0), s.Justify(s.Start),
	).Style(s.Dynamic(func() s.Attr {
		if active() {
			return s.Of(s.Background(s.Palette.Surface))
		}
		return s.Of()
	})).OnClick(func() { a.settingsPage.Set(idx) }).Children(func() {
		ui.Row().Style(s.Gap(9), s.Align(s.Center)).Children(func() {
			ui.Icon(icon).Style(s.Width(14), s.Height(14)).Style(s.Dynamic(func() s.Attr {
				if active() {
					return s.Of(s.TextColor(s.Palette.Accent))
				}
				return s.Of(s.TextColor(s.Palette.TextMuted))
			}))
			ui.Text(title).Style(s.FontSize(12)).Style(s.Dynamic(func() s.Attr {
				if active() {
					return s.Of(s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold))
				}
				return s.Of(s.TextColor(s.Palette.TextMuted))
			}))
		})
	})
}

func (a *App) settingsAppearance() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text("配色").Style(s.FontSize(13), s.FontWeight(s.Semibold))
		ui.Text("深色模式会应用到整个窗口；跟随系统会随桌面外观切换。").Style(hintStyle)
		ui.Segmented(a.appearance, "跟随系统", "浅色", "深色").FillEqually().Label("外观")
		ui.Divider()
		ui.Text("当前主题").Style(s.FontSize(13), s.FontWeight(s.Semibold))
		ui.Text(func() string {
			return []string{"跟随系统", "浅色", "深色"}[a.appearance.Get()]
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Divider()
		a.settingsZoom()
	})
}

func (a *App) settingsZoom() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text("界面缩放（50 – 200）").Style(s.FontSize(13), s.FontWeight(s.Semibold))
		ui.Text("拖动滑块或选择下方比例，缩放会立即应用到整个窗口。").Style(hintStyle)
		ui.Box().Style(s.Width(s.Fill), s.Height(44), s.Position(s.Relative)).OnHover(a.zoomHover.Set).Children(func() {
			ui.Show(func() bool { return a.zoomHover.Get() || a.zoomPress.Get() }, func() {
				ui.Box().Label("当前缩放").IgnoreInput(true).Style(
					s.Position(s.Absolute), s.Top(0), s.Width(44), s.Height(20), s.Padding(0),
					s.Radius(5), s.Background(s.Palette.Text), s.Align(s.Center), s.Justify(s.Center),
				).Style(s.Dynamic(func() s.Attr {
					z := a.zoomPercent.Get()
					left := (z - zoomMin) / (zoomMax - zoomMin) * 100
					return s.Of(s.Left(s.Percent(float32(left))), s.Translate(-22, 0))
				})).Children(func() {
					ui.Text(func() string { return fmt.Sprintf("%.0f%%", a.zoomPercent.Get()) }).Style(
						s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Background), s.NoWrap(true),
					)
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End)).Children(func() {
				ui.Slider(a.zoomPercent, zoomMin, zoomMax).Label("缩放比例").OnPress(a.zoomPress.Set).Style(s.Width(s.Fill), s.Height(22))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			for _, preset := range []float64{50, 75, 100, 125, 150, 200} {
				p := preset
				ui.Button(fmt.Sprintf("%.0f%%", p)).Style(
					s.Grow(1), s.Height(28), s.Padding(0), s.FontSize(11.5), s.Justify(s.Center),
				).Style(s.Dynamic(func() s.Attr {
					if int(a.zoomPercent.Get()+0.5) == int(p) {
						return s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderWidth(0))
					}
					return s.Of()
				})).OnClick(func() { a.zoomPercent.Set(p) })
			}
		})
		ui.Divider()
		ui.Button("恢复默认缩放").Style(s.Height(28), s.FontSize(11.5)).OnClick(func() { a.zoomPercent.Set(100) })
	})
}

func (a *App) settingsData() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text("数据目录").Style(s.FontSize(13), s.FontWeight(s.Semibold))
		ui.Text("FieldGo 由多个工具组成。每个工具的工作区、项目、规则与运行记录分别保存在 tools/<工具>/ 下；外观与窗口等全局设置保存在 app.json。源表不会被复制，仍从原文件读取。").Style(hintStyle)
		ui.Divider()
		ui.Text("存储位置").Style(s.FontSize(12), s.FontWeight(s.Semibold))
		dir, err := dataDir()
		if err != nil {
			ui.Text("应用数据目录不可用："+err.Error()).Style(s.FontSize(11), s.TextColor(s.Palette.Danger), s.Wrap(true))
		} else {
			ui.Text(dir).Style(s.Font(monoStyleFont()), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
		}
		ui.Text("全局配置  app.json   外观、缩放").Style(s.Font(monoStyleFont()), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
		ui.Text("工具数据").Style(s.FontSize(12), s.FontWeight(s.Semibold))
		for _, tool := range fieldgoTools {
			a.settingsToolCard(tool)
		}
		ui.Text("更多批处理工具将在后续加入，并各自使用独立目录。").Style(mutedStyle)
		ui.Text("导入 / 导出规则可在「转换规则 → 规则」菜单中操作。").Style(mutedStyle)
	})
}

func (a *App) settingsToolCard(tool fieldgoTool) {
	dir, _ := store.ToolDir(tool.ID)
	if tool.ID == store.StandQueryTool {
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(12, 12, 10, 12), s.Gap(6),
			s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Radius(7),
		).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(tool.Title).Style(s.FontSize(12), s.FontWeight(s.Semibold))
					ui.Text("tools/"+tool.ID+"/").Style(s.Font(monoStyleFont()), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				})
				ui.Button("打开工具目录").Style(s.Height(28), s.FontSize(11.5)).OnClick(func() {
					if dir, err := store.ToolDir(tool.ID); err == nil {
						_ = osMkdirAll(dir)
						if err := mygo.Shell.OpenPath(dir); err != nil {
							a.toastError("无法打开文件夹：" + err.Error())
						}
					}
				})
			})
			ui.Text("config.json      工具设置与列映射（含本机 API Key）\ncache.jsonl      生成结果内容哈希缓存\nruns/            生成与导出运行记录\nprojects/        输入表项目").Style(s.Font(monoStyleFont()), s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
		})
		return
	}
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(12, 12, 10, 12), s.Gap(6),
		s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Radius(7),
	).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text(tool.Title).Style(s.FontSize(12), s.FontWeight(s.Semibold))
				ui.Text("tools/"+tool.ID+"/").Style(s.Font(monoStyleFont()), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			})
			if tool.Ready {
				ui.Button("打开工具目录").Style(s.Height(28), s.FontSize(11.5)).OnClick(func() {
					if dir, err := store.ToolDir(tool.ID); err == nil {
						_ = osMkdirAll(dir)
						if err := mygo.Shell.OpenPath(dir); err != nil {
							a.toastError("无法打开文件夹：" + err.Error())
						}
					}
				})
			} else {
				ui.Text("即将加入").Style(mutedStyle)
			}
		})
		if tool.Ready {
			ui.Text("workspace.json   当前项目、页签与示例\nprojects/        批处理项目，每个项目一个 JSON\nrules/           可复用的规则集\nruns/            导出运行记录").Style(s.Font(monoStyleFont()), s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
			rules := 0
			if dir != "" {
				rules = len(listUserRules(tool.ID))
			}
			ui.Text(fmt.Sprintf("规则 %d 套 · 内置预设 1 套", rules)).Style(mutedStyle)
		} else {
			ui.Text("该工具的数据目录将在开放后启用。").Style(mutedStyle)
		}
	})
}

func (a *App) settingsAbout() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text("FieldGo "+appVersion).Style(s.FontSize(15), s.FontWeight(s.Semibold))
		ui.Text("表格批处理工具集：当前包含「表格转换」与「stand_query 生成」。").Style(hintStyle)
		ui.Divider()
		ui.Text("支持格式：xlsx、xls、csv、tsv、txt、jsonl").Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
		ui.Text("MyGo 原生界面 · 本地转换，不上传数据").Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
		ui.Divider()
		ui.Text("https://github.com/Anymore0010/FieldGo").Style(s.Font(monoStyleFont()), s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Wrap(true)).Selectable()
	})
}
