package standquery

import (
	"regexp"
	"sort"
	"strings"
)

// customParamPattern mirrors Multilingual_Data_Process's
// parse_custom_params: "&key=value&key=value..." pairs.
var customParamPattern = regexp.MustCompile(`&([^=]+)=([^&]+)`)

// ParseCustomParams parses a "自定义参数" cell shaped like
// "&language=de_DE&accent=mandarin" into its key/value pairs. The top-level
// language and accent keys are promoted to attachparams.iat_params.*, matching
// the Python reference (the explicit nested key wins when both are present).
func ParseCustomParams(raw string) map[string]string {
	params := map[string]string{}
	for _, m := range customParamPattern.FindAllStringSubmatch(raw, -1) {
		key := strings.TrimSpace(m[1])
		if key == "" {
			continue
		}
		params[key] = cleanCustomParamValue(m[2])
	}
	for short, longPath := range map[string]string{
		"language": "attachparams.iat_params.language",
		"accent":   "attachparams.iat_params.accent",
	} {
		if v, ok := params[short]; ok {
			if _, exists := params[longPath]; !exists {
				params[longPath] = v
			}
			delete(params, short)
		}
	}
	return params
}

func cleanCustomParamValue(v string) string {
	cleaned := v
	if len(cleaned) >= 2 && cleaned[0] == '"' && cleaned[len(cleaned)-1] == '"' {
		cleaned = cleaned[1 : len(cleaned)-1]
	}
	cleaned = strings.NewReplacer(`"{`, `{`, `}"`, `}`, `"[`, `[`, `]"`, `]`, `\"`, `"`).Replace(cleaned)
	return cleaned
}

// LookupValueMap resolves key in a user-defined value map, trying the exact
// trimmed key first and then a case-insensitive match.
func LookupValueMap(custom map[string]string, key string) (string, bool) {
	key = strings.TrimSpace(key)
	if len(custom) == 0 || key == "" {
		return "", false
	}
	if v, ok := custom[key]; ok {
		return v, true
	}
	keys := make([]string, 0, len(custom))
	for k := range custom {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if strings.EqualFold(strings.TrimSpace(k), key) {
			return custom[k], true
		}
	}
	return "", false
}

// ResolveLang resolves a lang column cell to an AutoEval locale code.
//
// Priority:
//  1. the raw cell value through the user's value map;
//  2. the language value parsed from "&...key=value..." custom params, through
//     the user's value map and then built-in lookup (with "_" → "-", so
//     de_DE and en_us normalize to de-DE and en-US);
//  3. built-in lookup on the raw value (de, de-DE, 德语, German, ...).
func ResolveLang(raw string, custom map[string]string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	if v, ok := LookupValueMap(custom, raw); ok {
		return LookupLang(v)
	}
	if params := ParseCustomParams(raw); len(params) > 0 {
		if lv, ok := params["attachparams.iat_params.language"]; ok {
			lv = strings.TrimSpace(lv)
			if v, ok := LookupValueMap(custom, lv); ok {
				return LookupLang(v)
			}
			return LookupLang(strings.ReplaceAll(lv, "_", "-"))
		}
	}
	return LookupLang(raw)
}

// ParseValueMapText parses the editable value-map text: one "原值=新值" pair
// per line, also accepting Tab or comma separators. Blank lines and lines
// starting with "#" are ignored.
func ParseValueMapText(text string) map[string]string {
	out := map[string]string{}
	text = strings.TrimPrefix(text, "\ufeff")
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimRight(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		var k, v string
		switch {
		case strings.ContainsRune(line, '\t'):
			k, v, _ = strings.Cut(line, "\t")
		case strings.ContainsRune(line, '='):
			k, v, _ = strings.Cut(line, "=")
		case strings.ContainsRune(line, ','):
			k, v, _ = strings.Cut(line, ",")
		default:
			continue
		}
		k = strings.Trim(strings.TrimSpace(k), `"'`)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k == "" || v == "" {
			continue
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// FormatValueMapText renders a value map as editable text, one pair per line.
func FormatValueMapText(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(m[k])
	}
	return b.String()
}
