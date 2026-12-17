package standquery

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Issue is one validation finding. Warnings do not fail a row.
type Issue struct {
	Message string
	Warning bool
}

// ValidationInput is one candidate label plus the conversation it came from.
type ValidationInput struct {
	Service      string
	Intent       string
	Type         string
	StandQuery   string
	Turns        []Turn
	Lang         string
	IgnoreEntity bool
}

var (
	placeholderRE = regexp.MustCompile(`<([^<>]*)>`)
	hanRE         = regexp.MustCompile(`\p{Han}`)
	singleAmpRE   = regexp.MustCompile(`^[A-Za-z_\p{Han}][A-Za-z0-9_\p{Han}]*\d*=`)
)

var foldMap = strings.NewReplacer(
	"ß", "ss",
	"ø", "o",
	"æ", "ae",
	"å", "a",
	"đ", "d",
	"ł", "l",
	"þ", "th",
	"ð", "d",
)

// Fold normalizes case and diacritics for slot-value matching. de and da
// differ on the Nordic letters and Danish aa.
func Fold(s, lang string) string {
	d := norm.NFD.String(strings.ToLower(s))
	var b strings.Builder
	b.Grow(len(d))
	for _, r := range d {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	out := foldMap.Replace(b.String())
	if lang == "da" {
		out = strings.ReplaceAll(out, "aa", "a")
	}
	return out
}

// Validate checks one service/intent/type/stand_query label deterministically.
func Validate(p *Protocol, in ValidationInput) []Issue {
	var issues []Issue
	add := func(msg string) { issues = append(issues, Issue{Message: msg}) }
	lang := NormalizeLang(in.Lang)
	service := strings.TrimSpace(in.Service)
	intent := strings.TrimSpace(in.Intent)
	typeCode := in.Type
	sq := in.StandQuery

	block, ok := p.Service(service)
	if !ok {
		add("service 未知或未在协议中声明")
		return issues
	}
	def, _, ok := p.Intent(service, intent)
	if !ok {
		add("intent 未知、已废弃或未在协议中声明")
		return issues
	}
	allowedType := false
	var tb *TypeBlock
	for i := range def.Types {
		if def.Types[i].Type == typeCode {
			allowedType = true
			tb = &def.Types[i]
			break
		}
	}
	if !allowedType || tb == nil {
		add(fmt.Sprintf("intent/type 组合 (%s/%s/%q) 未在协议中声明", service, intent, typeCode))
		return issues
	}

	// Required/empty contract for the type.
	if tb.StandQuery {
		if strings.TrimSpace(sq) == "" {
			add("当前 intent/type 的 stand_query 不能为空")
		}
	} else {
		if strings.TrimSpace(sq) != "" {
			add("当前 intent/type 的 stand_query 必须为空字符串")
		}
	}

	if strings.TrimSpace(sq) != "" {
		issues = append(issues, validateShape(p, block, service, intent, sq, lang, in.Turns, in.IgnoreEntity)...)
	}

	if service == "weather" {
		if fixed, isPage := WeatherPages[intent]; isPage {
			if sq != fixed {
				add(fmt.Sprintf("weather 页面意图的 stand_query 必须为固定话术「%s」", fixed))
			}
		}
	}
	return issues
}

// Errors returns the non-warning messages of issues.
func Errors(issues []Issue) []string {
	var out []string
	for _, it := range issues {
		if !it.Warning {
			out = append(out, it.Message)
		}
	}
	return out
}

// Messages returns every message, prefixed for warnings.
func Messages(issues []Issue) []string {
	out := make([]string, 0, len(issues))
	for _, it := range issues {
		if it.Warning {
			out = append(out, "警告："+it.Message)
		} else {
			out = append(out, it.Message)
		}
	}
	return out
}

func validateShape(p *Protocol, block *ServiceBlock, service, intent, sq, lang string, turns []Turn, ignoreEntity bool) []Issue {
	var issues []Issue
	add := func(msg string) { issues = append(issues, Issue{Message: msg}) }
	warn := func(msg string) { issues = append(issues, Issue{Message: msg, Warning: true}) }

	if strings.Contains(sq, "【") || strings.Contains(sq, "】") {
		add("stand_query 含未替换的模板占位词【】")
	}
	if strings.Contains(sq, "#") {
		add("stand_query 含 #（与多意图分隔符同形）；请转写为不含 # 的写法")
	}
	if strings.Contains(sq, "%") {
		add("stand_query 含残留的 % 占位符")
	}
	if sq == service+":"+intent {
		add("stand_query 误填为 service:intent 标识符，应为中文标准查询文本")
	}

	frame := sq
	var parts []string
	if idx := strings.Index(sq, "&&"); idx >= 0 {
		frame = sq[:idx]
		parts = strings.Split(sq[idx+2:], "&&")
	}

	// A single & directly before slot=value is a broken separator.
	for i := 0; i < len(sq); i++ {
		if sq[i] != '&' {
			continue
		}
		prevAmp := i > 0 && sq[i-1] == '&'
		nextAmp := i+1 < len(sq) && sq[i+1] == '&'
		if !prevAmp && !nextAmp && singleAmpRE.MatchString(sq[i+1:]) {
			add("槽位分隔符必须为双 &&，检测到单个 & 后紧跟槽位赋值")
			break
		}
	}

	// Placeholders in the template part.
	matches := placeholderRE.FindAllStringSubmatchIndex(frame, -1)
	names := make([]string, 0, len(matches))
	for _, m := range matches {
		inner := frame[m[2]:m[3]]
		if inner == "" || !slotNameRE.MatchString(inner) {
			add(fmt.Sprintf("占位符 <%s> 格式错误或为协议式占位", inner))
			continue
		}
		names = append(names, inner)
	}
	without := placeholderRE.ReplaceAllString(frame, "")
	if strings.ContainsAny(without, "<>") {
		add("stand_query 占位符格式错误（存在未闭合的 < 或 >）")
	}
	uniqueNames := uniqueStrings(names)

	// && assignments.
	type mapping struct {
		key   string
		value string
	}
	var mapped []mapping
	mappedSet := map[string]bool{}
	for _, part := range parts {
		if part == "" {
			add("槽位映射格式错误（存在空映射）")
			continue
		}
		at := strings.Index(part, "=")
		if at < 1 {
			add("槽位映射格式错误（缺少 key=value）")
			continue
		}
		key := strings.TrimSpace(part[:at])
		value := part[at+1:]
		if !slotNameRE.MatchString(key) {
			add(fmt.Sprintf("槽位 key %q 格式非法", key))
			continue
		}
		if strings.TrimSpace(value) == "" {
			add(fmt.Sprintf("槽位 %s 的映射值为空", key))
		} else {
			if value != strings.TrimSpace(value) {
				add(fmt.Sprintf("槽位 %s 的值不能含首尾空白", key))
			}
			if value != strings.ToLower(value) {
				add(fmt.Sprintf("槽位 %s 的值必须保留原文小写：%q", key, value))
			}
		}
		if mappedSet[key] {
			add(fmt.Sprintf("槽位 %s 映射重复", key))
			continue
		}
		mappedSet[key] = true
		mapped = append(mapped, mapping{key: key, value: value})
	}
	mappedKeys := make([]string, len(mapped))
	for i, m := range mapped {
		mappedKeys[i] = m.key
	}

	// Allowed slots and 扣槽/抽槽 contracts.
	for _, name := range uniqueNames {
		family := SlotFamily(name)
		spec, ok := p.Slot(service, family)
		if !ok {
			add(fmt.Sprintf("未声明的槽位 %s（不在 %s.allowed_slots 内）", name, service))
			continue
		}
		if !spec.Kou {
			add(fmt.Sprintf("槽位 %s 只能抽槽（&&key=value），模板内不得出现占位符", name))
		}
		if !spec.Chou {
			add(fmt.Sprintf("槽位 %s 未声明为可抽槽", name))
		}
	}
	templateSet := map[string]bool{}
	for _, n := range uniqueNames {
		templateSet[n] = true
	}
	for _, m := range mapped {
		family := SlotFamily(m.key)
		spec, ok := p.Slot(service, family)
		if !ok {
			add(fmt.Sprintf("未声明的槽位 %s（不在 %s.allowed_slots 内）", m.key, service))
			continue
		}
		if !spec.Chou {
			add(fmt.Sprintf("槽位 %s 未声明为可抽槽", m.key))
		}
		if spec.Kou && !templateSet[m.key] {
			add(fmt.Sprintf("槽位 %s 为扣槽，必须在模板中写成占位符", m.key))
		}
	}
	for _, name := range uniqueNames {
		if !mappedSet[name] {
			add(fmt.Sprintf("占位符 <%s> 缺少对应的 &&%s=value 映射", name, name))
		}
	}

	// Placeholder and mapping count/order.
	templateCount := 0
	for _, name := range names {
		if spec, ok := p.Slot(service, SlotFamily(name)); !ok || spec.Kou {
			templateCount++
		}
	}
	paramCount := 0
	for _, m := range mapped {
		if spec, ok := p.Slot(service, SlotFamily(m.key)); ok && spec.Kou {
			paramCount++
		}
	}
	if templateCount != paramCount {
		add(fmt.Sprintf("槽位数量不匹配：模板占位 %d 个，&& 映射 %d 个", templateCount, paramCount))
	}
	if len(mappedKeys) >= len(uniqueNames) {
		match := true
		for i := range uniqueNames {
			if mappedKeys[i] != uniqueNames[i] {
				match = false
				break
			}
		}
		if !match {
			add("占位符与 && 映射的名称或顺序不一致")
		}
	}

	// Indexed / unique slot numbering.
	order := make([]string, 0, len(uniqueNames)+len(mappedKeys))
	seenKey := map[string]bool{}
	for _, n := range uniqueNames {
		if !seenKey[n] {
			seenKey[n] = true
			order = append(order, n)
		}
	}
	for _, k := range mappedKeys {
		if !seenKey[k] {
			seenKey[k] = true
			order = append(order, k)
		}
	}
	familyKeys := map[string][]string{}
	var familyOrder []string
	for _, key := range order {
		fam := SlotFamily(key)
		if _, seen := familyKeys[fam]; !seen {
			familyOrder = append(familyOrder, fam)
		}
		familyKeys[fam] = append(familyKeys[fam], key)
	}
	for _, fam := range familyOrder {
		spec, ok := p.Slot(service, fam)
		if !ok {
			continue
		}
		keys := familyKeys[fam]
		if spec.Indexed {
			for i, key := range keys {
				idx := SlotIndex(key)
				if idx == "" {
					add(fmt.Sprintf("槽位 %s 为可计数槽，必须带序号（如 %s0）", key, fam))
					continue
				}
				expected := fmt.Sprintf("%s%d", fam, i)
				if key != expected {
					add(fmt.Sprintf("槽位 %s 必须按模板首次出现顺序从 0 连续编号（此处应为 %s）", key, expected))
				}
			}
			if service == "mapU" && fam == "poi" {
				if len(keys) == 0 || keys[0] != "poi0" {
					add("mapU 的 POI 槽必须从 poi0 开始，包括单个 POI")
				}
			}
		} else {
			for _, key := range keys {
				if SlotIndex(key) != "" {
					add(fmt.Sprintf("槽位 %s 为唯一槽，不得带序号", key))
				}
			}
		}
	}

	// Weather-specific rules.
	if service == "weather" {
		if !hanRE.MatchString(without) {
			add("weather 的 stand_query 必须使用中文语义骨架")
		}
		pos := map[string]int{}
		for i, k := range mappedKeys {
			pos[k] = i
		}
		for _, key := range mappedKeys {
			if SlotFamily(key) != "endDateOrig" {
				continue
			}
			suffix := SlotIndex(key)
			start := "dateOrig" + suffix
			startPos, okStart := pos[start]
			endPos := pos[key]
			if !okStart || startPos > endPos {
				add("endDateOrig 需要前置且成对的 dateOrig")
			}
		}
	}

	// The Chinese body after removing placeholders must not contain foreign
	// letters. && values stay in their original language.
	if bad := foreignLetter(without, lang); bad != "" {
		add(fmt.Sprintf("stand_query 主体必须为中文，不得包含外语字母（发现 %q）", bad))
	}

	// Slot values must appear in the conversation (unless exempted).
	if len(mapped) > 0 {
		text := Fold(MessagesText(turns), lang)
		for _, m := range mapped {
			value := strings.TrimSpace(m.value)
			if value == "" {
				continue
			}
			if strings.Contains(text, Fold(value, lang)) {
				continue
			}
			msg := fmt.Sprintf("stand_query 槽值 %q 未在 messages 中出现", value)
			if ignoreEntity {
				warn(msg)
			} else {
				add(msg)
			}
		}
	}
	return issues
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func foreignLetter(s, lang string) string {
	for _, r := range s {
		switch lang {
		case "da":
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || strings.ContainsRune("ÆØÅæøå", r) {
				return string(r)
			}
		default:
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || strings.ContainsRune("ÄÖÜäöüß", r) {
				return string(r)
			}
		}
	}
	return ""
}

// NormalizeLang maps a row or global language code to de/da.
func NormalizeLang(lang string) string {
	l := strings.ToLower(strings.TrimSpace(lang))
	if l == "da" || l == "danish" || l == "丹麦语" {
		return "da"
	}
	return "de"
}
