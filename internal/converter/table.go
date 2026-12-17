package converter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

// SaveTable writes a header and already-built rows to a spreadsheet file.
// Unlike Save, it does not run conversion rules: the caller owns every cell.
func SaveTable(path string, headers []string, rows [][]string) (int, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".xlsx":
		return saveXLSXTable(path, headers, rows)
	case ".csv":
		return saveDelimitedTable(path, ',', headers, rows)
	case ".tsv":
		return saveDelimitedTable(path, '\t', headers, rows)
	case ".jsonl", ".ndjson":
		return saveJSONLTable(path, headers, rows, false)
	case ".json":
		return saveJSONLTable(path, headers, rows, true)
	case ".xls":
		return 0, fmt.Errorf("不支持写出旧版 .xls，请选择 .xlsx")
	}
	return 0, fmt.Errorf("不支持的文件类型 %q（可导出 .xlsx、.csv、.jsonl、.json）", ext)
}

func saveXLSXTable(path string, headers []string, rows [][]string) (int, error) {
	f := excelize.NewFile()
	defer f.Close()
	sheet := "Sheet1"
	if list := f.GetSheetList(); len(list) > 0 {
		sheet = list[0]
	}
	_ = f.SetSheetName(sheet, "结果")
	sheet = "结果"
	sw, err := f.NewStreamWriter(sheet)
	if err != nil {
		return 0, err
	}
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#0B6B4F"}},
		Alignment: &excelize.Alignment{Vertical: "center", WrapText: true},
	})
	if err != nil {
		return 0, err
	}
	head := make([]any, len(headers))
	for i, h := range headers {
		head[i] = excelize.Cell{StyleID: headerStyle, Value: h}
	}
	if err := sw.SetRow("A1", head, excelize.RowOpts{Height: 30}); err != nil {
		return 0, err
	}
	_ = sw.SetPanes(&excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	vals := make([]any, len(headers))
	for ri, row := range rows {
		for i := range headers {
			if i < len(row) && strings.TrimSpace(row[i]) != "" {
				vals[i] = row[i]
			} else {
				vals[i] = nil
			}
		}
		cell, _ := excelize.CoordinatesToCellName(1, ri+2)
		if err := sw.SetRow(cell, vals); err != nil {
			return ri, err
		}
	}
	_ = sw.SetColWidth(1, len(headers), 24)
	if err := sw.Flush(); err != nil {
		return len(rows), err
	}
	tmp, err := newTempPath(path)
	if err != nil {
		return len(rows), err
	}
	if err := f.SaveAs(tmp); err != nil {
		_ = removeFile(tmp)
		return len(rows), err
	}
	if err := replaceFile(tmp, path); err != nil {
		_ = removeFile(tmp)
		return len(rows), err
	}
	return len(rows), nil
}

func saveDelimitedTable(path string, comma rune, headers []string, rows [][]string) (int, error) {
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
	if err := w.Write(headers); err != nil {
		return 0, err
	}
	for _, row := range rows {
		line := make([]string, len(headers))
		copy(line, row)
		if err := w.Write(line); err != nil {
			return 0, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return 0, err
	}
	if err := f.Close(); err != nil {
		return 0, err
	}
	if err := replaceFile(tmp, path); err != nil {
		return 0, err
	}
	return len(rows), nil
}

func saveJSONLTable(path string, headers []string, rows [][]string, array bool) (int, error) {
	f, tmp, err := createTemp(path)
	if err != nil {
		return 0, err
	}
	defer cleanupTemp(f, tmp, path)
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	if array {
		if _, err := f.WriteString("[\n"); err != nil {
			return 0, err
		}
	}
	for ri, row := range rows {
		obj := make(orderedObject, 0, len(headers))
		for i, h := range headers {
			v := ""
			if i < len(row) {
				v = row[i]
			}
			obj = append(obj, jsonKV{Key: h, Value: v})
		}
		if array {
			if ri > 0 {
				if _, err := f.WriteString(",\n"); err != nil {
					return ri, err
				}
			}
			if _, err := f.WriteString("  " + marshalJSONLine(obj)); err != nil {
				return ri, err
			}
			continue
		}
		if err := enc.Encode(obj); err != nil {
			return ri, err
		}
	}
	if array {
		if _, err := f.WriteString("\n]\n"); err != nil {
			return len(rows), err
		}
	}
	if err := f.Close(); err != nil {
		return len(rows), err
	}
	if err := replaceFile(tmp, path); err != nil {
		return len(rows), err
	}
	return len(rows), nil
}
