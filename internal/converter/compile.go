package converter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Runner applies compiled rules to rows. Compile once; a preview or an export
// then reuses the field indexes, parsed mappings, templates and JSON keys for
// every cell.
type Runner struct {
	fields []Field
	rules  []Rule
	comp   []compiledRule
	index  map[string]int
}

type compiledRule struct {
	rule      Rule
	target    string
	source    int
	secondary int
	concat    []int
	mapping   map[string]string
	template  []segment
	compare   *compareSpec
	jsonSpec  []jsonField
	refs      []string
	err       string
}

type segment struct {
	text  string
	field int // -1 for literal text
}

type compareSpec struct {
	op          string
	left, right []segment
}

type jsonField struct {
	key   string
	field int    // -1 for a literal value
	lit   string // literal when field is -1
}

// Compile prepares rules for a table. A rule that cannot be compiled still
// occupies its output column and reports its problem in every cell.
func Compile(fields []Field, rules []Rule) *Runner {
	r := &Runner{fields: fields, rules: rules, index: make(map[string]int, len(fields))}
	for i, f := range fields {
		r.index[f.Name] = i
	}
	r.comp = make([]compiledRule, len(rules))
	for i, rule := range rules {
		r.comp[i] = r.compileRule(rule)
	}
	return r
}

// Rules returns the rules the runner compiled.
func (r *Runner) Rules() []Rule { return r.rules }

// Fields returns the fields the runner compiled against.
func (r *Runner) Fields() []Field { return r.fields }

func (r *Runner) lookup(name string) int {
	if i, ok := r.index[name]; ok {
		return i
	}
	return -1
}

func (r *Runner) compileRule(rule Rule) compiledRule {
	c := compiledRule{rule: rule, target: TargetName(rule), source: r.lookup(rule.Source), secondary: r.lookup(rule.Secondary)}
	for _, name := range rule.Params.ConcatFields {
		if strings.TrimSpace(name) == "" {
			continue
		}
		fi := r.lookup(name)
		if fi < 0 {
			c.err = "拼接字段不存在：" + name
			break
		}
		c.concat = append(c.concat, fi)
	}
	refs := map[string]bool{}
	if strings.TrimSpace(rule.Source) != "" && c.source < 0 {
		c.err = "来源字段不存在：" + rule.Source
	}
	if strings.TrimSpace(rule.Secondary) != "" && c.secondary < 0 {
		c.err = "附加字段不存在：" + rule.Secondary
	}
	if c.source >= 0 {
		refs[rule.Source] = true
	}
	if c.secondary >= 0 {
		refs[rule.Secondary] = true
	}
	for _, name := range rule.Params.ConcatFields {
		if strings.TrimSpace(name) != "" {
			refs[name] = true
		}
	}
	switch rule.Transform {
	case TransformTemplate:
		segs, err := parseTemplate(rule.Params.Template, r.index)
		if err != nil {
			c.err = err.Error()
		}
		c.template = segs
		addTemplateRefs(refs, r.fields, segs)
	case TransformCompare:
		spec, err := parseCompare(rule.Params.CompareExpr, r.index)
		if err != nil {
			c.err = err.Error()
		}
		c.compare = spec
		if spec != nil {
			addTemplateRefs(refs, r.fields, spec.left)
			addTemplateRefs(refs, r.fields, spec.right)
		}
	case TransformMap:
		c.mapping = parseMapping(rule.Params.Mapping)
		mode := rule.Params.MapMode
		if mode == "" {
			if rule.Params.Mapping != "" {
				mode = "text"
			} else {
				mode = "rows"
			}
		}
		if mode == "rows" {
			c.mapping = make(map[string]string, len(rule.Params.MapEntries))
			for _, e := range rule.Params.MapEntries {
				old := strings.TrimSpace(e.Old)
				if old != "" {
					c.mapping[old] = e.New
				}
			}
		}
	case TransformJSON:
		spec, err := r.compileJSON(rule.Params)
		if err != nil {
			c.err = err.Error()
		}
		c.jsonSpec = spec
		for _, f := range spec {
			if f.field >= 0 {
				refs[r.fields[f.field].Name] = true
			}
		}
	}
	for name := range refs {
		c.refs = append(c.refs, name)
	}
	return c
}

func addTemplateRefs(refs map[string]bool, fields []Field, segs []segment) {
	for _, s := range segs {
		if s.field >= 0 && s.field < len(fields) {
			refs[fields[s.field].Name] = true
		}
	}
}

var compareOps = []struct {
	token string
	op    string
}{
	{" not contains ", "not_contains"},
	{" not contains", "not_contains"},
	{"not contains ", "not_contains"},
	{"not contains", "not_contains"},
	{" contains ", "contains"},
	{" contains", "contains"},
	{"contains ", "contains"},
	{"contains", "contains"},
	{" 开头是 ", "starts"},
	{"结尾是", "ends"},
	{" 不包含 ", "not_contains"},
	{"不包含", "not_contains"},
	{" 包含 ", "contains"},
	{"包含", "contains"},
	{" 等于 ", "eq"},
	{"不等于", "ne"},
	{"等于", "eq"},
	{" != ", "ne"},
	{"!=", "ne"},
	{" == ", "eq"},
	{"==", "eq"},
	{" >= ", "ge"},
	{">=", "ge"},
	{" <= ", "le"},
	{"<=", "le"},
	{" > ", "gt"},
	{">", "gt"},
	{" < ", "lt"},
	{"<", "lt"},
}

func parseCompare(expr string, index map[string]int) (*compareSpec, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, fmt.Errorf("比较表达式为空")
	}
	pos, token, op := -1, "", ""
	// Find the first operator outside field braces and quotes.
	for i := 0; i < len(expr); i++ {
		if expr[i] == '{' {
			if j := strings.IndexByte(expr[i:], '}'); j >= 0 {
				i += j
				continue
			}
		}
		if expr[i] == '"' || expr[i] == '\'' {
			q := expr[i]
			for i++; i < len(expr) && expr[i] != q; i++ {
				if expr[i] == '\\' {
					i++
				}
			}
			continue
		}
		rest := expr[i:]
		for _, spec := range compareOps {
			if strings.HasPrefix(rest, spec.token) {
				pos, token, op = i, spec.token, spec.op
				break
			}
		}
		if pos >= 0 {
			break
		}
	}
	if pos < 0 {
		return nil, fmt.Errorf("比较表达式缺少运算符（如 ==）")
	}
	leftText := strings.TrimSpace(expr[:pos])
	rightText := strings.TrimSpace(expr[pos+len(token):])
	if leftText == "" || rightText == "" {
		return nil, fmt.Errorf("比较表达式两边都要有值")
	}
	left, err := parseTemplate(unquote(leftText), index)
	if err != nil {
		return nil, fmt.Errorf("左侧：%w", err)
	}
	right, err := parseTemplate(unquote(rightText), index)
	if err != nil {
		return nil, fmt.Errorf("右侧：%w", err)
	}
	return &compareSpec{op: op, left: left, right: right}, nil
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1]
	}
	return s
}

// parseTemplate turns "{name} text" into literal and field segments. "{{" and
// "}}" are literal braces. Each substituted value is trimmed.
func parseTemplate(text string, index map[string]int) ([]segment, error) {
	if text == "" {
		return []segment{{text: "", field: -1}}, nil
	}
	var segs []segment
	var lit strings.Builder
	flush := func() {
		if lit.Len() > 0 {
			segs = append(segs, segment{text: lit.String(), field: -1})
			lit.Reset()
		}
	}
	for i := 0; i < len(text); {
		switch text[i] {
		case '{':
			if i+1 < len(text) && text[i+1] == '{' {
				lit.WriteByte('{')
				i += 2
				continue
			}
			j := strings.IndexByte(text[i+1:], '}')
			if j < 0 {
				return nil, fmt.Errorf("模板中的 { 没有对应的 }")
			}
			name := strings.TrimSpace(text[i+1 : i+1+j])
			if name == "" {
				return nil, fmt.Errorf("模板中的 {} 为空")
			}
			fi, ok := index[name]
			if !ok {
				return nil, fmt.Errorf("模板引用了不存在的字段：%s", name)
			}
			flush()
			segs = append(segs, segment{field: fi})
			i += j + 2
		case '}':
			if i+1 < len(text) && text[i+1] == '}' {
				lit.WriteByte('}')
				i += 2
				continue
			}
			lit.WriteByte('}')
			i++
		default:
			lit.WriteByte(text[i])
			i++
		}
	}
	flush()
	if len(segs) == 0 {
		segs = append(segs, segment{text: text, field: -1})
	}
	return segs, nil
}

func expand(segs []segment, row []string) string {
	var b strings.Builder
	for _, s := range segs {
		if s.field < 0 {
			b.WriteString(s.text)
			continue
		}
		if s.field < len(row) {
			b.WriteString(strings.TrimSpace(row[s.field]))
		}
	}
	return b.String()
}

func parseMapping(text string) map[string]string {
	m := map[string]string{}
	text = strings.TrimPrefix(text, "\ufeff")
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		var k, v string
		switch {
		case strings.ContainsRune(line, '\t'):
			k, v, _ = strings.Cut(line, "\t")
		case strings.ContainsRune(line, '='):
			k, v, _ = strings.Cut(line, "=")
		case strings.ContainsRune(line, ','):
			k, v, _ = strings.Cut(line, ",")
		default:
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if k == "" {
			continue
		}
		m[k] = unquote(v)
	}
	return m
}

func (r *Runner) compileJSON(p Params) ([]jsonField, error) {
	mode := p.JSONMode
	if mode == "" {
		if strings.TrimSpace(p.JSONKeyText) != "" {
			mode = "text"
		} else {
			mode = "rows"
		}
	}
	if mode == "text" && strings.TrimSpace(p.JSONKeyText) != "" {
		var out []jsonField
		seen := map[string]int{}
		for _, line := range strings.Split(strings.ReplaceAll(p.JSONKeyText, "\r\n", "\n"), "\n") {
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
				return nil, fmt.Errorf("JSON key 映射行缺少 = ：%s", line)
			}
			field, key = strings.TrimSpace(field), strings.TrimSpace(key)
			if field == "" {
				return nil, fmt.Errorf("JSON key 映射的源字段为空：%s", line)
			}
			fi := r.lookup(field)
			if fi < 0 {
				return nil, fmt.Errorf("JSON key 映射引用了不存在的字段：%s", field)
			}
			if key == "" {
				key = field
			}
			if n := seen[key]; n > 0 {
				seen[key] = n + 1
				key = fmt.Sprintf("%s_%d", key, n+1)
			} else {
				seen[key] = 1
			}
			out = append(out, jsonField{key: key, field: fi})
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("JSON key 映射为空")
		}
		return out, nil
	}
	if strings.TrimSpace(p.JSONMapping) != "" {
		var out []jsonField
		seen := map[string]int{}
		for _, line := range strings.Split(strings.ReplaceAll(p.JSONMapping, "\r\n", "\n"), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			var key, val string
			switch {
			case strings.ContainsRune(line, '\t'):
				key, val, _ = strings.Cut(line, "\t")
			case strings.ContainsRune(line, '='):
				key, val, _ = strings.Cut(line, "=")
			case strings.ContainsRune(line, ','):
				key, val, _ = strings.Cut(line, ",")
			default:
				return nil, fmt.Errorf("JSON 映射行缺少 = ：%s", line)
			}
			key, val = strings.TrimSpace(key), strings.TrimSpace(val)
			if key == "" {
				return nil, fmt.Errorf("JSON 映射的键为空：%s", line)
			}
			if n := seen[key]; n > 0 {
				seen[key] = n + 1
				key = fmt.Sprintf("%s_%d", key, n+1)
			} else {
				seen[key] = 1
			}
			if val == "" {
				out = append(out, jsonField{key: key, field: -1, lit: ""})
				continue
			}
			if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
				out = append(out, jsonField{key: key, field: -1, lit: unquote(val)})
				continue
			}
			fi := r.lookup(val)
			if fi < 0 {
				return nil, fmt.Errorf("JSON 映射引用了不存在的字段：%s", val)
			}
			out = append(out, jsonField{key: key, field: fi})
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("未填写 JSON 映射")
		}
		return out, nil
	}
	if len(p.JSONFields) == 0 {
		return nil, fmt.Errorf("未选择组合列")
	}
	seen := map[string]int{}
	out := make([]jsonField, 0, len(p.JSONFields))
	for _, name := range p.JSONFields {
		fi := r.lookup(name)
		if fi < 0 {
			continue
		}
		key := name
		if mapped := strings.TrimSpace(p.JSONKeys[name]); mapped != "" {
			key = mapped
		}
		if n := seen[key]; n > 0 {
			seen[key] = n + 1
			key = fmt.Sprintf("%s_%d", key, n+1)
		} else {
			seen[key] = 1
		}
		out = append(out, jsonField{key: key, field: fi})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("组合列都不存在")
	}
	return out, nil
}

// ConvertRow converts one row. The returned slice has one Cell per rule.
func (r *Runner) ConvertRow(row []string) []Cell {
	out := make([]Cell, len(r.comp))
	for i := range r.comp {
		out[i] = r.comp[i].apply(row)
	}
	return out
}

func (c *compiledRule) sourceValue(row []string) string {
	if c.source >= 0 && c.source < len(row) {
		return row[c.source]
	}
	return ""
}

func (c *compiledRule) apply(row []string) Cell {
	raw := c.sourceValue(row)
	cell := Cell{Raw: raw}
	if c.err != "" {
		cell.Text = raw
		cell.Err = c.err
		return cell
	}
	if c.source < 0 && c.rule.Transform != TransformConstant && c.rule.Transform != TransformTemplate && c.rule.Transform != TransformJSON && c.rule.Transform != TransformCompare && c.rule.Transform != TransformCombine {
		return cell
	}
	val := raw
	var errMsg string
	switch c.rule.Transform {
	case TransformNone:
	case TransformTrim:
		val = CollapseSpace(raw)
	case TransformCollapse:
		val = collapseKeepEdges(raw)
	case TransformCase:
		if strings.EqualFold(c.rule.Params.CaseMode, "lower") {
			val = strings.ToLower(raw)
		} else {
			val = strings.ToUpper(raw)
		}
	case TransformDigits:
		val = onlyDigits(raw)
	case TransformNumber:
		if n, ok := ParseNumber(raw); ok {
			val = strconv.FormatFloat(n, 'f', -1, 64)
		} else {
			errMsg = "无法识别为数值"
		}
	case TransformDate:
		if d, ok := ParseDate(raw); ok {
			val = FormatDate(d, c.rule.Params.DateFormat)
		} else {
			errMsg = "日期格式无法识别"
		}
	case TransformMap:
		if v, ok := c.mapping[strings.TrimSpace(raw)]; ok {
			val = v
		}
	case TransformSplit:
		delim := c.rule.Params.Delimiter
		if delim == "" {
			delim = ","
		}
		delim = unescapeSeparator(delim)
		parts := strings.Split(raw, delim)
		idx := c.rule.Params.SplitIndex
		if idx < 0 {
			idx = 0
		}
		if idx < len(parts) {
			val = strings.TrimSpace(parts[idx])
		} else {
			val = ""
		}
	case TransformCombine:
		sep := c.rule.Params.Separator
		if sep == "" {
			sep = " "
		}
		sep = unescapeSeparator(sep)
		parts := []string{raw}
		if c.secondary >= 0 && c.secondary < len(row) {
			parts = append(parts, row[c.secondary])
		}
		for _, idx := range c.concat {
			if idx >= 0 && idx < len(row) {
				parts = append(parts, row[idx])
			}
		}
		var kept []string
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				kept = append(kept, t)
			}
		}
		val = strings.Join(kept, sep)
	case TransformTemplate:
		val = expand(c.template, row)
	case TransformConstant:
		val = c.rule.Params.Constant
	case TransformCompare:
		val = c.compareValue(row)
	case TransformJSON:
		obj, pretty, err := c.jsonValue(row)
		if err != nil {
			cell.Text = pretty
			cell.Err = err.Error()
			return cell
		}
		cell.Text = pretty
		cell.Object = obj
		return cell
	}
	if errMsg != "" {
		cell.Text = val
		cell.Err = errMsg
		return cell
	}
	cell.Text = val
	return cell
}

func (c *compiledRule) compareValue(row []string) string {
	if c.compare == nil {
		return ""
	}
	left := strings.TrimSpace(expand(c.compare.left, row))
	right := strings.TrimSpace(expand(c.compare.right, row))
	if left == "" || right == "" {
		return ""
	}
	ok := false
	switch c.compare.op {
	case "eq":
		ok = left == right
	case "ne":
		ok = left != right
	case "contains":
		ok = strings.Contains(left, right)
	case "not_contains":
		ok = !strings.Contains(left, right)
	case "starts":
		ok = strings.HasPrefix(left, right)
	case "ends":
		ok = strings.HasSuffix(left, right)
	case "gt", "ge", "lt", "le":
		a, aok := ParseNumber(left)
		b, bok := ParseNumber(right)
		if aok && bok {
			switch c.compare.op {
			case "gt":
				ok = a > b
			case "ge":
				ok = a >= b
			case "lt":
				ok = a < b
			case "le":
				ok = a <= b
			}
		}
	}
	trueText, falseText := compareLabels(c.rule.Params.CompareStyle)
	if ok {
		return trueText
	}
	return falseText
}

func compareLabels(style string) (string, string) {
	switch style {
	case "en":
		return "True", "False"
	case "10":
		return "1", "0"
	case "zhen":
		return "真", "假"
	default:
		return "是", "否"
	}
}

func (c *compiledRule) jsonValue(row []string) (any, string, error) {
	obj := make(orderedObject, 0, len(c.jsonSpec))
	for _, f := range c.jsonSpec {
		var val any = ""
		if f.field < 0 {
			val = f.lit
		} else if f.field < len(row) {
			raw := strings.TrimSpace(row[f.field])
			if !c.rule.Params.ParseJSON || !looksLikeJSON(raw) {
				val = raw
			} else {
				var parsed any
				dec := json.NewDecoder(strings.NewReader(raw))
				dec.UseNumber()
				if err := dec.Decode(&parsed); err != nil {
					return nil, "", fmt.Errorf("组合列「%s」不是有效的 JSON", f.key)
				}
				val = parsed
			}
		}
		obj = append(obj, jsonKV{Key: f.key, Value: val})
	}
	indent := c.rule.Params.JSONIndent
	if indent != 4 {
		indent = 2
	}
	s, err := prettyJSON(obj, indent)
	if err != nil {
		return nil, "", err
	}
	return obj, s, nil
}

type jsonKV struct {
	Key   string
	Value any
}

type orderedObject []jsonKV

func (o orderedObject) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, kv := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		k, err := marshalNoHTML(kv.Key)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		v, err := marshalNoHTML(kv.Value)
		if err != nil {
			return nil, err
		}
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func marshalNoHTML(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

func prettyJSON(v any, indent int) (string, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", strings.Repeat(" ", indent))
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

func compactJSON(v any) (string, bool) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", false
	}
	return strings.TrimRight(b.String(), "\n"), true
}

func looksLikeJSON(s string) bool {
	return strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[")
}

// Preview converts at most limit rows, so typing in a rule never walks a
// large sheet. It also precomputes each rule's first useful sample.
func (r *Runner) Preview(rows [][]string, limit int) *Preview {
	p := &Preview{RuleCount: len(r.rules), TotalRows: len(rows), Usage: map[string]int{}}
	for _, c := range r.comp {
		if c.err != "" {
			p.RuleErrors = append(p.RuleErrors, c.target+": "+c.err)
		}
		seen := map[string]bool{}
		for _, name := range c.refs {
			if !seen[name] {
				seen[name] = true
				p.Usage[name]++
			}
		}
	}
	if limit <= 0 || limit > len(rows) {
		limit = len(rows)
	}
	p.PreviewLen = limit
	p.Rows = make([][]Cell, limit)
	for i := 0; i < limit; i++ {
		p.Rows[i] = r.ConvertRow(rows[i])
		for j, cell := range p.Rows[i] {
			if cell.Err == "" {
				continue
			}
			p.Issues++
			if len(p.IssueList) < 40 {
				p.IssueList = append(p.IssueList, Issue{
					Row: i + 1, Target: r.comp[j].target, Msg: cell.Err, Value: cell.Text,
				})
			}
		}
	}
	p.Samples = make([]Cell, len(r.comp))
	for j := range r.comp {
		var fallback Cell
		found := false
		for i := 0; i < limit; i++ {
			cell := p.Rows[i][j]
			if fallback.Raw == "" && fallback.Err == "" {
				fallback = cell
			}
			if cell.Err == "" {
				fallback = cell
				found = true
				if strings.TrimSpace(cell.Text) != "" {
					break
				}
			}
		}
		if !found && limit == 0 {
			fallback = Cell{Err: "无数据"}
		}
		p.Samples[j] = fallback
	}
	total := limit * len(r.rules)
	if total > 0 {
		p.Success = int(math.Round(float64(total-p.Issues) / float64(total) * 100))
	} else {
		p.Success = 100
	}
	return p
}

// unescapeSeparator expands the escapes a one-line separator field can type:
// \n newline, \r carriage return, \t tab, and \\ backslash.
func unescapeSeparator(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		switch s[i+1] {
		case 'n':
			b.WriteByte('\n')
			i++
		case 'r':
			b.WriteByte('\r')
			i++
		case 't':
			b.WriteByte('\t')
			i++
		case '\\':
			b.WriteByte('\\')
			i++
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
