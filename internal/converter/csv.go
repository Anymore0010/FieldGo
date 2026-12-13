package converter

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// LoadCSVBytes reads comma-, tab-, semicolon- or pipe-separated text. The
// delimiter is detected, and UTF-8, UTF-16 and GB18030 files are decoded.
func LoadCSVBytes(name, path string, data []byte) (*Table, error) {
	data, err := decodeText(data)
	if err != nil {
		return nil, err
	}
	delim := detectDelimiter(data)
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = delim
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV 解析失败：%w", err)
	}
	records = trimEmptyRecords(records)
	if len(records) == 0 {
		return nil, fmt.Errorf("文件内容为空")
	}
	cols := 0
	for _, rec := range records {
		if len(rec) > cols {
			cols = len(rec)
		}
	}
	if cols == 0 {
		return nil, fmt.Errorf("文件内容为空")
	}
	header := make([]string, cols)
	copy(header, records[0])
	body := make([][]string, 0, len(records)-1)
	for _, rec := range records[1:] {
		row := make([]string, cols)
		copy(row, rec)
		body = append(body, row)
	}
	header, body = dropEmptyTailColumns(header, body)
	cols = len(header)
	fields := normalizeFields(header)
	InferTypes(fields, body)
	format := FormatCSV
	if delim == '\t' || strings.EqualFold(filepath.Ext(name), ".tsv") {
		format = FormatTSV
	}
	return &Table{Name: name, Path: path, Format: format, Fields: fields, Rows: body}, nil
}

func decodeText(data []byte) ([]byte, error) {
	switch {
	case len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF:
		return data[3:], nil
	case len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE:
		return decodeUTF16(data[2:], true), nil
	case len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF:
		return decodeUTF16(data[2:], false), nil
	case utf8.Valid(data):
		return data, nil
	}
	out, err := simplifiedchinese.GB18030.NewDecoder().Bytes(data)
	if err != nil {
		return nil, fmt.Errorf("文本编码无法识别（支持 UTF-8、UTF-16、GB18030）")
	}
	return out, nil
}

func decodeUTF16(data []byte, little bool) []byte {
	u := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		if little {
			u = append(u, uint16(data[i])|uint16(data[i+1])<<8)
		} else {
			u = append(u, uint16(data[i])<<8|uint16(data[i+1]))
		}
	}
	return []byte(string(utf16.Decode(u)))
}

func detectDelimiter(data []byte) rune {
	if i := bytes.IndexByte(data, '\n'); i >= 0 && i < 8192 {
		data = data[:i]
	} else if len(data) > 8192 {
		data = data[:8192]
	}
	counts := map[rune]int{',': 0, '\t': 0, ';': 0, '|': 0}
	inQuote := false
	for i := 0; i < len(data); i++ {
		switch data[i] {
		case '"':
			if inQuote && i+1 < len(data) && data[i+1] == '"' {
				i++
			} else {
				inQuote = !inQuote
			}
		case ',', '\t', ';', '|':
			if !inQuote {
				counts[rune(data[i])]++
			}
		}
	}
	best, bestN := ',', 0
	for _, r := range []rune{',', '\t', ';', '|'} {
		if counts[r] > bestN {
			best, bestN = r, counts[r]
		}
	}
	return best
}

func trimEmptyRecords(records [][]string) [][]string {
	out := records[:0]
	for _, rec := range records {
		empty := true
		for _, v := range rec {
			if strings.TrimSpace(v) != "" {
				empty = false
				break
			}
		}
		if !empty {
			out = append(out, rec)
		}
	}
	return out
}

func dropEmptyTailColumns(header []string, rows [][]string) ([]string, [][]string) {
	end := len(header)
	for end > 0 {
		name := ""
		if end-1 < len(header) {
			name = strings.TrimSpace(header[end-1])
		}
		if name != "" {
			break
		}
		empty := true
		for _, row := range rows {
			if end-1 < len(row) && strings.TrimSpace(row[end-1]) != "" {
				empty = false
				break
			}
		}
		if !empty {
			break
		}
		end--
	}
	if end == len(header) {
		return header, rows
	}
	newHeader := append([]string(nil), header[:end]...)
	newRows := make([][]string, len(rows))
	for i, row := range rows {
		if end < len(row) {
			newRows[i] = append([]string(nil), row[:end]...)
		} else {
			newRows[i] = append([]string(nil), row...)
		}
	}
	return newHeader, newRows
}

func normalizeFields(header []string) []Field {
	fields := make([]Field, len(header))
	seen := map[string]int{}
	for i, h := range header {
		name := strings.TrimSpace(h)
		if name == "" {
			name = fmt.Sprintf("列 %d", i+1)
		}
		if n := seen[name]; n > 0 {
			seen[name] = n + 1
			name = fmt.Sprintf("%s (%d)", name, n+1)
		} else {
			seen[name] = 1
		}
		fields[i] = Field{Name: name, Column: i, Type: TypeText}
	}
	return fields
}

// SaveCSV writes a UTF-8 CSV with a BOM so Excel opens Chinese text correctly.
func SaveCSV(path string, runner *Runner, rows [][]string) (int, error) {
	return saveDelimited(path, ',', runner, rows)
}

// SaveTSV writes a tab-separated file with the same UTF-8 BOM.
func SaveTSV(path string, runner *Runner, rows [][]string) (int, error) {
	return saveDelimited(path, '\t', runner, rows)
}

func saveDelimited(path string, comma rune, runner *Runner, rows [][]string) (int, error) {
	f, tmp, err := createTemp(path)
	if err != nil {
		return 0, err
	}
	defer cleanupTemp(f, tmp, path)
	if _, err := f.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return 0, err
	}
	w := csv.NewWriter(f)
	w.Comma = comma
	w.UseCRLF = true
	if err := w.Write(Header(runner.Rules())); err != nil {
		return 0, err
	}
	issues := 0
	line := make([]string, len(runner.Rules()))
	for _, row := range rows {
		cells := runner.ConvertRow(row)
		for i, c := range cells {
			line[i] = c.Text
			if c.Err != "" {
				issues++
			}
		}
		if err := w.Write(line); err != nil {
			return issues, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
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
