package converter

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// LoadJSONBytes reads JSON Lines, or a JSON array of objects, as a table. Keys
// keep the order in which they first appear.
func LoadJSONBytes(name, path string, data []byte) (*Table, error) {
	data, err := decodeText(data)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("文件内容为空")
	}
	var objects [][]jsonKV
	switch trimmed[0] {
	case '[':
		objects, err = parseJSONArray(trimmed)
	case '{':
		// A single, possibly pretty-printed object, or JSON Lines.
		if obj, oneErr := parseOrderedObject(trimmed); oneErr == nil {
			objects = [][]jsonKV{obj}
		} else {
			objects, err = parseJSONLines(trimmed)
		}
	default:
		objects, err = parseJSONLines(trimmed)
	}
	if err != nil {
		return nil, err
	}
	if len(objects) == 0 {
		return nil, fmt.Errorf("没有 JSON 对象")
	}
	var header []string
	index := map[string]int{}
	for _, obj := range objects {
		for _, kv := range obj {
			if _, ok := index[kv.Key]; !ok {
				index[kv.Key] = len(header)
				header = append(header, kv.Key)
			}
		}
	}
	if len(header) == 0 {
		return nil, fmt.Errorf("JSON 对象没有字段")
	}
	rows := make([][]string, 0, len(objects))
	for _, obj := range objects {
		row := make([]string, len(header))
		for _, kv := range obj {
			row[index[kv.Key]] = jsonText(kv.Value)
		}
		rows = append(rows, row)
	}
	fields := normalizeFields(header)
	InferTypes(fields, rows)
	return &Table{Name: name, Path: path, Format: FormatJSONL, Fields: fields, Rows: rows}, nil
}

func parseJSONLines(data []byte) ([][]jsonKV, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 64*1024), 64*1024*1024)
	var out [][]jsonKV
	line := 0
	for scanner.Scan() {
		line++
		raw := bytes.TrimSpace(scanner.Bytes())
		if len(raw) == 0 {
			continue
		}
		obj, err := parseOrderedObject(raw)
		if err != nil {
			return nil, fmt.Errorf("第 %d 行不是 JSON 对象：%w", line, err)
		}
		out = append(out, obj)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func parseJSONArray(data []byte) ([][]jsonKV, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '[' {
		return nil, fmt.Errorf("JSON 不是数组")
	}
	var out [][]jsonKV
	i := 0
	for dec.More() {
		i++
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("第 %d 个元素：%w", i, err)
		}
		obj, err := parseOrderedObject(raw)
		if err != nil {
			return nil, fmt.Errorf("第 %d 个元素不是对象：%w", i, err)
		}
		out = append(out, obj)
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	return out, nil
}

func parseOrderedObject(raw []byte) ([]jsonKV, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, fmt.Errorf("不是对象")
	}
	var out []jsonKV
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("对象的键不是字符串")
		}
		var val any
		if err := dec.Decode(&val); err != nil {
			return nil, err
		}
		out = append(out, jsonKV{Key: key, Value: val})
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("对象后还有内容")
	}
	return out, nil
}

func jsonText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case json.Number:
		return x.String()
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		if s, ok := compactJSON(x); ok {
			return s
		}
		return fmt.Sprint(x)
	}
}

// SaveJSONL writes one JSON object per row. Typed fields become JSON numbers
// and booleans; a JSON rule stays a nested object.
func SaveJSONL(path string, runner *Runner, rows [][]string) (int, error) {
	f, tmp, err := createTemp(path)
	if err != nil {
		return 0, err
	}
	defer cleanupTemp(f, tmp, path)
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	rules := runner.Rules()
	keys := outputKeys(rules)
	issues := 0
	for _, row := range rows {
		cells := runner.ConvertRow(row)
		for _, c := range cells {
			if c.Err != "" {
				issues++
			}
		}
		if err := enc.Encode(rowObject(rules, keys, cells)); err != nil {
			return issues, err
		}
	}
	if err := f.Close(); err != nil {
		return issues, err
	}
	if err := replaceFile(tmp, path); err != nil {
		return issues, err
	}
	return issues, nil
}

// marshalJSONLine is used by tests and by callers that need one line.
func marshalJSONLine(v any) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return strings.TrimRight(b.String(), "\n")
}

// SaveJSON writes a JSON array of objects.
func SaveJSON(path string, runner *Runner, rows [][]string) (int, error) {
	f, tmp, err := createTemp(path)
	if err != nil {
		return 0, err
	}
	defer cleanupTemp(f, tmp, path)
	rules := runner.Rules()
	keys := outputKeys(rules)
	issues := 0
	if _, err := f.WriteString("[\n"); err != nil {
		return 0, err
	}
	for ri, row := range rows {
		cells := runner.ConvertRow(row)
		for _, c := range cells {
			if c.Err != "" {
				issues++
			}
		}
		if ri > 0 {
			if _, err := f.WriteString(",\n"); err != nil {
				return issues, err
			}
		}
		if _, err := f.WriteString("  " + marshalJSONLine(rowObject(rules, keys, cells))); err != nil {
			return issues, err
		}
	}
	if _, err := f.WriteString("\n]\n"); err != nil {
		return issues, err
	}
	if err := f.Close(); err != nil {
		return issues, err
	}
	if err := replaceFile(tmp, path); err != nil {
		return issues, err
	}
	return issues, nil
}

func outputKeys(rules []Rule) []string {
	keys := make([]string, len(rules))
	seen := map[string]int{}
	for i, r := range rules {
		k := TargetName(r)
		if n := seen[k]; n > 0 {
			seen[k] = n + 1
			k = fmt.Sprintf("%s_%d", k, n+1)
		} else {
			seen[k] = 1
		}
		keys[i] = k
	}
	return keys
}

func rowObject(rules []Rule, keys []string, cells []Cell) orderedObject {
	obj := make(orderedObject, 0, len(cells))
	for i, c := range cells {
		var val any
		switch {
		case rules[i].Transform == TransformJSON && c.Object != nil:
			val = c.Object
		case c.Typed != nil && c.Err == "":
			val = c.Typed
		default:
			val = c.Text
		}
		obj = append(obj, jsonKV{Key: keys[i], Value: val})
	}
	return obj
}
