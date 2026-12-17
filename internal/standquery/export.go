package standquery

import (
	"strings"

	"github.com/Anymore0010/FieldGo/internal/converter"
)

var resultHeaders = []string{"stand_query", "type", "status", "issues"}

// AppendResultColumns writes the four output columns into the original table.
// A column whose header already exists is overwritten in place (so rerunning a
// table that already has type/stand_query under a modified protocol does not
// create duplicate headers); missing columns are appended at the end.
func AppendResultColumns(headers []string, rows [][]string, results []Result) ([]string, [][]string) {
	outHeaders := append([]string(nil), headers...)
	index := make(map[string]int, len(headers)+len(resultHeaders))
	for i, h := range headers {
		if _, ok := index[h]; !ok {
			index[h] = i
		}
	}
	targets := make([]int, len(resultHeaders))
	for i, h := range resultHeaders {
		if at, ok := index[h]; ok {
			targets[i] = at
			continue
		}
		targets[i] = len(outHeaders)
		index[h] = targets[i]
		outHeaders = append(outHeaders, h)
	}
	outRows := make([][]string, len(rows))
	for i, row := range rows {
		line := make([]string, len(outHeaders))
		copy(line, row)
		var res Result
		if i < len(results) {
			res = results[i]
		}
		values := []string{res.StandQuery, res.Type, res.Status, strings.Join(res.Issues, "; ")}
		for j, at := range targets {
			line[at] = values[j]
		}
		outRows[i] = line
	}
	return outHeaders, outRows
}

// Export writes the original columns with stand_query/type/status/issues added
// or, when a header already exists, updated in place.
func Export(path string, headers []string, rows [][]string, results []Result) error {
	outHeaders, outRows := AppendResultColumns(headers, rows, results)
	_, err := converter.SaveTable(path, outHeaders, outRows)
	return err
}
