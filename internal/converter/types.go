// Package converter loads spreadsheet files, applies field rules, and writes
// the converted table back out. It knows nothing about the window.
package converter

import (
	"fmt"
	"strings"
)

// FileFormat is the kind of file a table came from or will be written to.
type FileFormat string

const (
	FormatCSV   FileFormat = "csv"
	FormatTSV   FileFormat = "tsv"
	FormatXLSX  FileFormat = "xlsx"
	FormatXLSM  FileFormat = "xlsm"
	FormatXLS   FileFormat = "xls"
	FormatJSONL FileFormat = "jsonl"
	FormatJSON  FileFormat = "json"
)

// Field is one column of a table. Names are unique within a table.
type Field struct {
	Name   string
	Column int
	Type   ValueType // inferred from the values; only a hint for the window
}

// Table is a sheet of rows read as text. Rows hold one string per Field, in
// the same order.
type Table struct {
	Name   string
	Path   string
	Sheet  string
	Format FileFormat
	Fields []Field
	Rows   [][]string
}

// Column returns the index of a field by name, or -1.
func (t *Table) Column(name string) int {
	for i := range t.Fields {
		if t.Fields[i].Name == name {
			return i
		}
	}
	return -1
}

// ValueType is the type a converted field is coerced to.
type ValueType string

const (
	TypeText    ValueType = "text"
	TypeInteger ValueType = "integer"
	TypeNumber  ValueType = "number"
	TypeDate    ValueType = "date"
	TypeBoolean ValueType = "boolean"
)

// Transform names a value transformation. Transform is applied first, then
// the target ValueType coerces the result.
type Transform string

const (
	TransformNone     Transform = "none"
	TransformTrim     Transform = "trim"
	TransformCollapse Transform = "collapse"
	TransformCase     Transform = "case"
	TransformDigits   Transform = "digits"
	TransformNumber   Transform = "number"
	TransformDate     Transform = "date"
	TransformMap      Transform = "map"
	TransformSplit    Transform = "split"
	TransformCombine  Transform = "combine"
	TransformTemplate Transform = "template"
	TransformConstant Transform = "constant"
	TransformCompare  Transform = "compare"
	TransformJSON     Transform = "json"
)

// Params holds every transform's settings. A rule uses the ones its
// Transform reads; the rest are ignored.
type Params struct {
	CaseMode     string            `json:"case_mode,omitempty"`     // upper | lower
	DateFormat   string            `json:"date_format,omitempty"`   // YYYY-MM-DD, ...
	Mapping      string            `json:"mapping,omitempty"`       // old=new lines (tab or comma also accepted)
	MapMode      string            `json:"map_mode,omitempty"`      // rows or text
	MapEntries   []MapEntry        `json:"map_entries,omitempty"`   // structured old -> new rows
	Delimiter    string            `json:"delimiter,omitempty"`     // split delimiter
	SplitIndex   int               `json:"split_index,omitempty"`   // 0-based split part
	Separator    string            `json:"separator,omitempty"`     // combine separator
	ConcatFields []string          `json:"concat_fields,omitempty"` // combine: additional fields in order
	Template     string            `json:"template,omitempty"`      // text with {field} placeholders
	Constant     string            `json:"constant,omitempty"`      // constant output
	CompareExpr  string            `json:"compare_expr,omitempty"`  // {a}:{b} == {c}, for example
	CompareStyle string            `json:"compare_style,omitempty"` // zh (是/否), en (True/False), 10 (1/0), zhen (真/假)
	JSONFields   []string          `json:"json_fields,omitempty"`   // json: selected source fields
	JSONKeys     map[string]string `json:"json_keys,omitempty"`     // json: source field -> output key
	JSONMode     string            `json:"json_mode,omitempty"`     // rows or text
	JSONKeyText  string            `json:"json_key_text,omitempty"` // text mode: source=key lines
	JSONMapping  string            `json:"json_mapping,omitempty"`  // legacy: key=field lines; overrides JSONFields
	JSONIndent   int               `json:"json_indent,omitempty"`   // json: 2 or 4
	ParseJSON    bool              `json:"parse_json,omitempty"`    // json: parse values that are objects/arrays
}

// MapEntry is one old -> new value mapping.
type MapEntry struct {
	Old string `json:"old"`
	New string `json:"new"`
}

// Rule maps one source column to one output column.
type Rule struct {
	ID        string    `json:"id,omitempty"`
	Source    string    `json:"source,omitempty"`
	Secondary string    `json:"secondary,omitempty"` // legacy combine: one appended field
	Target    string    `json:"target"`
	Type      ValueType `json:"type,omitempty"` // declared output type; the engine does not coerce
	Transform Transform `json:"transform,omitempty"`
	Params    Params    `json:"params,omitempty"`
}

// Clone copies a rule, including the slices and map inside Params.
func (r Rule) Clone() Rule {
	r.Params.JSONFields = append([]string(nil), r.Params.JSONFields...)
	r.Params.ConcatFields = append([]string(nil), r.Params.ConcatFields...)
	r.Params.MapEntries = append([]MapEntry(nil), r.Params.MapEntries...)
	if r.Params.JSONKeys != nil {
		keys := make(map[string]string, len(r.Params.JSONKeys))
		for k, v := range r.Params.JSONKeys {
			keys[k] = v
		}
		r.Params.JSONKeys = keys
	}
	return r
}

// TransformLabel is the name the window shows for a transform.
func TransformLabel(t Transform) string {
	switch t {
	case TransformTrim:
		return "去首尾空白"
	case TransformCollapse:
		return "压缩空白"
	case TransformCase:
		return "大小写转换"
	case TransformDigits:
		return "仅保留数字"
	case TransformNumber:
		return "数值清洗"
	case TransformDate:
		return "日期格式化"
	case TransformMap:
		return "值映射"
	case TransformSplit:
		return "拆分字段"
	case TransformCombine:
		return "多列拼接"
	case TransformTemplate:
		return "模板拼接"
	case TransformConstant:
		return "固定值"
	case TransformCompare:
		return "条件比较"
	case TransformJSON:
		return "JSON 对象"
	default:
		return "原样输出"
	}
}

// TypeLabel is the name the window shows for a value type.
func TypeLabel(t ValueType) string {
	switch t {
	case TypeInteger:
		return "整数"
	case TypeNumber:
		return "小数"
	case TypeDate:
		return "日期"
	case TypeBoolean:
		return "布尔"
	default:
		return "文本"
	}
}

// TargetName is the output header of a rule.
func TargetName(r Rule) string {
	if t := strings.TrimSpace(r.Target); t != "" {
		return t
	}
	if s := strings.TrimSpace(r.Source); s != "" {
		return s
	}
	return "未命名"
}

// Cell is one converted value.
type Cell struct {
	Text   string // display and plain-text output
	Raw    string // the source value, for "compare original"
	Err    string // conversion problem; Text still holds a safe value
	Object any    // json transform: the object, for JSONL output
}

// Short returns the compact one-line form the preview shows.
func (c Cell) Short() string {
	if c.Object != nil {
		if s, ok := compactJSON(c.Object); ok {
			return s
		}
	}
	return c.Text
}

// Issue is one conversion problem, numbered from 1 for the window.
type Issue struct {
	Row    int
	Target string
	Msg    string
	Value  string
}

// Preview is the conversion of the first rows, plus the numbers the window
// shows. It never holds every row of a large file.
type Preview struct {
	Rows       [][]Cell
	RuleCount  int
	TotalRows  int
	PreviewLen int
	Issues     int
	IssueList  []Issue
	Samples    []Cell
	Usage      map[string]int
	Success    int
	RuleErrors []string
}

// Header returns the output headers of rules.
func Header(rules []Rule) []string {
	out := make([]string, len(rules))
	for i, r := range rules {
		out[i] = TargetName(r)
	}
	return out
}

// DefaultRules copies every source field to an output field of the same name.
func DefaultRules(fields []Field) []Rule {
	rules := make([]Rule, 0, len(fields))
	for _, f := range fields {
		rules = append(rules, Rule{
			ID:        fmt.Sprintf("r%d", f.Column+1),
			Source:    f.Name,
			Target:    f.Name,
			Transform: TransformNone,
		})
	}
	return rules
}

// NewRule creates an empty rule for the window.
func NewRule(id, source, target string) Rule {
	return Rule{ID: id, Source: source, Target: target, Transform: TransformNone}
}
