package converter

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Load opens a table from path, choosing the reader from the extension and,
// for unknown extensions, from the file's first bytes.
func Load(path string) (*Table, error) {
	name := filepath.Base(path)
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".xlsx", ".xlsm", ".xltx", ".xltm":
		return LoadExcel(name, path, FormatXLSX)
	case ".xls":
		return LoadExcel(name, path, FormatXLS)
	case ".csv", ".tsv", ".txt":
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return LoadCSVBytes(name, path, data)
	case ".jsonl", ".ndjson":
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return LoadJSONBytes(name, path, data)
	case ".json":
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return LoadJSONBytes(name, path, data)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) >= 4 && data[0] == 'P' && data[1] == 'K' {
		return LoadExcel(name, path, FormatXLSX)
	}
	if len(data) >= 8 && data[0] == 0xD0 && data[1] == 0xCF && data[2] == 0x11 && data[3] == 0xE0 {
		return LoadExcel(name, path, FormatXLS)
	}
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return LoadJSONBytes(name, path, data)
	}
	return LoadCSVBytes(name, path, data)
}

// Save writes the converted table, choosing the writer from the extension.
func Save(path string, runner *Runner, rows [][]string) (FileFormat, int, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".xlsx":
		n, err := SaveXLSX(path, runner, rows)
		return FormatXLSX, n, err
	case ".csv":
		n, err := SaveCSV(path, runner, rows)
		return FormatCSV, n, err
	case ".tsv":
		n, err := SaveTSV(path, runner, rows)
		return FormatTSV, n, err
	case ".jsonl", ".ndjson":
		n, err := SaveJSONL(path, runner, rows)
		return FormatJSONL, n, err
	case ".json":
		n, err := SaveJSON(path, runner, rows)
		return FormatJSON, n, err
	case ".xls":
		return FormatXLS, 0, fmt.Errorf("不支持写出旧版 .xls，请选择 .xlsx")
	}
	return "", 0, fmt.Errorf("不支持的文件类型 %q（可导出 .xlsx、.csv、.jsonl）", ext)
}

func createTemp(path string) (*os.File, string, error) {
	dir := filepath.Dir(path)
	base := filepath.Base(path)
	f, err := os.CreateTemp(dir, "."+base+".*.tmp")
	if err != nil {
		return nil, "", fmt.Errorf("无法创建临时文件：%w", err)
	}
	return f, f.Name(), nil
}

func cleanupTemp(f *os.File, tmp, path string) {
	if f != nil {
		_ = f.Close()
	}
	if tmp != "" && tmp != path {
		_ = os.Remove(tmp)
	}
}

func newTempPath(path string) (string, error) {
	dir := filepath.Dir(path)
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	if ext == "" {
		ext = ".tmp"
	}
	f, err := os.CreateTemp(dir, "."+stem+".*"+ext)
	if err != nil {
		return "", fmt.Errorf("无法创建临时文件：%w", err)
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return name, nil
}

func replaceFile(tmp, path string) error {
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("无法写入 %s：%w", filepath.Base(path), err)
	}
	return nil
}

func removeFile(path string) error { return os.Remove(path) }
