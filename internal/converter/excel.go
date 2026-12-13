package converter

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/extrame/xls"
	"github.com/xuri/excelize/v2"
)

// LoadExcel reads the first sheet of an .xlsx, .xlsm, .xltx or .xls file.
func LoadExcel(name, path string, format FileFormat) (*Table, error) {
	if format == FormatXLS {
		return loadXLS(name, path)
	}
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("无法打开 Excel 文件：%w", err)
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("工作簿没有工作表")
	}
	sheet := sheets[0]
	iter, err := f.Rows(sheet)
	if err != nil {
		return nil, fmt.Errorf("无法读取工作表：%w", err)
	}
	var records [][]string
	for iter.Next() {
		cols, err := iter.Columns()
		if err != nil {
			_ = iter.Close()
			return nil, fmt.Errorf("读取第 %d 行失败：%w", len(records)+1, err)
		}
		records = append(records, cols)
	}
	_ = iter.Close()
	t, err := tableFromRecords(name, path, records)
	if err != nil {
		return nil, err
	}
	t.Sheet = sheet
	t.Format = format
	return t, nil
}

func loadXLS(name, path string) (*Table, error) {
	var wb *xls.WorkBook
	var err error
	for _, charset := range []string{"utf-8", "gbk"} {
		wb, err = xls.Open(path, charset)
		if err == nil {
			break
		}
	}
	if err != nil || wb == nil {
		return nil, fmt.Errorf("无法打开 .xls 文件：%v", err)
	}
	sheet := wb.GetSheet(0)
	if sheet == nil {
		return nil, fmt.Errorf("工作簿没有工作表")
	}
	var records [][]string
	for i := 0; i <= int(sheet.MaxRow); i++ {
		row := safeXLSRow(sheet, i)
		if row == nil {
			continue
		}
		last := row.LastCol()
		if last < 0 {
			continue
		}
		cells := make([]string, last+1)
		empty := true
		for j := 0; j <= last; j++ {
			cells[j] = row.Col(j)
			if strings.TrimSpace(cells[j]) != "" {
				empty = false
			}
		}
		if !empty {
			records = append(records, cells)
		}
	}
	t, err := tableFromRecords(name, path, records)
	if err != nil {
		return nil, err
	}
	t.Sheet = sheet.Name
	t.Format = FormatXLS
	return t, nil
}

func safeXLSRow(sheet *xls.WorkSheet, i int) (row *xls.Row) {
	defer func() {
		if recover() != nil {
			row = nil
		}
	}()
	return sheet.Row(i)
}

func tableFromRecords(name, path string, records [][]string) (*Table, error) {
	records = trimEmptyRecords(records)
	if len(records) == 0 {
		return nil, fmt.Errorf("工作表内容为空")
	}
	cols := 0
	for _, rec := range records {
		if len(rec) > cols {
			cols = len(rec)
		}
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
	fields := normalizeFields(header)
	InferTypes(fields, body)
	return &Table{Name: name, Path: path, Fields: fields, Rows: body}, nil
}

// SaveXLSX writes an Excel workbook with a styled, frozen header. Rows are
// streamed, so a large sheet does not have to fit in an in-memory workbook.
func SaveXLSX(path string, runner *Runner, rows [][]string) (int, error) {
	f := excelize.NewFile()
	defer f.Close()
	sheet := "Sheet1"
	if list := f.GetSheetList(); len(list) > 0 {
		sheet = list[0]
	}
	_ = f.SetSheetName(sheet, "转换结果")
	sheet = "转换结果"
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
	headers := Header(runner.Rules())
	if len(headers) == 0 {
		return 0, fmt.Errorf("没有可导出的字段")
	}
	head := make([]any, len(headers))
	for i, h := range headers {
		head[i] = excelize.Cell{StyleID: headerStyle, Value: h}
	}
	if err := sw.SetRow("A1", head, excelize.RowOpts{Height: 30}); err != nil {
		return 0, err
	}
	_ = sw.SetPanes(&excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	maxWidths := make([]float64, len(headers))
	for i, h := range headers {
		maxWidths[i] = math.Min(48, math.Max(10, float64(utf8.RuneCountInString(h))*2+4))
	}
	issues := 0
	vals := make([]any, len(headers))
	for ri, row := range rows {
		cells := runner.ConvertRow(row)
		for i, c := range cells {
			if c.Err != "" {
				issues++
			}
			switch {
			case c.Typed != nil && c.Err == "":
				vals[i] = c.Typed
			case strings.TrimSpace(c.Text) == "":
				vals[i] = nil
			default:
				vals[i] = c.Text
			}
			if n := float64(utf8.RuneCountInString(c.Text)); n > maxWidths[i] {
				maxWidths[i] = math.Min(48, n*1.1+4)
			}
		}
		cell, _ := excelize.CoordinatesToCellName(1, ri+2)
		if err := sw.SetRow(cell, vals); err != nil {
			return issues, err
		}
	}
	for i, w := range maxWidths {
		_ = sw.SetColWidth(i+1, i+1, w)
	}
	if err := sw.Flush(); err != nil {
		return issues, err
	}
	tmp, err := newTempPath(path)
	if err != nil {
		return issues, err
	}
	if err := f.SaveAs(tmp); err != nil {
		_ = removeFile(tmp)
		return issues, err
	}
	if err := replaceFile(tmp, path); err != nil {
		_ = removeFile(tmp)
		return issues, err
	}
	return issues, nil
}
