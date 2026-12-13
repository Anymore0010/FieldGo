package converter

import (
	"fmt"
	"path/filepath"
	"strings"
)

// MergeTables combines one or more source tables into a single input table.
//
// Tables that share the same set of field names are appended row-wise. Tables
// with different schemas are placed side by side by row index; fields from the
// second and later tables are prefixed with their file name so their origin is
// visible in the rule editor.
func MergeTables(tables []*Table) *Table {
	live := make([]*Table, 0, len(tables))
	for _, t := range tables {
		if t != nil && len(t.Fields) > 0 {
			live = append(live, t)
		}
	}
	if len(live) == 0 {
		return &Table{}
	}
	if len(live) == 1 {
		return live[0]
	}
	if SameFieldSet(live) {
		return appendTables(live)
	}
	return joinTables(live)
}

func SameFieldSet(tables []*Table) bool {
	base := tables[0]
	for _, t := range tables[1:] {
		if len(t.Fields) != len(base.Fields) {
			return false
		}
		seen := make(map[string]bool, len(t.Fields))
		for _, f := range t.Fields {
			seen[f.Name] = true
		}
		for _, f := range base.Fields {
			if !seen[f.Name] {
				return false
			}
		}
	}
	return true
}

func appendTables(tables []*Table) *Table {
	base := tables[0]
	out := &Table{
		Name:   mergedName(tables, "追加行合并"),
		Format: base.Format,
		Fields: append([]Field(nil), base.Fields...),
	}
	for _, t := range tables {
		index := make(map[string]int, len(t.Fields))
		for i, f := range t.Fields {
			index[f.Name] = i
		}
		for _, row := range t.Rows {
			next := make([]string, len(base.Fields))
			for i, f := range base.Fields {
				if j, ok := index[f.Name]; ok && j < len(row) {
					next[i] = row[j]
				}
			}
			out.Rows = append(out.Rows, next)
		}
	}
	return out
}

func joinTables(tables []*Table) *Table {
	out := &Table{Name: mergedName(tables, "横向合并 · 按行号"), Format: tables[0].Format}
	used := map[string]bool{}
	widest := 0
	perTable := make([][]int, len(tables))
	for ti, t := range tables {
		if len(t.Rows) > widest {
			widest = len(t.Rows)
		}
		perTable[ti] = make([]int, len(t.Fields))
		for fi, f := range t.Fields {
			name := f.Name
			if ti > 0 {
				name = tableLabel(t, ti) + "." + name
			}
			name = uniqueFieldName(name, used)
			used[name] = true
			out.Fields = append(out.Fields, Field{Name: name, Column: len(out.Fields), Type: f.Type})
			perTable[ti][fi] = len(out.Fields) - 1
		}
	}
	out.Rows = make([][]string, widest)
	for i := range out.Rows {
		out.Rows[i] = make([]string, len(out.Fields))
	}
	for ti, t := range tables {
		for ri, row := range t.Rows {
			for fi := range t.Fields {
				if fi < len(row) {
					out.Rows[ri][perTable[ti][fi]] = row[fi]
				}
			}
		}
	}
	return out
}

func mergedName(tables []*Table, mode string) string {
	if len(tables) == 1 {
		return tables[0].Name
	}
	return fmt.Sprintf("%s · %d 个源表", mode, len(tables))
}

func tableLabel(t *Table, index int) string {
	base := strings.TrimSuffix(filepath.Base(t.Name), filepath.Ext(t.Name))
	base = strings.TrimSpace(base)
	if base == "" {
		base = fmt.Sprintf("源表%d", index+1)
	}
	return base
}

func uniqueFieldName(name string, used map[string]bool) string {
	if !used[name] {
		return name
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s (%d)", name, i)
		if !used[candidate] {
			return candidate
		}
	}
}
