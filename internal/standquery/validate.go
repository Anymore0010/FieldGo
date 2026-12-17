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

type slotMapping struct {
	key   string
	value string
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
	latinTokenRE  = regexp.MustCompile(`\p{Latin}+`)
	// Letters from non-Latin, non-Han scripts that must never appear in the
	// Chinese body outside placeholders/&& values.
	foreignScriptRE = regexp.MustCompile(`[\p{Cyrillic}\p{Greek}\p{Arabic}\p{Hebrew}\p{Thai}\p{Devanagari}\p{Hiragana}\p{Katakana}\p{Hangul}]`)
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
	if NormalizeLang(lang) == "da-DK" {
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
		issues = append(issues, validateShape(p, block, def, tb, service, intent, typeCode, sq, lang, in.Turns, in.IgnoreEntity)...)
	}

	if fixed, ok := p.FixedStandQuery(service, intent, typeCode); ok && sq != fixed {
		add(fmt.Sprintf("当前 intent/type 的 stand_query 必须为固定话术「%s」", fixed))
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

func validateShape(p *Protocol, block *ServiceBlock, def *IntentDef, tb *TypeBlock, service, intent, typeCode, sq, lang string, turns []Turn, ignoreEntity bool) []Issue {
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
	var mapped []slotMapping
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
		mapped = append(mapped, slotMapping{key: key, value: value})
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
		} else {
			for _, key := range keys {
				if SlotIndex(key) != "" {
					add(fmt.Sprintf("槽位 %s 为唯一槽，不得带序号", key))
				}
			}
		}
	}

	// Paired tail slots (derived from slot key naming, not from service): a
	// mapped endXxx family whose matching start pair exists in allowed_slots
	// must be preceded by its paired start key.
	pos := map[string]int{}
	for i, k := range mappedKeys {
		pos[k] = i
	}
	for _, key := range mappedKeys {
		fam := SlotFamily(key)
		if !strings.HasPrefix(fam, "end") || len(fam) <= len("end") {
			continue
		}
		rem := strings.TrimPrefix(fam, "end")
		startFam := lowerFirst(rem)
		if _, ok := p.Slot(service, startFam); !ok {
			continue
		}
		suffix := SlotIndex(key)
		start := startFam + suffix
		startPos, okStart := pos[start]
		endPos := pos[key]
		if !okStart || startPos > endPos {
			add(fmt.Sprintf("%s 需要前置且成对的 %s", fam, startFam))
		}
	}

	// The Chinese body after removing placeholders must contain a Chinese
	// skeleton; && values stay in their original language.
	if !hanRE.MatchString(without) {
		add("stand_query 主体必须包含中文（中文骨架）")
	}
	if foreign := foreignScriptRE.FindString(without); foreign != "" {
		add(fmt.Sprintf("stand_query 主体不得包含非中文语种字符 %q（槽位与 && 值除外）", foreign))
	}
	allowedLatin := allowTokens(p, block, def, tb, mapped)
	var disallowed []string
	for _, tok := range latinTokenRE.FindAllString(without, -1) {
		lower := strings.ToLower(tok)
		if allowedLatin[lower] {
			continue
		}
		if hasNonASCIILatin(tok) {
			// A Latin word with language-specific letters (ä, å, é, ł, ø…)
			// is a strong signal of a foreign word rather than an abbreviation.
			add(fmt.Sprintf("stand_query 主体不得包含协议模板之外的外语字母词 %q", tok))
			continue
		}
		disallowed = append(disallowed, tok)
	}
	if len(disallowed) >= 2 {
		add(fmt.Sprintf("stand_query 主体疑似包含协议模板之外的整句外语：%s", strings.Join(disallowed, " ")))
	} else if len(disallowed) == 1 {
		warn(fmt.Sprintf("stand_query 主体含协议模板之外的拉丁词 %q（请确认是否为允许的缩写或专名）", disallowed[0]))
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

func hasNonASCIILatin(s string) bool {
	for _, r := range s {
		if r > 0x7F && unicode.Is(unicode.Latin, r) {
			return true
		}
	}
	return false
}

func addLatinTokens(dst map[string]bool, texts ...string) {
	for _, text := range texts {
		for _, tok := range latinTokenRE.FindAllString(text, -1) {
			dst[strings.ToLower(tok)] = true
		}
	}
}

// allowTokens collects the Latin tokens permitted in the Chinese skeleton: the
// current service/intent/type protocol text (templates, description,
// slot_values, nlu_values, slot zh pools) plus the current row's extracted
// slot values (proper nouns from the user's utterance).
func allowTokens(p *Protocol, block *ServiceBlock, def *IntentDef, tb *TypeBlock, mapped []slotMapping) map[string]bool {
	allowed := map[string]bool{}
	if block != nil {
		addLatinTokens(allowed, block.Summary)
		for name, spec := range block.AllowedSlots {
			addLatinTokens(allowed, name, spec.Zh)
			addLatinTokens(allowed, spec.ZhPool...)
		}
	}
	if def != nil {
		addLatinTokens(allowed, def.Zh, def.Category)
	}
	if tb != nil {
		addLatinTokens(allowed, tb.Description, tb.NLUValues)
		addLatinTokens(allowed, tb.Slots...)
		addLatinTokens(allowed, tb.InfiniteSlotExamples...)
		for _, tpl := range tb.Templates {
			addLatinTokens(allowed, tpl)
			if block != nil {
				addLatinTokens(allowed, DisplayTemplate(tpl, block.AllowedSlots))
			}
		}
		for k, v := range tb.SlotValues {
			addLatinTokens(allowed, k, v)
		}
	}
	for _, m := range mapped {
		addLatinTokens(allowed, m.key, m.value)
	}
	return allowed
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	if r[0] >= 'A' && r[0] <= 'Z' {
		r[0] += 'a' - 'A'
	}
	return string(r)
}
