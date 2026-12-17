package standquery

import (
	"strings"

	"github.com/Anymore0010/FieldGo/internal/converter"
)

// AppendResultColumns extends the original table with the four output columns.
func AppendResultColumns(headers []string, rows [][]string, results []Result) ([]string, [][]string) {
	outHeaders := make([]string, 0, len(headers)+4)
	outHeaders = append(outHeaders, headers...)
	outHeaders = append(outHeaders, "stand_query", "type", "status", "issues")
	outRows := make([][]string, len(rows))
	for i, row := range rows {
		line := make([]string, 0, len(headers)+4)
		for j := range headers {
			if j < len(row) {
				line = append(line, row[j])
			} else {
				line = append(line, "")
			}
		}
		var res Result
		if i < len(results) {
			res = results[i]
		}
		line = append(line, res.StandQuery, res.Type, res.Status, strings.Join(res.Issues, "; "))
		outRows[i] = line
	}
	return outHeaders, outRows
}

// Export writes original columns plus stand_query/type/status/issues.
func Export(path string, headers []string, rows [][]string, results []Result) error {
	outHeaders, outRows := AppendResultColumns(headers, rows, results)
	_, err := converter.SaveTable(path, outHeaders, outRows)
	return err
}
