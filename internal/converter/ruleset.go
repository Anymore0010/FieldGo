package converter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// RuleSetSchema versions the on-disk rule format. A rule set is a reusable
// pipeline: it declares the source fields it needs, then maps them to output
// fields. Rule sets can be stored in the library or exported next to a table.
const RuleSetSchema = "fieldgo/rules@2"

// RuleSet is the saved form of a rule list. Source fields are referenced by
// header name, so the same set works on another file with the same columns.
type RuleSet struct {
	Schema       string    `json:"schema"`
	ID           string    `json:"id,omitempty"`
	Name         string    `json:"name"`
	Description  string    `json:"description,omitempty"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
	UpdatedAt    time.Time `json:"updated_at,omitempty"`
	SourceFields []string  `json:"source_fields,omitempty"`
	Rules        []Rule    `json:"rules"`
}

// legacyRuleSet is the v1 file shape. It is only read, never written.
type legacyRuleSet struct {
	App     string    `json:"app"`
	Version int       `json:"version"`
	Name    string    `json:"name"`
	SavedAt time.Time `json:"saved_at"`
	Rules   []Rule    `json:"rules"`
}

// ValidationIssue is one problem a rule set has before it can run as a batch
// pipeline definition.
type ValidationIssue struct {
	Path    string
	Message string
}

// SaveRuleSet writes rules as readable JSON. The file name supplies the rule
// set ID when the set does not have one yet.
func SaveRuleSet(path, name string, rules []Rule) error {
	if strings.TrimSpace(name) == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	set := RuleSet{
		Name:  name,
		Rules: cloneRules(rules),
	}
	// Keep creation time and description across the window's debounced saves.
	if prior, err := LoadRuleSet(path); err == nil {
		set.ID = prior.ID
		set.Description = prior.Description
		set.CreatedAt = prior.CreatedAt
	}
	return WriteRuleSet(path, set)
}

// WriteRuleSet normalizes and writes a complete rule-set document. The file
// name supplies the ID when the set has none.
func WriteRuleSet(path string, set RuleSet) error {
	set.UpdatedAt = time.Now()
	normalizeRuleSet(&set, filepath.Base(path))
	data, err := json.MarshalIndent(set, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("无法写入规则文件：%w", err)
	}
	if err := replaceFile(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// LoadRuleSet reads a saved rule set, also accepting a bare JSON array of
// rules for files written by hand.
func LoadRuleSet(path string) (*RuleSet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	set, err := ParseRuleSet(data, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	if err != nil {
		return nil, err
	}
	normalizeRuleSet(set, filepath.Base(path))
	return set, nil
}

// ParseRuleSet reads rule JSON. It accepts the current schema, v1 files that
// carry "app": "fieldgo", and a bare JSON array of rules.
func ParseRuleSet(data []byte, fallbackName string) (*RuleSet, error) {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "[") {
		var rules []Rule
		if err := json.Unmarshal(data, &rules); err != nil {
			return nil, fmt.Errorf("规则文件不是有效的 JSON：%w", err)
		}
		set := &RuleSet{Name: fallbackName, Rules: rules}
		normalizeRuleSet(set, "")
		return set, nil
	}

	var probe struct {
		Schema  string `json:"schema"`
		App     string `json:"app"`
		Version int    `json:"version"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return nil, fmt.Errorf("规则文件不是有效的 JSON：%w", err)
	}

	switch probe.Schema {
	case RuleSetSchema:
		var set RuleSet
		if err := json.Unmarshal(data, &set); err != nil {
			return nil, fmt.Errorf("规则文件不是有效的 JSON：%w", err)
		}
		normalizeRuleSet(&set, "")
		return &set, nil
	case "":
		// v1 files wrote "app": "fieldgo"; hand-written files may have neither
		// marker, so they are accepted as long as they carry rules.
	default:
		return nil, fmt.Errorf("规则文件 schema 为 %q，当前版本只支持 %q", probe.Schema, RuleSetSchema)
	}

	if probe.App != "" && probe.App != "fieldgo" {
		return nil, fmt.Errorf("这不是FieldGo的规则文件")
	}
	if probe.Version > 1 {
		return nil, fmt.Errorf("规则文件版本 %d 比当前版本新", probe.Version)
	}
	var legacy legacyRuleSet
	if err := json.Unmarshal(data, &legacy); err != nil {
		return nil, fmt.Errorf("规则文件不是有效的 JSON：%w", err)
	}
	set := &RuleSet{
		Name:      legacy.Name,
		CreatedAt: legacy.SavedAt,
		UpdatedAt: legacy.SavedAt,
		Rules:     legacy.Rules,
	}
	normalizeRuleSet(set, "")
	return set, nil
}

// normalizeRuleSet stamps the current schema and fills the fields that older
// files did not have. Rule IDs are stable, so a diff of two saves stays small.
func normalizeRuleSet(set *RuleSet, idFromFile string) {
	set.Schema = RuleSetSchema
	if strings.TrimSpace(set.ID) == "" {
		set.ID = strings.TrimSuffix(idFromFile, filepath.Ext(idFromFile))
	}
	if strings.TrimSpace(set.Name) == "" {
		set.Name = "未命名规则"
	}
	now := time.Now()
	if set.UpdatedAt.IsZero() {
		set.UpdatedAt = now
	}
	if set.CreatedAt.IsZero() {
		set.CreatedAt = set.UpdatedAt
	}
	normalizeRules(set.Rules)
	ensureRuleIDs(set.Rules)
	set.SourceFields = ReferencedFields(set.Rules)
}

// normalizeRules moves legacy rule shapes into the structured form so the
// engine, the editor and exported files agree on one representation.
func normalizeRules(rules []Rule) {
	for i := range rules {
		r := &rules[i]
		if r.Transform == "" {
			r.Transform = TransformNone
		}
		if r.Secondary != "" {
			r.Params.ConcatFields = append([]string{r.Secondary}, r.Params.ConcatFields...)
			r.Secondary = ""
		}
		if strings.TrimSpace(r.Params.JSONMapping) != "" {
			if fields, keys, ok := structuredJSONMapping(r.Params.JSONMapping); ok {
				r.Params.JSONFields = fields
				r.Params.JSONKeys = keys
				r.Params.JSONMapping = ""
			}
		}
	}
}

// jsonMappingEntry is one legacy "output_key=value" line. A quoted value is a
// literal; anything else names a source field.
type jsonMappingEntry struct {
	key     string
	value   string
	literal bool
}

// parseJSONMapping reads the v1 "output_key=source_field_or_literal" lines.
func parseJSONMapping(text string) ([]jsonMappingEntry, error) {
	var out []jsonMappingEntry
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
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
		entry := jsonMappingEntry{key: key, value: val}
		if val == "" {
			entry.literal = true
		} else if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
			entry.literal = true
			entry.value = unquote(val)
		}
		out = append(out, entry)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("未填写 JSON 映射")
	}
	return out, nil
}

// structuredJSONMapping converts a legacy mapping only when every value is a
// bare, unique source field. Literals and repeated fields cannot be expressed
// by JSONFields+JSONKeys, so those keep the original mapping.
func structuredJSONMapping(text string) ([]string, map[string]string, bool) {
	entries, err := parseJSONMapping(text)
	if err != nil {
		return nil, nil, false
	}
	fields := make([]string, 0, len(entries))
	keys := make(map[string]string, len(entries))
	seen := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if entry.literal || entry.value == "" || seen[entry.value] {
			return nil, nil, false
		}
		seen[entry.value] = true
		fields = append(fields, entry.value)
		keys[entry.value] = entry.key
	}
	return fields, keys, true
}

func cloneRules(rules []Rule) []Rule {
	out := make([]Rule, len(rules))
	for i, r := range rules {
		out[i] = r.Clone()
	}
	return out
}

// ensureRuleIDs gives every rule a unique, non-empty ID.
func ensureRuleIDs(rules []Rule) {
	used := make(map[string]bool, len(rules))
	for i := range rules {
		id := strings.TrimSpace(rules[i].ID)
		if id == "" || used[id] {
			for n := i + 1; ; n++ {
				candidate := fmt.Sprintf("r%d", n)
				if !used[candidate] {
					id = candidate
					break
				}
			}
		}
		rules[i].ID = id
		used[id] = true
	}
}

// ReferencedFields lists the source fields a rule list reads, in first-use
// order. It covers direct sources, combine inputs, JSON fields, template
// placeholders and compare expressions.
func ReferencedFields(rules []Rule) []string {
	var out []string
	seen := map[string]bool{}
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}
	addTemplate := func(text string) {
		for {
			start := strings.IndexByte(text, '{')
			if start < 0 {
				return
			}
			rest := text[start+1:]
			end := strings.IndexByte(rest, '}')
			if end < 0 {
				return
			}
			add(rest[:end])
			text = rest[end+1:]
		}
	}
	for _, r := range rules {
		add(r.Source)
		add(r.Secondary)
		for _, name := range r.Params.ConcatFields {
			add(name)
		}
		switch jsonConfigKind(r.Params) {
		case "text":
			if fields, err := parseJSONKeyText(r.Params.JSONKeyText); err == nil {
				for _, name := range fields {
					add(name)
				}
			}
		case "mapping":
			if entries, err := parseJSONMapping(r.Params.JSONMapping); err == nil {
				for _, entry := range entries {
					if !entry.literal {
						add(entry.value)
					}
				}
			}
		default:
			for _, name := range r.Params.JSONFields {
				add(name)
			}
			keys := make([]string, 0, len(r.Params.JSONKeys))
			for name := range r.Params.JSONKeys {
				keys = append(keys, name)
			}
			sort.Strings(keys)
			for _, name := range keys {
				add(name)
			}
		}
		addTemplate(r.Params.Template)
		addTemplate(r.Params.CompareExpr)
	}
	return out
}

// Validate reports the problems that make a rule set unfit as a reusable
// pipeline definition. The window still allows drafts; saving never rejects.
func (s *RuleSet) Validate() []ValidationIssue {
	var issues []ValidationIssue
	if strings.TrimSpace(s.Name) == "" {
		issues = append(issues, ValidationIssue{Path: "name", Message: "规则集没有名称"})
	}
	if len(s.Rules) == 0 {
		issues = append(issues, ValidationIssue{Path: "rules", Message: "规则集没有规则"})
		return issues
	}
	targets := map[string]int{}
	ids := map[string]int{}
	for i, r := range s.Rules {
		path := fmt.Sprintf("rules[%d]", i)
		if strings.TrimSpace(r.Target) == "" {
			issues = append(issues, ValidationIssue{Path: path + ".target", Message: "输出字段名为空"})
		} else if first, ok := targets[r.Target]; ok {
			issues = append(issues, ValidationIssue{Path: path + ".target", Message: fmt.Sprintf("输出字段名与第 %d 条规则重复：%s", first+1, r.Target)})
		} else {
			targets[r.Target] = i
		}
		if strings.TrimSpace(r.ID) == "" {
			issues = append(issues, ValidationIssue{Path: path + ".id", Message: "规则 ID 为空"})
		} else if first, ok := ids[r.ID]; ok {
			issues = append(issues, ValidationIssue{Path: path + ".id", Message: fmt.Sprintf("规则 ID 与第 %d 条重复：%s", first+1, r.ID)})
		} else {
			ids[r.ID] = i
		}
		if !knownTransform(r.Transform) {
			issues = append(issues, ValidationIssue{Path: path + ".transform", Message: fmt.Sprintf("未知转换类型：%s", r.Transform)})
		}
		switch jsonConfigKind(r.Params) {
		case "text":
			if _, err := parseJSONKeyText(r.Params.JSONKeyText); err != nil {
				issues = append(issues, ValidationIssue{Path: path + ".params.json_key_text", Message: err.Error()})
			}
		case "mapping":
			if _, err := parseJSONMapping(r.Params.JSONMapping); err != nil {
				issues = append(issues, ValidationIssue{Path: path + ".params.json_mapping", Message: err.Error()})
			}
		}
		if r.Type != "" && !knownValueType(r.Type) {
			issues = append(issues, ValidationIssue{Path: path + ".type", Message: fmt.Sprintf("未知输出类型：%s", r.Type)})
		}
	}
	return issues
}

// jsonConfigKind mirrors compileJSON's precedence: text mappings, then the
// legacy key/value mapping, then JSONFields with JSONKeys.
func jsonConfigKind(p Params) string {
	text := strings.TrimSpace(p.JSONKeyText) != ""
	if text && (p.JSONMode == "" || p.JSONMode == "text") {
		return "text"
	}
	if strings.TrimSpace(p.JSONMapping) != "" {
		return "mapping"
	}
	return "fields"
}

// parseJSONKeyText reads text-mode "source_field=output_key" lines.
func parseJSONKeyText(text string) ([]string, error) {
	var fields []string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var field string
		switch {
		case strings.ContainsRune(line, '\t'):
			field, _, _ = strings.Cut(line, "\t")
		case strings.ContainsRune(line, '='):
			field, _, _ = strings.Cut(line, "=")
		case strings.ContainsRune(line, ','):
			field, _, _ = strings.Cut(line, ",")
		default:
			return nil, fmt.Errorf("JSON key 映射行缺少 = ：%s", line)
		}
		field = strings.TrimSpace(field)
		if field == "" {
			return nil, fmt.Errorf("JSON key 映射的源字段为空：%s", line)
		}
		fields = append(fields, field)
	}
	if len(fields) == 0 {
		return nil, fmt.Errorf("JSON key 映射为空")
	}
	return fields, nil
}

func knownValueType(t ValueType) bool {
	switch t {
	case TypeText, TypeInteger, TypeNumber, TypeDate, TypeBoolean:
		return true
	}
	return false
}

func knownTransform(t Transform) bool {
	switch t {
	case "", TransformNone, TransformTrim, TransformCollapse, TransformCase, TransformDigits,
		TransformNumber, TransformDate, TransformMap, TransformSplit, TransformCombine,
		TransformTemplate, TransformConstant, TransformCompare, TransformJSON:
		return true
	}
	return false
}

// RuleSetPath suggests a file name beside a table.
func RuleSetPath(t *Table) string {
	base := "输出表规则"
	if t != nil && t.Name != "" {
		base = strings.TrimSuffix(t.Name, filepath.Ext(t.Name)) + "_规则"
	}
	name := base + ".json"
	if t != nil && t.Path != "" {
		return filepath.Join(filepath.Dir(t.Path), name)
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, name)
	}
	return name
}
