package app

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Anymore0010/FieldGo/internal/converter"
)

// RuleModel is one rule card's editable state. Each control edits its own
// signal, so changing a mapping never rebuilds the card; the app recompiles the
// preview when a signal changes.
type RuleModel struct {
	id  string
	pos int
	typ converter.ValueType

	source    *ui.Signal[string]
	concat    *ui.Signal[[]string]
	transform *ui.Signal[string]
	target    *ui.Signal[string]

	caseMode     *ui.Signal[string]
	dateFmt      *ui.Signal[string]
	mapping      *ui.Signal[string]
	mapMode      *ui.Signal[string]
	mapRows      *ui.Signal[[]*mapRow]
	mapSeq       int
	delim        *ui.Signal[string]
	splitIdx     *ui.Signal[string]
	sep          *ui.Signal[string]
	tmpl         *ui.Signal[string]
	constant     *ui.Signal[string]
	compare      *ui.Signal[string]
	compareStyle *ui.Signal[string]

	jsonFields  *ui.Signal[[]string]
	jsonKeys    map[string]string
	jsonMode    *ui.Signal[string]
	jsonKeyText *ui.Signal[string]
	jsonIndent  *ui.Signal[string]
	parseJSON   *ui.Signal[bool]

	autoTarget bool
	targetEl   *ui.TextInputElement
	card       ui.Element
	cardSet    bool
	shift      *ui.Animated
	jsonEls    map[string]ui.Element
	jsonShifts map[string]*ui.Animated

	dragOver *ui.Signal[bool]
	dragging *ui.Signal[bool]
}

func newRuleModel(a *App, r converter.Rule, fields []converter.Field) *RuleModel {
	if r.ID == "" {
		r.ID = a.nextID()
	}
	if r.Transform == "" {
		r.Transform = converter.TransformNone
	}
	m := &RuleModel{
		id:           r.ID,
		typ:          r.Type,
		source:       ui.NewSignal(r.Source),
		concat:       ui.NewSignalFunc(combineFieldsOf(r), equalStrings),
		transform:    ui.NewSignal(string(r.Transform)),
		target:       ui.NewSignal(r.Target),
		caseMode:     ui.NewSignal(defaultString(r.Params.CaseMode, "upper")),
		dateFmt:      ui.NewSignal(defaultString(r.Params.DateFormat, "YYYY-MM-DD")),
		mapping:      ui.NewSignal(r.Params.Mapping),
		mapMode:      ui.NewSignal(defaultString(r.Params.MapMode, inferMapMode(r.Params))),
		mapRows:      ui.NewSignalFunc(makeMapRows(r.Params.MapEntries), nil),
		delim:        ui.NewSignal(defaultString(r.Params.Delimiter, ",")),
		splitIdx:     ui.NewSignal(strconv.Itoa(maxInt(r.Params.SplitIndex, 0))),
		sep:          ui.NewSignal(defaultString(r.Params.Separator, " · ")),
		tmpl:         ui.NewSignal(r.Params.Template),
		constant:     ui.NewSignal(r.Params.Constant),
		compare:      ui.NewSignal(r.Params.CompareExpr),
		compareStyle: ui.NewSignal(defaultString(r.Params.CompareStyle, "zh")),
		jsonFields:   ui.NewSignalFunc(append([]string(nil), r.Params.JSONFields...), equalStrings),
		jsonKeys:     copyStringMap(r.Params.JSONKeys),
		jsonMode:     ui.NewSignal(defaultString(r.Params.JSONMode, "rows")),
		jsonKeyText:  ui.NewSignal(r.Params.JSONKeyText),
		jsonIndent:   ui.NewSignal(jsonIndentString(r.Params.JSONIndent)),
		parseJSON:    ui.NewSignal(r.Params.ParseJSON),
		autoTarget:   r.Source != "" && (r.Target == "" || r.Target == r.Source),
		dragOver:     ui.NewSignal(false),
		dragging:     ui.NewSignal(false),
	}
	m.mapSeq = len(m.mapRows.Peek())
	return m
}

type mapRow struct {
	seq int
	old *ui.Signal[string]
	new *ui.Signal[string]
}

func inferMapMode(p converter.Params) string {
	if p.MapMode != "" {
		return p.MapMode
	}
	if p.Mapping != "" {
		return "text"
	}
	return "rows"
}

func makeMapRows(entries []converter.MapEntry) []*mapRow {
	out := make([]*mapRow, 0, len(entries))
	for i, e := range entries {
		out = append(out, &mapRow{seq: i + 1, old: ui.NewSignal(e.Old), new: ui.NewSignal(e.New)})
	}
	return out
}

func snapshotMapRows(rows []*mapRow) []converter.MapEntry {
	out := make([]converter.MapEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, converter.MapEntry{Old: r.old.Peek(), New: r.new.Peek()})
	}
	return out
}

func combineFieldsOf(r converter.Rule) []string {
	out := append([]string(nil), r.Params.ConcatFields...)
	if r.Secondary != "" {
		out = append([]string{r.Secondary}, out...)
	}
	return out
}

func copyStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func defaultString(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

func maxInt(v, fallback int) int {
	if v < fallback {
		return fallback
	}
	return v
}

func jsonIndentString(v int) string {
	if v == 4 {
		return "4"
	}
	if v == 2 {
		return "2"
	}
	return "2"
}

func equalStrings(a, b []string) bool {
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

func (m *RuleModel) toConverter() converter.Rule {
	idx, _ := strconv.Atoi(strings.TrimSpace(m.splitIdx.Peek()))
	indent, _ := strconv.Atoi(strings.TrimSpace(m.jsonIndent.Peek()))
	if indent != 4 {
		indent = 2
	}
	return converter.Rule{
		ID:        m.id,
		Source:    m.source.Peek(),
		Target:    m.target.Peek(),
		Type:      m.typ,
		Transform: converter.Transform(m.transform.Peek()),
		Params: converter.Params{
			CaseMode:     m.caseMode.Peek(),
			DateFormat:   m.dateFmt.Peek(),
			Mapping:      m.mapping.Peek(),
			MapMode:      m.mapMode.Peek(),
			MapEntries:   snapshotMapRows(m.mapRows.Peek()),
			Delimiter:    m.delim.Peek(),
			SplitIndex:   idx,
			Separator:    m.sep.Peek(),
			Template:     m.tmpl.Peek(),
			Constant:     m.constant.Peek(),
			CompareExpr:  m.compare.Peek(),
			CompareStyle: m.compareStyle.Peek(),
			ConcatFields: append([]string(nil), m.concat.Peek()...),
			JSONFields:   append([]string(nil), m.jsonFields.Peek()...),
			JSONKeys:     copyStringMap(m.jsonKeys),
			JSONMode:     m.jsonMode.Peek(),
			JSONKeyText:  m.jsonKeyText.Peek(),
			JSONIndent:   indent,
			ParseJSON:    m.parseJSON.Peek(),
		},
	}
}

// isJSON reports whether the card shows the multi-column source. It follows
// the transform signal when used in a binding.
func (m *RuleModel) isJSON() bool { return m.transform.Get() == string(converter.TransformJSON) }

// isJSONPeek is isJSON for building static parts, where no binding is wanted.
func (m *RuleModel) isJSONPeek() bool { return m.transform.Peek() == string(converter.TransformJSON) }

// usesField reports whether the rule reads a source field, for the highlight
// that follows a click in the source list.
func (m *RuleModel) usesField(name string) bool {
	if name == "" {
		return false
	}
	if m.source.Peek() == name {
		return true
	}
	for _, f := range m.concat.Peek() {
		if f == name {
			return true
		}
	}
	if m.transform.Peek() == string(converter.TransformJSON) {
		for _, f := range m.jsonFields.Peek() {
			if f == name {
				return true
			}
		}
	}
	ref := "{" + name + "}"
	return strings.Contains(m.tmpl.Peek(), ref) || strings.Contains(m.compare.Peek(), ref)
}

// defaultForTransform resets the parameters the new transform reads, as the
// prototype did when the transform changed.
func (m *RuleModel) defaultForTransform(t converter.Transform, fields []converter.Field) {
	switch t {
	case converter.TransformCase:
		m.caseMode.Set("upper")
	case converter.TransformDate:
		m.dateFmt.Set("YYYY-MM-DD")
	case converter.TransformMap:
		m.mapping.Set("")
		m.mapMode.Set("rows")
		m.mapRows.Set(nil)
		m.mapSeq = 0
	case converter.TransformSplit:
		m.delim.Set(",")
		m.splitIdx.Set("0")
	case converter.TransformCombine:
		m.sep.Set(" · ")
	case converter.TransformTemplate:
		m.tmpl.Set("")
	case converter.TransformConstant:
		m.constant.Set("")
	case converter.TransformCompare:
		m.compare.Set("")
	case converter.TransformJSON:
		m.jsonFields.Set(nil)
		m.jsonKeys = map[string]string{}
		m.jsonMode.Set("rows")
		m.jsonKeyText.Set("")
		m.parseJSON.Set(true)
	}
}
