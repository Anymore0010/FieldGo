package converter

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ParseNumber reads a number as people write it in a spreadsheet: thousands
// separators, currency symbols, spaces and parentheses for negatives.
func ParseNumber(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	neg := false
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		neg = true
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	var b strings.Builder
	b.Grow(len(s))
	digits := false
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
			digits = true
		case r == '.' || r == 'e' || r == 'E' || r == '+' || r == '-':
			b.WriteRune(r)
		case r == ',' || r == '_' || r == '\'' || unicode.IsSpace(r):
			// grouping and padding
		case strings.ContainsRune("¥￥$€£", r):
			// currency
		default:
			return 0, false
		}
	}
	if !digits {
		return 0, false
	}
	t := b.String()
	// Allow only one sign at the front and one exponent.
	if strings.Count(t, "+")+strings.Count(t, "-") > 2 {
		return 0, false
	}
	n, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	if neg {
		n = -n
	}
	return n, true
}

// FormatNumber prints a number with two decimals and thousands separators.
func FormatNumber(n float64) string {
	s := strconv.FormatFloat(n, 'f', 2, 64)
	dot := strings.IndexByte(s, '.')
	start := 0
	if strings.HasPrefix(s, "-") {
		start = 1
	}
	var b strings.Builder
	if start == 1 {
		b.WriteByte('-')
	}
	whole := s[start:]
	if dot >= 0 {
		whole = s[start:dot]
	}
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if dot >= 0 {
		b.WriteString(s[dot:])
	}
	return b.String()
}

// ParseBool reads the usual true/false words, in English and Chinese.
func ParseBool(s string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "1", "yes", "y", "on", "是", "真", "对":
		return true, true
	case "false", "0", "no", "n", "off", "否", "假", "错":
		return false, true
	}
	return false, false
}

// ParseDate reads the date and optional time forms spreadsheets contain.
func ParseDate(v string) (time.Time, bool) {
	s := strings.TrimSpace(v)
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, true
	}
	s = strings.NewReplacer("年", "-", "月", "-", "日", " ").Replace(s)
	s = strings.ReplaceAll(s, "T", " ")
	datePart := s
	timePart := ""
	if i := strings.IndexAny(s, " "); i >= 0 {
		datePart, timePart = s[:i], strings.TrimSpace(s[i+1:])
	}
	datePart = strings.TrimRight(datePart, "T")
	sep := byte(0)
	for _, c := range []byte{'-', '/', '.'} {
		if strings.IndexByte(datePart, c) >= 0 {
			sep = c
			break
		}
	}
	if sep == 0 {
		return time.Time{}, false
	}
	parts := strings.Split(datePart, string(sep))
	if len(parts) != 3 {
		return time.Time{}, false
	}
	a, aerr := strconv.Atoi(parts[0])
	b, berr := strconv.Atoi(parts[1])
	c, cerr := strconv.Atoi(parts[2])
	if aerr != nil || berr != nil || cerr != nil {
		return time.Time{}, false
	}
	var y, mo, d int
	switch {
	case a >= 1000 && c >= 1 && c <= 31:
		y, mo, d = a, b, c
	case c >= 1000 && a >= 1 && a <= 31:
		// 03.07.2024: day first when the year is at the end.
		y, mo, d = c, b, a
	default:
		return time.Time{}, false
	}
	hh, mi, ss := 0, 0, 0
	if timePart != "" {
		tparts := strings.Split(timePart, ":")
		if len(tparts) < 2 || len(tparts) > 3 {
			return time.Time{}, false
		}
		var err error
		if hh, err = strconv.Atoi(tparts[0]); err != nil {
			return time.Time{}, false
		}
		if mi, err = strconv.Atoi(tparts[1]); err != nil {
			return time.Time{}, false
		}
		if len(tparts) == 3 {
			if ss, err = strconv.Atoi(tparts[2]); err != nil {
				return time.Time{}, false
			}
		}
	}
	if mo < 1 || mo > 12 || d < 1 || d > 31 || hh < 0 || hh > 23 || mi < 0 || mi > 59 || ss < 0 || ss > 59 {
		return time.Time{}, false
	}
	dt := time.Date(y, time.Month(mo), d, hh, mi, ss, 0, time.Local)
	if dt.Year() != y || int(dt.Month()) != mo || dt.Day() != d {
		return time.Time{}, false
	}
	return dt, true
}

// FormatDate prints a date in one of the formats the date rule offers.
func FormatDate(d time.Time, format string) string {
	switch format {
	case "YYYY/MM/DD":
		return d.Format("2006/01/02")
	case "YYYY年MM月DD日":
		return d.Format("2006年01月02日")
	case "YYYY-MM-DD HH:mm":
		return d.Format("2006-01-02 15:04")
	case "YYYY-MM-DD HH:mm:ss":
		return d.Format("2006-01-02 15:04:05")
	case "YYYY/MM/DD HH:mm":
		return d.Format("2006/01/02 15:04")
	default:
		return d.Format("2006-01-02")
	}
}

// CollapseSpace turns runs of whitespace into one space and trims the ends.
func CollapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// collapseKeepEdges turns runs of whitespace into one space but keeps the
// leading and trailing whitespace, for reports whose source text has it.
func collapseKeepEdges(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			inSpace = true
			continue
		}
		if inSpace {
			b.WriteByte(' ')
			inSpace = false
		}
		b.WriteRune(r)
	}
	if inSpace {
		b.WriteByte(' ')
	}
	return b.String()
}

// onlyDigits keeps ASCII digits, as the phone-number rule does.
func onlyDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// inferType guesses the kind of values a column holds, for the field badge
// only. It never changes a rule.
func inferType(values []string) ValueType {
	sample := make([]string, 0, 24)
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			sample = append(sample, v)
			if len(sample) == 24 {
				break
			}
		}
	}
	if len(sample) == 0 {
		return TypeText
	}
	allBool, allInt, allNum, allDate := true, true, true, true
	for _, v := range sample {
		if _, ok := ParseBool(v); !ok {
			allBool = false
		}
		if _, ok := ParseNumber(v); !ok {
			allNum, allInt = false, false
		} else {
			t := strings.TrimSpace(v)
			if len(t) > 15 || strings.HasPrefix(t, "0") && len(t) > 1 {
				allInt = false
			} else if n, _ := ParseNumber(v); math.Trunc(n) != n {
				allInt = false
			}
		}
		if _, ok := ParseDate(v); !ok {
			allDate = false
		}
		if !allBool && !allInt && !allNum && !allDate {
			return TypeText
		}
	}
	switch {
	case allBool:
		return TypeBoolean
	case allInt:
		return TypeInteger
	case allNum:
		return TypeNumber
	case allDate:
		return TypeDate
	}
	return TypeText
}

// InferTypes fills Field.Type from up to the first rows of the table.
func InferTypes(fields []Field, rows [][]string) {
	for i := range fields {
		col := fields[i].Column
		values := make([]string, 0, len(rows))
		for r, row := range rows {
			if r >= 200 {
				break
			}
			if col < len(row) {
				values = append(values, row[col])
			}
		}
		fields[i].Type = inferType(values)
	}
}
