package standquery

import "strings"

// Language is one supported target language. The list mirrors AutoEval's
// all-locale table (AutoEval/app/locales.py: LOCALES); keep codes and Chinese
// labels in sync with that platform list.
type Language struct {
	Code    string
	Label   string
	English string
}

var Languages = []Language{
	{Code: "en-US", Label: "英语", English: "English"},
	{Code: "ru-RU", Label: "俄语", English: "Russian"},
	{Code: "ar-SA", Label: "阿拉伯语", English: "Arabic"},
	{Code: "th-TH", Label: "泰语", English: "Thai"},
	{Code: "ja-JP", Label: "日语", English: "Japanese"},
	{Code: "ms-MY", Label: "马来语", English: "Malay"},
	{Code: "id-ID", Label: "印尼语", English: "Indonesian"},
	{Code: "de-DE", Label: "德语", English: "German"},
	{Code: "fr-FR", Label: "法语", English: "French"},
	{Code: "es-ES", Label: "西班牙语", English: "Spanish"},
	{Code: "pt-PT", Label: "葡萄牙语", English: "Portuguese"},
	{Code: "it-IT", Label: "意大利语", English: "Italian"},
	{Code: "pl-PL", Label: "波兰语", English: "Polish"},
	{Code: "da-DK", Label: "丹麦语", English: "Danish"},
	{Code: "nl-NL", Label: "荷兰语", English: "Dutch"},
	{Code: "nb-NO", Label: "挪威语", English: "Norwegian"},
	{Code: "sv-SE", Label: "瑞典语", English: "Swedish"},
	{Code: "sl-SI", Label: "斯洛文尼亚语", English: "Slovenian"},
	{Code: "zh-CN", Label: "中文", English: "Chinese"},
}

// DefaultLanguage is used when a config has no valid language.
const DefaultLanguage = "de-DE"

var languageAliases = buildLanguageAliases()

func buildLanguageAliases() map[string]string {
	aliases := make(map[string]string, len(Languages)*4)
	for _, l := range Languages {
		code := strings.ToLower(l.Code)
		aliases[code] = l.Code
		aliases[strings.ReplaceAll(code, "-", "_")] = l.Code
		if i := strings.IndexByte(code, '-'); i > 0 {
			short := code[:i]
			if _, exists := aliases[short]; !exists {
				aliases[short] = l.Code
			}
		}
		aliases[strings.ToLower(l.Label)] = l.Code
		aliases[strings.ToLower(l.English)] = l.Code
	}
	return aliases
}

// LookupLang resolves a full AutoEval locale code (de-DE), a short alias
// (de, da, en…), a Chinese label (德语) or an English name (German).
func LookupLang(lang string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(lang))
	if key == "" {
		return "", false
	}
	if code, ok := languageAliases[key]; ok {
		return code, true
	}
	return "", false
}

// NormalizeLang resolves a known language to its canonical AutoEval locale
// code, falling back to the default language for config values.
func NormalizeLang(lang string) string {
	if code, ok := LookupLang(lang); ok {
		return code
	}
	return DefaultLanguage
}

// LanguageLabel returns the Chinese display label for a language code.
func LanguageLabel(lang string) string {
	code := NormalizeLang(lang)
	for _, l := range Languages {
		if l.Code == code {
			return l.Label
		}
	}
	return code
}
