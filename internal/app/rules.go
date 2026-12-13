package app

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Anymore0010/fieldgo/internal/converter"
)

// RuleModel is one rule card's editable state. Each control edits its own
// signal, so changing a mapping never rebuilds the card; the app recompiles the
// preview when a signal changes.
type RuleModel struct {
	id  string
	pos int

	source    *ui.Signal[string]
	secondary *ui.Signal[string]
	transform *ui.Signal[string]
	target    *ui.Signal[string]
	typ       *ui.Signal[string]

	caseMode  *ui.Signal[string]
	dateFmt   *ui.Signal[string]
	mapping   *ui.Signal[string]
	delim     *ui.Signal[string]
	splitIdx  *ui.Signal[string]
	sep       *ui.Signal[string]
	tmpl      *ui.Signal[string]
	constant  *ui.Signal[string]
	compare   *ui.Signal[string]
	trueText  *ui.Signal[string]
	falseText *ui.Signal[string]

	jsonFields  *ui.Signal[[]string]
	jsonMapping *ui.Signal[string]
	jsonIndent  *ui.Signal[string]
	parseJSON   *ui.Signal[bool]

	autoTarget bool
	targetEl   *ui.TextInputElement
	card       ui.Element
	cardSet    bool
}

func newRuleModel(a *App, r converter.Rule, fields []converter.Field) *RuleModel {
	if r.ID == "" {
		r.ID = a.nextID()
	}
	if r.Type == "" {
		r.Type = converter.TypeText
	}
	if r.Transform == "" {
		r.Transform = converter.TransformNone
	}
	m := &RuleModel{
		id:          r.ID,
		source:      ui.NewSignal(r.Source),
		secondary:   ui.NewSignal(r.Secondary),
		transform:   ui.NewSignal(string(r.Transform)),
		target:      ui.NewSignal(r.Target),
		typ:         ui.NewSignal(string(r.Type)),
		caseMode:    ui.NewSignal(defaultString(r.Params.CaseMode, "upper")),
		dateFmt:     ui.NewSignal(defaultString(r.Params.DateFormat, "YYYY-MM-DD")),
		mapping:     ui.NewSignal(r.Params.Mapping),
		delim:       ui.NewSignal(defaultString(r.Params.Delimiter, ",")),
		splitIdx:    ui.NewSignal(strconv.Itoa(maxInt(r.Params.SplitIndex, 0))),
		sep:         ui.NewSignal(defaultString(r.Params.Separator, " · ")),
		tmpl:        ui.NewSignal(r.Params.Template),
		constant:    ui.NewSignal(r.Params.Constant),
		compare:     ui.NewSignal(r.Params.CompareExpr),
		trueText:    ui.NewSignal(r.Params.TrueText),
		falseText:   ui.NewSignal(r.Params.FalseText),
		jsonFields:  ui.NewSignalFunc(append([]string(nil), r.Params.JSONFields...), equalStrings),
		jsonMapping: ui.NewSignal(r.Params.JSONMapping),
		jsonIndent:  ui.NewSignal(jsonIndentString(r.Params.JSONIndent)),
		parseJSON:   ui.NewSignal(r.Params.ParseJSON),
		autoTarget:  r.Source != "" && (r.Target == "" || r.Target == r.Source),
	}
	if len(r.Params.JSONFields) == 0 && r.Transform == converter.TransformJSON {
		names := make([]string, len(fields))
		for i, f := range fields {
			names[i] = f.Name
		}
		m.jsonFields.Set(names)
	}
	return m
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
		Secondary: m.secondary.Peek(),
		Target:    m.target.Peek(),
		Type:      converter.ValueType(m.typ.Peek()),
		Transform: converter.Transform(m.transform.Peek()),
		Params: converter.Params{
			CaseMode:    m.caseMode.Peek(),
			DateFormat:  m.dateFmt.Peek(),
			Mapping:     m.mapping.Peek(),
			Delimiter:   m.delim.Peek(),
			SplitIndex:  idx,
			Separator:   m.sep.Peek(),
			Template:    m.tmpl.Peek(),
			Constant:    m.constant.Peek(),
			CompareExpr: m.compare.Peek(),
			TrueText:    m.trueText.Peek(),
			FalseText:   m.falseText.Peek(),
			JSONFields:  append([]string(nil), m.jsonFields.Peek()...),
			JSONMapping: m.jsonMapping.Peek(),
			JSONIndent:  indent,
			ParseJSON:   m.parseJSON.Peek(),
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
	if m.source.Peek() == name || m.secondary.Peek() == name {
		return true
	}
	if m.transform.Peek() == string(converter.TransformJSON) {
		for _, f := range m.jsonFields.Peek() {
			if f == name {
				return true
			}
		}
		for _, line := range strings.Split(m.jsonMapping.Peek(), "\n") {
			_, val, ok := strings.Cut(line, "=")
			if ok && strings.TrimSpace(val) == name {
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
		names := make([]string, len(fields))
		for i, f := range fields {
			names[i] = f.Name
		}
		m.jsonFields.Set(names)
		m.jsonMapping.Set("")
		m.parseJSON.Set(true)
	}
}
