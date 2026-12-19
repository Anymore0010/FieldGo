package standquery

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Anymore0010/FieldGo/internal/converter"
)

func testProtocol() *Protocol {
	trueVal := true
	charSlot := func(zh string, indexed, kou, chou bool) SlotSpec {
		return SlotSpec{Zh: zh, Indexed: indexed, Kou: kou, Chou: chou}
	}
	return &Protocol{
		Schema:    "intent_protocol/v9",
		TypeCodes: map[string]int{"simple": 0, "knowledge": 1, "state": 2, "memory": 3, "multimodal": 4},
		Hash:      "testhash",
		Services: map[string]*ServiceBlock{
			"musicX": {
				Summary:      "音乐服务",
				AllowedSlots: map[string]SlotSpec{"singer": charSlot("歌手", true, true, true)},
				Intents: map[string]*IntentDef{
					"play": {
						Status: "active", Zh: "播放音乐", Category: "音乐",
						Types: []TypeBlock{
							{Type: "simple", StandQuery: true, Description: "播放某歌手的歌", Templates: []string{"播放<singer>的歌"}, FCSupported: &trueVal},
							{Type: "knowledge", StandQuery: true, Description: "知识型播放", Templates: []string{"找一下<singer>的歌"}, FCSupported: &trueVal},
						},
					},
					"with_stand": {
						Status: "active", Zh: "标准说法播放",
						Types: []TypeBlock{{Type: "knowledge", StandQuery: false, Templates: []string{"播放那个歌手的歌"}}},
					},
					"baike": {
						Status: "active", Zh: "音乐百科",
						Types: []TypeBlock{{Type: "knowledge", StandQuery: false, Templates: []string{"介绍一下<singer0>"}}},
					},
					"all_no_sq": {
						Status: "active", Zh: "多类型全无sq",
						Types: []TypeBlock{
							{Type: "knowledge", StandQuery: false, Templates: []string{"甲"}},
							{Type: "state", StandQuery: false, Templates: []string{"乙"}},
						},
					},
					"old": {
						Status: "deprecated", Zh: "已废弃",
						Types: []TypeBlock{{Type: "simple", StandQuery: true, Templates: []string{"旧意图"}}},
					},
				},
			},
			"chat": {
				Summary: "闲聊",
				Intents: map[string]*IntentDef{"": {
					Status: "active", Zh: "闲聊",
					Types: []TypeBlock{{Type: "", StandQuery: false}},
				}},
			},
			"s0": {
				Summary: "拒识",
				Intents: map[string]*IntentDef{"": {
					Status: "active", Zh: "拒识",
					Types: []TypeBlock{{Type: "", StandQuery: false}},
				}},
			},
			"carControl": {
				Summary: "车辆控制",
				Intents: map[string]*IntentDef{
					"open_window": {
						Status: "active", Zh: "打开车窗",
						Types: []TypeBlock{{
							Type: "simple", StandQuery: true, Description: "打开指定位置车窗",
							Templates: []string{"打开[<position>]车窗"},
							NLUValues: "position=主驾|副驾|全车",
						}},
					},
					"pm25": {
						Status: "active", Zh: "空气监测",
						Types: []TypeBlock{{
							Type: "simple", StandQuery: true, Description: "打开发动机 PM2.5 监测",
							Templates: []string{"打开PM2.5监测"},
						}},
					},
					"eq": {
						Status: "active", Zh: "均衡器",
						Types: []TypeBlock{{
							Type: "simple", StandQuery: true, Description: "均衡器预设 EQ 设置",
							Templates: []string{"均衡器预设EQ设置为舞曲"},
						}},
					},
				},
			},
			"weather": {
				Summary: "天气查询",
				AllowedSlots: map[string]SlotSpec{
					"poi":         charSlot("地点", true, true, true),
					"dateOrig":    charSlot("[起始]日期/时间", false, false, true),
					"endDateOrig": charSlot("结束日期/时间", false, false, true),
				},
				Intents: map[string]*IntentDef{
					"query_weather_state": {
						Status: "active", Zh: "查询天气",
						Types: []TypeBlock{{
							Type: "simple", StandQuery: true, Description: "查询天气",
							Templates: []string{"查询天气", "查询<location.city#城市>的天气"},
						}},
					},
					"open_weather": {
						Status: "active", Zh: "打开天气",
						Types: []TypeBlock{{Type: "simple", StandQuery: true, Templates: []string{"打开天气"}}},
					},
					"close_weather": {
						Status: "active", Zh: "关闭天气",
						Types: []TypeBlock{{Type: "simple", StandQuery: true, Templates: []string{"关闭天气"}}},
					},
					"refresh_weather": {
						Status: "active", Zh: "刷新天气",
						Types: []TypeBlock{{Type: "simple", StandQuery: true, Templates: []string{"刷新天气"}}},
					},
				},
			},
			"mapU": {
				Summary:      "地图导航",
				AllowedSlots: map[string]SlotSpec{"poi": charSlot("地点", true, true, true)},
				Intents: map[string]*IntentDef{
					"navigate_poi": {
						Status: "active", Zh: "导航到POI",
						Types: []TypeBlock{{Type: "simple", StandQuery: true, Templates: []string{"导航到<poi>", "从<poi>导航到<poi>"}}},
					},
				},
			},
		},
	}
}

func TestEmbeddedProtocolLoads(t *testing.T) {
	p, err := LoadProtocol("")
	if err != nil {
		t.Fatalf("load embedded protocol: %v", err)
	}
	if !strings.HasPrefix(p.Schema, "intent_protocol/v") {
		t.Fatalf("schema = %q", p.Schema)
	}
	if len(p.Services) < 15 {
		t.Fatalf("services = %d", len(p.Services))
	}
	if p.Hash == "" {
		t.Fatal("protocol hash is empty")
	}
	if !p.ActiveIntent("weather", "open_weather") {
		t.Fatal("weather open_weather should be active")
	}
	if p.ActiveIntent("mapU", "navigate_poi_with_fuzzy") && true {
		// active is expected; deprecated must be rejected
	}
	for _, b := range p.Services {
		for name, def := range b.Intents {
			if def.Status == "deprecated" && p.ActiveIntent("mapU", name) {
				t.Fatalf("deprecated intent %s treated as active", name)
			}
		}
	}
	// Corrupted protocol fails with a clear error.
	if _, err := ParseProtocolBytes([]byte(`{"schema":"x","services":{}}`)); err == nil {
		t.Fatal("corrupted protocol should fail validation")
	}
	if _, err := LoadProtocol(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("missing protocol path should fail")
	}
}

func TestBuildContextsByUID(t *testing.T) {
	rows := []RowInput{
		{UID: "u1", Text: "Öffne das Fenster"},
		{UID: "u2", Text: "Wie spät ist es?"},
		{UID: "u1", Text: "Das linke"},
		{UID: "", Text: "Hallo"},
		{UID: "", Text: "Wie geht es dir?"},
		{UID: "u3", Text: ""},
	}
	ctxs := BuildContexts(rows)
	if len(ctxs) != len(rows) {
		t.Fatalf("contexts = %d", len(ctxs))
	}
	// Second turn of u1 carries the first turn as user history (no system reply).
	if len(ctxs[2].Turns) != 2 || ctxs[2].Turns[0].User != "Öffne das Fenster" || ctxs[2].Turns[0].System != "" || ctxs[2].Turns[1].User != "Das linke" || ctxs[2].Turns[1].System != "" {
		t.Fatalf("u1 turn2 context = %+v", ctxs[2].Turns)
	}
	if got := CurrentQuery(ctxs[2].Turns); got != "Das linke" {
		t.Fatalf("current query = %q", got)
	}
	// Canonical multi-turn context keeps an empty 系统: line after every
	// non-final turn, using ASCII colon and no trailing space.
	if got, want := RenderMessages(ctxs[2].Turns), "用户:Öffne das Fenster\n系统:\n用户:Das linke"; got != want {
		t.Fatalf("canonical context = %q, want %q", got, want)
	}
	if got, want := MessagesText(ctxs[2].Turns), "用户:Öffne das Fenster\n系统:\n用户:Das linke"; got != want {
		t.Fatalf("MessagesText = %q, want %q", got, want)
	}
	if got, want := RenderMessages(ctxs[0].Turns), "用户:Öffne das Fenster"; got != want {
		t.Fatalf("single-turn canonical context = %q, want %q", got, want)
	}
	hist := History(ctxs[2].Turns)
	if len(hist) != 1 || hist[0]["role"] != "user" || hist[0]["content"] != "Öffne das Fenster" {
		t.Fatalf("history = %+v", hist)
	}
	plan := BuildPlan(testProtocol(), []RowInput{
		{UID: "u1", Text: "Öffne das Fenster", Service: "carControl", Intent: "open_window", Type: "simple"},
		{UID: "u1", Text: "Das linke", Service: "carControl", Intent: "open_window", Type: "simple"},
	}, "de", false)
	if got, want := plan.Rows[1].Context, "用户:Öffne das Fenster\n系统:\n用户:Das linke"; got != want {
		t.Fatalf("plan context = %q, want %q", got, want)
	}
	// Empty uid rows are independent single-turn contexts.
	if len(ctxs[3].Turns) != 1 || len(ctxs[4].Turns) != 1 || ctxs[3].Turns[0].User != "Hallo" || ctxs[4].Turns[0].User != "Wie geht es dir?" {
		t.Fatalf("empty uid contexts = %+v / %+v", ctxs[3].Turns, ctxs[4].Turns)
	}
	// Empty text is an error.
	if ctxs[5].Err == "" {
		t.Fatal("empty text should produce a context error")
	}
	// Later turns of a uid only see earlier rows of the same uid.
	if len(ctxs[1].Turns) != 1 || ctxs[1].Turns[0].User != "Wie spät ist es?" {
		t.Fatalf("u2 context = %+v", ctxs[1].Turns)
	}
}

func TestValidateLabelContractAndShortCircuits(t *testing.T) {
	p := testProtocol()
	// chat/s0 without intent and empty stand_query are valid.
	turns := []Turn{{User: "Wie spät ist es?"}}
	if errs := Errors(Validate(p, ValidationInput{Service: "chat", Intent: "", Type: "", StandQuery: "", Turns: turns})); len(errs) != 0 {
		t.Fatalf("chat empty sq should be valid: %v", errs)
	}
	// stand_query=false with non-empty sq must both fail the empty contract and self-check shape.
	errs := Errors(Validate(p, ValidationInput{Service: "chat", Intent: "", Type: "", StandQuery: "闲聊#x", Turns: turns}))
	if len(errs) < 2 {
		t.Fatalf("chat non-empty sq errors = %v", errs)
	}
	joined := strings.Join(errs, "|")
	if !strings.Contains(joined, "必须为空") || !strings.Contains(joined, "#") {
		t.Fatalf("chat non-empty sq should report empty contract and # shape: %v", errs)
	}
	// deprecated intent rejected
	if errs := Errors(Validate(p, ValidationInput{Service: "musicX", Intent: "old", Type: "simple", StandQuery: "旧意图"})); len(errs) == 0 {
		t.Fatal("deprecated intent should fail")
	}
	// unknown service/type
	if errs := Errors(Validate(p, ValidationInput{Service: "nope", Intent: "x"})); len(errs) == 0 {
		t.Fatal("unknown service should fail")
	}
	if errs := Errors(Validate(p, ValidationInput{Service: "musicX", Intent: "play", Type: "state", StandQuery: "播放<歌手0>的歌"})); len(errs) == 0 {
		t.Fatal("undeclared type should fail")
	}
	// required non-empty
	if errs := Errors(Validate(p, ValidationInput{Service: "musicX", Intent: "play", Type: "simple", StandQuery: "", Turns: turns})); len(errs) == 0 {
		t.Fatal("missing sq should fail")
	}
}

func TestValidateSlots(t *testing.T) {
	p := testProtocol()
	turns := []Turn{{User: "Spiele Eason und Jay"}}
	base := ValidationInput{Service: "musicX", Intent: "play", Type: "simple", Turns: turns, Lang: "de"}
	valid := base
	valid.StandQuery = "播放<singer0>的歌&&singer0=eason"
	if errs := Errors(Validate(p, valid)); len(errs) != 0 {
		t.Fatalf("valid slot sq rejected: %v", errs)
	}

	cases := []struct {
		name string
		sq   string
		want string
	}{
		{"hash", "播放<singer0>的歌&&singer0=eason#1", "#"},
		{"brackets", "播放【歌手】的歌", "【】"},
		{"protocol placeholder", "播放<value.offset#数值>的歌", "占位符"},
		{"percent", "播放<singer0>的歌&&singer0=eason%", "%"},
		{"uppercase value", "播放<singer0>的歌&&singer0=Eason", "小写"},
		{"value not in messages", "播放<singer0>的歌&&singer0=unknown", "未在 messages"},
		{"unknown slot", "播放<artist0>的歌&&artist0=eason", "未声明"},
		{"bare indexed slot", "播放<singer>的歌&&singer=eason", "序号"},
		{"wrong order", "播放<singer0>和<singer1>的歌&&singer1=eason&&singer0=jay", "顺序"},
		{"missing mapping", "播放<singer0>和<singer1>的歌&&singer0=eason", "缺少"},
		{"count mismatch", "播放<singer0>的歌&&singer0=eason&&singer1=jay", "数量"},
		{"empty value", "播放<singer0>的歌&&singer0=", "为空"},
		{"single ampersand", "播放<singer0>的歌&singer0=eason", "&&"},
		{"foreign sentence", "播放<singer0>的歌Fenster offnen&&singer0=eason", "外语"},
		{"literal identifier", "musicX:play", "标识符"},
		{"duplicate mapping", "播放<singer0>的歌&&singer0=eason&&singer0=eason", "重复"},
		{"mixed bare numbered", "从<singer>到<singer0>&&singer0=eason", "序号"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := base
			in.StandQuery = tc.sq
			errs := Errors(Validate(p, in))
			if len(errs) == 0 {
				t.Fatalf("expected error containing %q, got none", tc.want)
			}
			if !strings.Contains(strings.Join(errs, "|"), tc.want) {
				t.Fatalf("errors %v lack %q", errs, tc.want)
			}
		})
	}

	// Ignore entity check downgrades only the message-presence check to warning.
	in := base
	in.StandQuery = "播放<singer0>的歌&&singer0=unknown"
	in.IgnoreEntity = true
	issues := Validate(p, in)
	if len(Errors(issues)) != 0 {
		t.Fatalf("ignore entity should not error: %v", Messages(issues))
	}
	if len(issues) != 1 || !issues[0].Warning || !strings.Contains(issues[0].Message, "未在 messages") {
		t.Fatalf("ignore entity issues = %+v", issues)
	}
}

func TestValidateIndexedAndMapU(t *testing.T) {
	p := testProtocol()
	turns := []Turn{{User: "Navigiere von A nach B und C"}}
	ok := ValidationInput{Service: "mapU", Intent: "navigate_poi", Type: "simple", StandQuery: "从<poi0>导航到<poi1>&&poi0=a&&poi1=b", Turns: turns}
	if errs := Errors(Validate(p, ok)); len(errs) != 0 {
		t.Fatalf("valid mapU sq rejected: %v", errs)
	}
	for _, sq := range []string{
		"导航到<poi>&&poi=a",
		"导航到<poi1>&&poi1=a",
		"从<poi0>导航到<poi2>&&poi0=a&&poi2=b",
	} {
		in := ok
		in.StandQuery = sq
		errs := Errors(Validate(p, in))
		if len(errs) == 0 {
			t.Fatalf("mapU sq %q should fail", sq)
		}
	}
}

func TestValidateWeather(t *testing.T) {
	p := testProtocol()
	turns := []Turn{{User: "Wie ist das Wetter übermorgen in Berlin?"}}
	base := ValidationInput{Service: "weather", Intent: "query_weather_state", Type: "simple", Turns: turns, Lang: "de"}

	valid := base
	valid.StandQuery = "查询<poi0>后天的天气&&poi0=berlin&&dateOrig=übermorgen"
	if errs := Errors(Validate(p, valid)); len(errs) != 0 {
		t.Fatalf("valid weather sq rejected: %v", errs)
	}

	dateInTemplate := base
	dateInTemplate.Turns = []Turn{{User: "morgen berlin"}}
	dateInTemplate.StandQuery = "查询<poi0><dateOrig>的天气&&poi0=berlin&&dateOrig=morgen"
	if errs := Errors(Validate(p, dateInTemplate)); len(errs) == 0 || !strings.Contains(strings.Join(errs, "|"), "只能抽槽") {
		t.Fatalf("dateOrig placeholder should fail: %v", errs)
	}

	missingStart := base
	missingStart.Turns = []Turn{{User: "berlin freitag"}}
	missingStart.StandQuery = "查询<poi0>的天气&&poi0=berlin&&endDateOrig=freitag"
	if errs := Errors(Validate(p, missingStart)); len(errs) == 0 || !strings.Contains(strings.Join(errs, "|"), "endDateOrig") {
		t.Fatalf("endDateOrig without dateOrig should fail: %v", errs)
	}

	// weather body must be Chinese.
	foreign := base
	foreign.Turns = []Turn{{User: "berlin wetter"}}
	foreign.StandQuery = "Wetter<poi0>&&poi0=berlin"
	if errs := Errors(Validate(p, foreign)); len(errs) == 0 {
		t.Fatal("non-Chinese weather frame should fail")
	}

	// Fixed page intents.
	page := ValidationInput{Service: "weather", Intent: "open_weather", Type: "simple", Turns: []Turn{{User: "öffne wetter"}}}
	page.StandQuery = "打开天气"
	if errs := Errors(Validate(p, page)); len(errs) != 0 {
		t.Fatalf("fixed weather page rejected: %v", errs)
	}
	page.StandQuery = "打开天气页面"
	if errs := Errors(Validate(p, page)); len(errs) == 0 || !strings.Contains(strings.Join(errs, "|"), "固定话术") {
		t.Fatalf("wrong weather page phrase should fail: %v", errs)
	}
}

func TestValidateDanishAndGermanLetterSets(t *testing.T) {
	p := testProtocol()
	turns := []Turn{{User: "Öffne das Fenster"}}
	// German letter class rejects ä.
	de := ValidationInput{Service: "carControl", Intent: "open_window", Type: "simple", StandQuery: "打开ä车窗", Turns: turns, Lang: "de"}
	if errs := Errors(Validate(p, de)); len(errs) == 0 || !strings.Contains(strings.Join(errs, "|"), "ä") {
		t.Fatalf("de should reject ä: %v", errs)
	}
	// Danish letter class rejects å/Æ/Ø.
	da := ValidationInput{Service: "carControl", Intent: "open_window", Type: "simple", StandQuery: "打开å车窗", Turns: turns, Lang: "da"}
	if errs := Errors(Validate(p, da)); len(errs) == 0 || !strings.Contains(strings.Join(errs, "|"), "å") {
		t.Fatalf("da should reject å: %v", errs)
	}
	da2 := ValidationInput{Service: "carControl", Intent: "open_window", Type: "simple", StandQuery: "打开Æ车窗", Turns: turns, Lang: "da"}
	if errs := Errors(Validate(p, da2)); len(errs) == 0 || !strings.Contains(strings.Join(errs, "|"), "Æ") {
		t.Fatalf("da should reject Æ: %v", errs)
	}
	// Folding accepts ß/ø/æ/å equivalents in slot values.
	fa := ValidationInput{Service: "musicX", Intent: "play", Type: "simple", StandQuery: "播放<singer0>的歌&&singer0=großer", Turns: []Turn{{User: "Spiele Grosser"}}, Lang: "de"}
	if errs := Errors(Validate(p, fa)); len(errs) != 0 {
		t.Fatalf("fold should match grosser vs großer: %v", errs)
	}
	daSlot := ValidationInput{Service: "musicX", Intent: "play", Type: "simple", StandQuery: "播放<singer0>的歌&&singer0=søren", Turns: []Turn{{User: "Spiele soren"}}, Lang: "da"}
	if errs := Errors(Validate(p, daSlot)); len(errs) != 0 {
		t.Fatalf("fold should match soren vs søren: %v", errs)
	}
}

func TestLanguageListMatchesAutoEval(t *testing.T) {
	want := []struct{ code, label string }{
		{"en-US", "英语"}, {"ru-RU", "俄语"}, {"ar-SA", "阿拉伯语"}, {"th-TH", "泰语"},
		{"ja-JP", "日语"}, {"ms-MY", "马来语"}, {"id-ID", "印尼语"}, {"de-DE", "德语"},
		{"fr-FR", "法语"}, {"es-ES", "西班牙语"}, {"pt-PT", "葡萄牙语"}, {"it-IT", "意大利语"},
		{"pl-PL", "波兰语"}, {"da-DK", "丹麦语"}, {"nl-NL", "荷兰语"}, {"nb-NO", "挪威语"},
		{"sv-SE", "瑞典语"}, {"sl-SI", "斯洛文尼亚语"}, {"zh-CN", "中文"},
	}
	if len(Languages) != len(want) {
		t.Fatalf("languages = %d, want %d", len(Languages), len(want))
	}
	for i, w := range want {
		if Languages[i].Code != w.code || Languages[i].Label != w.label {
			t.Fatalf("language %d = %+v, want %s/%s", i, Languages[i], w.code, w.label)
		}
		if got := NormalizeLang(w.code); got != w.code {
			t.Fatalf("NormalizeLang(%q) = %q", w.code, got)
		}
		if got := LanguageLabel(w.code); got != w.label {
			t.Fatalf("LanguageLabel(%q) = %q", w.code, got)
		}
	}
	for input, wantCode := range map[string]string{
		"de": "de-DE", "da": "da-DK", "en": "en-US", "zh": "zh-CN", "ja": "ja-JP",
		"德语": "de-DE", "日语": "ja-JP", "German": "de-DE", "da_dk": "da-DK",
	} {
		if got := NormalizeLang(input); got != wantCode {
			t.Fatalf("NormalizeLang(%q) = %q, want %q", input, got, wantCode)
		}
	}
	// Unknown values fall back to the default only for config normalization.
	if got := NormalizeLang("xx-XX"); got != DefaultLanguage {
		t.Fatalf("unknown fallback = %q", got)
	}
	// A row with an explicit unknown language fails instead of silently using de.
	p := testProtocol()
	plan := BuildPlan(p, []RowInput{{Text: "x", Service: "chat", Lang: "xx-XX"}}, DefaultLanguage, false)
	if plan.Rows[0].Action != ActionError || !strings.Contains(strings.Join(plan.Rows[0].Result.Issues, "|"), "未知语种") {
		t.Fatalf("unknown row language plan = %+v", plan.Rows[0])
	}
}

func TestValidateForeignScriptsAndLetters(t *testing.T) {
	p := testProtocol()
	turns := []Turn{{User: "Öffne das Fenster"}}
	for _, tc := range []struct {
		name, sq, lang string
	}{
		{"russian", "打开окно", "ru-RU"},
		{"arabic", "打开نافذة", "ar-SA"},
		{"thai", "打开หน้าต่าง", "th-TH"},
		{"kana", "打开まど", "ja-JP"},
		{"hangul", "打开창문", "ko-KR"},
		{"french accent", "打开fenêtre", "fr-FR"},
		{"german umlaut", "打开Fensterä", "de-DE"},
	} {
		errs := Errors(Validate(p, ValidationInput{Service: "carControl", Intent: "open_window", Type: "simple", StandQuery: tc.sq, Turns: turns, Lang: tc.lang}))
		if len(errs) == 0 {
			t.Errorf("%s: expected foreign script/letter error for %q", tc.name, tc.sq)
		}
	}
	// A language's own letters inside a slot value remain legal.
	slot := ValidationInput{Service: "musicX", Intent: "play", Type: "simple", StandQuery: "播放<singer0>的歌&&singer0=françois", Turns: []Turn{{User: "Spiele françois"}}, Lang: "fr-FR"}
	if errs := Errors(Validate(p, slot)); len(errs) != 0 {
		t.Fatalf("slot value accented letters should be allowed: %v", errs)
	}
}

func TestPromptAndParseLabel(t *testing.T) {
	p := testProtocol()
	msgs := BuildMessages(p, PromptRequest{
		Service: "musicX", Intent: "play", TypeInput: "", Lang: "de",
		Turns: []Turn{{User: "Spiele Eason"}, {User: "Seine berühmten Lieder"}},
	})
	if len(msgs) != 2 || msgs[0].Role != "system" || msgs[1].Role != "user" {
		t.Fatalf("messages = %+v", msgs)
	}
	sys := msgs[0].Content
	for _, want := range []string{"播放<singer0>的歌", "找一下<singer0>的歌", "allowed_slots", "singer", "必须从允许的 type 集合", "stand_query 不得含 #", "context", "history", "current_query"} {
		if !strings.Contains(sys, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(msgs[1].Content), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["current_query"] != "Seine berühmten Lieder" {
		t.Fatalf("payload = %v", payload)
	}
	if got, want := payload["context"], "用户:Spiele Eason\n系统:\n用户:Seine berühmten Lieder"; got != want {
		t.Fatalf("payload context = %q, want %q", got, want)
	}
	hist, _ := payload["history"].([]any)
	if len(hist) != 1 {
		t.Fatalf("history = %v", payload["history"])
	}
	if h0, _ := hist[0].(map[string]any); h0["role"] != "user" || h0["content"] != "Spiele Eason" {
		t.Fatalf("history[0] = %v", hist[0])
	}
	// Three-turn context keeps every empty system round in both payload forms.
	three := BuildMessages(p, PromptRequest{
		Service: "musicX", Intent: "play", TypeInput: "simple", Lang: "de",
		Turns: []Turn{{User: "t1"}, {User: "t2"}, {User: "t3"}},
	})
	var threePayload map[string]any
	if err := json.Unmarshal([]byte(three[1].Content), &threePayload); err != nil {
		t.Fatal(err)
	}
	if got, want := threePayload["context"], "用户:t1\n系统:\n用户:t2\n系统:\n用户:t3"; got != want {
		t.Fatalf("three-turn context = %q, want %q", got, want)
	}
	if h, _ := threePayload["history"].([]any); len(h) != 2 {
		t.Fatalf("three-turn history = %v", threePayload["history"])
	}
	noSQ := BuildMessages(p, PromptRequest{Service: "musicX", Intent: "with_stand", TypeInput: "knowledge", Lang: "de", Turns: []Turn{{User: "x"}}})
	if !strings.Contains(noSQ[0].Content, `必须为空字符串`) {
		t.Fatal("no-sq type instruction missing")
	}
	repaired := RepairMessages(msgs, `{"type":"simple","stand_query":"bad"}`, Label{Type: "simple", StandQuery: "bad"}, []string{"槽位缺失"})
	if len(repaired) != 4 || !strings.Contains(repaired[3].Content, "槽位缺失") {
		t.Fatalf("repair messages = %+v", repaired)
	}

	for _, raw := range []string{
		`{"type":"simple","stand_query":"打开车窗"}`,
		"```json\n{\"type\":\"simple\",\"stand_query\":\"打开车窗\"}\n```",
		"Here you go:\n```\n{\"type\":\"simple\",\"stand_query\":\"打开车窗\"}\n```\n",
	} {
		label, err := ParseLabel(raw)
		if err != nil {
			t.Fatalf("parse %q: %v", raw, err)
		}
		if label.Type != "simple" || label.StandQuery != "打开车窗" {
			t.Fatalf("label = %+v", label)
		}
	}
	if _, err := ParseLabel(`{"type":"simple"}`); err == nil {
		t.Fatal("missing stand_query should fail")
	}
	if _, err := ParseLabel("no json"); err == nil {
		t.Fatal("plain text should fail")
	}
}

func TestClientChatRetriesAndAuth(t *testing.T) {
	var calls atomic.Int32
	var gotAuth, gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		var req chatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		gotModel = req.Model
		n := calls.Add(1)
		if n == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"message":"temporary"}}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": "```json\n{\"type\":\"simple\",\"stand_query\":\"打开车窗\"}\n```"}}},
		})
	}))
	defer srv.Close()

	c := NewClient(ClientConfig{BaseURL: srv.URL + "/v1", Model: "m1", APIKey: "secret-key", Timeout: 5 * time.Second})
	content, err := c.Chat(context.Background(), []ChatMessage{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("calls = %d, want 2 (retry once)", calls.Load())
	}
	if gotAuth != "Bearer secret-key" || gotModel != "m1" {
		t.Fatalf("auth=%q model=%q", gotAuth, gotModel)
	}
	label, err := ParseLabel(content)
	if err != nil || label.StandQuery != "打开车窗" {
		t.Fatalf("label=%+v err=%v", label, err)
	}

	// 401 is not retried.
	var c401 atomic.Int32
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c401.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"bad key"}}`))
	}))
	defer bad.Close()
	c2 := NewClient(ClientConfig{BaseURL: bad.URL, Model: "m"})
	if _, err := c2.Chat(context.Background(), []ChatMessage{{Role: "user", Content: "x"}}); err == nil || c401.Load() != 1 {
		t.Fatalf("401 err=%v calls=%d", err, c401.Load())
	}
}

type fakeLLM struct {
	srv   *httptest.Server
	calls atomic.Int32
}

func newFakeLLM(t *testing.T, handler func(call int, req chatRequest) (string, int)) *fakeLLM {
	t.Helper()
	f := &fakeLLM{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(400)
			return
		}
		n := int(f.calls.Add(1))
		content, status := handler(n, req)
		if status == 0 {
			status = 200
		}
		if status != 200 {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(content))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": content}}},
		})
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func TestEngineShortCircuitsRepairCache(t *testing.T) {
	p := testProtocol()
	dir := t.TempDir()
	cache, err := OpenCache(dir)
	if err != nil {
		t.Fatal(err)
	}
	rows := []RowInput{
		{Text: "Wie spät ist es?", Service: "chat", Intent: "", Type: ""},
		{Text: "öffne Wetter", Service: "weather", Intent: "open_weather"},
		{Text: "Öffne das Fenster", Service: "carControl", Intent: "open_window", Type: "simple"},
		{Text: "Spiele Eason", Service: "musicX", Intent: "play"},
		{Text: "Spiele Eason", Service: "s0", Intent: "", Type: ""},
		{Text: "Spiele Eason", Service: "musicX", Intent: "baike"},
		{Text: "", Service: "chat", Intent: ""},
		{Text: "Spiele Eason und Jay", Service: "musicX", Intent: "play", Type: "simple"},
	}
	// The handler answers per row: carControl first returns an invalid sq so
	// the repair round must return a valid one.
	f2 := newFakeLLM(t, func(call int, req chatRequest) (string, int) {
		last := req.Messages[len(req.Messages)-1].Content
		sys := req.Messages[0].Content
		if strings.Contains(last, "validation_errors") {
			if strings.Contains(last, "打开车窗#x") {
				return `{"type":"simple","stand_query":"打开车窗"}`, 200
			}
			return `{"type":"simple","stand_query":"播放<singer0>的歌&&singer0=eason"}`, 200
		}
		if strings.Contains(sys, "carControl") && strings.Contains(sys, "open_window") {
			return `{"type":"simple","stand_query":"打开车窗#x"}`, 200
		}
		// Multi-type and fixed-simple musicX rows both return a valid simple label.
		return `{"type":"simple","stand_query":"播放<singer0>的歌&&singer0=eason"}`, 200
	})
	client := NewClient(ClientConfig{BaseURL: f2.srv.URL, Model: "fake-model", APIKey: "k"})

	var progress []int
	results := Run(context.Background(), p, rows, RunOptions{
		DefaultLang: "de",
		Client:      client,
		Cache:       cache,
		Concurrency: 2,
		OnResult:    func(_ int, _ Result, done, _ int) { progress = append(progress, done) },
	})
	if len(progress) != len(rows) || progress[len(progress)-1] != len(rows) {
		t.Fatalf("progress = %v", progress)
	}
	// chat/s0 skipped, weather page fixed.
	if results[0].Status != StatusSkipped || results[0].StandQuery != "" {
		t.Fatalf("chat result = %+v", results[0])
	}
	if results[1].Status != StatusOK || results[1].StandQuery != "打开天气" || results[1].Calls != 0 {
		t.Fatalf("weather page = %+v", results[1])
	}
	// repaired row
	if results[2].Status != StatusRepaired || results[2].StandQuery != "打开车窗" || results[2].Calls != 2 {
		t.Fatalf("repaired row = %+v", results[2])
	}
	// multi-type chooses simple
	if results[3].Status != StatusOK || results[3].Type != "simple" || results[3].StandQuery != "播放<singer0>的歌&&singer0=eason" {
		t.Fatalf("multi-type row = %+v", results[3])
	}
	if results[4].Status != StatusSkipped || results[5].Status != StatusSkipped {
		t.Fatalf("s0/baike = %+v / %+v", results[4], results[5])
	}
	if results[6].Status != StatusFailed || len(results[6].Issues) == 0 {
		t.Fatalf("malformed messages = %+v", results[6])
	}
	if results[7].Status != StatusOK || results[7].Type != "simple" {
		t.Fatalf("fixed simple row = %+v", results[7])
	}

	// Cache hit: second run uses no network calls.
	before := f2.calls.Load()
	cache2, _ := OpenCache(dir)
	results2 := Run(context.Background(), p, rows, RunOptions{
		DefaultLang: "de",
		Client:      client,
		Cache:       cache2,
		Concurrency: 2,
	})
	if f2.calls.Load() != before {
		t.Fatalf("cache run made %d extra calls", f2.calls.Load()-before)
	}
	if !results2[2].UsedCache || results2[2].Status != StatusRepaired || results2[2].StandQuery != "打开车窗" {
		t.Fatalf("cached row = %+v", results2[2])
	}
	if !results2[3].UsedCache || results2[3].Type != "simple" {
		t.Fatalf("cached multi-type row = %+v", results2[3])
	}
}

func TestUIDContextSentToModel(t *testing.T) {
	p := testProtocol()
	var payloads []string
	f := newFakeLLM(t, func(call int, req chatRequest) (string, int) {
		if len(req.Messages) > 1 {
			payloads = append(payloads, req.Messages[len(req.Messages)-1].Content)
		}
		return `{"type":"simple","stand_query":"打开车窗"}`, 200
	})
	client := NewClient(ClientConfig{BaseURL: f.srv.URL, Model: "m"})
	rows := []RowInput{
		{UID: "u1", Text: "Öffne das Fenster", Service: "carControl", Intent: "open_window", Type: "simple"},
		{UID: "u2", Text: "Spiele Eason", Service: "musicX", Intent: "play", Type: "simple"},
		{UID: "u1", Text: "Das linke", Service: "carControl", Intent: "open_window", Type: "simple"},
	}
	results := Run(context.Background(), p, rows, RunOptions{Client: client, Concurrency: 1})
	if len(results) != 3 {
		t.Fatalf("results = %+v", results)
	}
	if len(payloads) != 3 {
		t.Fatalf("payloads = %d, want 3", len(payloads))
	}
	// Row 3 (second turn of u1) must carry row 1 as user history.
	var third map[string]any
	if err := json.Unmarshal([]byte(payloads[2]), &third); err != nil {
		t.Fatalf("payload json: %v (%s)", err, payloads[2])
	}
	if third["current_query"] != "Das linke" {
		t.Fatalf("second turn current_query = %v", third["current_query"])
	}
	if got, want := third["context"], "用户:Öffne das Fenster\n系统:\n用户:Das linke"; got != want {
		t.Fatalf("second turn context = %q, want %q", got, want)
	}
	hist, _ := third["history"].([]any)
	if len(hist) != 1 {
		t.Fatalf("second turn history = %v", third["history"])
	}
	first, _ := hist[0].(map[string]any)
	if first["role"] != "user" || first["content"] != "Öffne das Fenster" {
		t.Fatalf("second turn history content = %v", hist)
	}
	// Row 2 (different uid) is a single-turn context.
	var secondRow map[string]any
	if err := json.Unmarshal([]byte(payloads[1]), &secondRow); err != nil {
		t.Fatal(err)
	}
	if secondRow["current_query"] != "Spiele Eason" {
		t.Fatalf("u2 current_query = %v", secondRow["current_query"])
	}
	if secondRow["context"] != "用户:Spiele Eason" {
		t.Fatalf("u2 context = %v", secondRow["context"])
	}
	if h, _ := secondRow["history"].([]any); len(h) != 0 {
		t.Fatalf("u2 history should be empty: %v", secondRow["history"])
	}
}

func TestEngineFailedAfterRepairs(t *testing.T) {
	p := testProtocol()
	f := newFakeLLM(t, func(call int, req chatRequest) (string, int) {
		return `{"type":"simple","stand_query":"打开Fenster offnen"}`, 200
	})
	client := NewClient(ClientConfig{BaseURL: f.srv.URL, Model: "m"})
	rows := []RowInput{{Text: "Öffne das Fenster", Service: "carControl", Intent: "open_window", Type: "simple"}}
	results := Run(context.Background(), p, rows, RunOptions{Client: client, MaxRepairs: 2})
	if len(results) != 1 || results[0].Status != StatusFailed {
		t.Fatalf("results = %+v", results)
	}
	if results[0].Calls != 3 {
		t.Fatalf("calls = %d, want 1 + 2 repairs", results[0].Calls)
	}
	if f.calls.Load() != 3 {
		t.Fatalf("server calls = %d, want 3", f.calls.Load())
	}
	if len(results[0].Issues) == 0 || !strings.Contains(strings.Join(results[0].Issues, "|"), "外语") {
		t.Fatalf("issues = %v", results[0].Issues)
	}
	if results[0].StandQuery != "打开Fenster offnen" {
		t.Fatalf("last candidate not kept: %q", results[0].StandQuery)
	}
}

func TestEngineCancel(t *testing.T) {
	p := testProtocol()
	started := make(chan struct{})
	f := newFakeLLM(t, func(call int, req chatRequest) (string, int) {
		select {
		case started <- struct{}{}:
		default:
		}
		time.Sleep(500 * time.Millisecond)
		return `{"type":"simple","stand_query":"打开车窗"}`, 200
	})
	client := NewClient(ClientConfig{BaseURL: f.srv.URL, Model: "m", Timeout: 5 * time.Second})
	ctx, cancel := context.WithCancel(context.Background())
	rows := make([]RowInput, 4)
	for i := range rows {
		rows[i] = RowInput{Text: "Öffne das Fenster", Service: "carControl", Intent: "open_window", Type: "simple"}
	}
	done := make(chan []Result, 1)
	go func() {
		done <- Run(ctx, p, rows, RunOptions{Client: client, Concurrency: 2})
	}()
	<-started
	cancel()
	select {
	case results := <-done:
		for _, r := range results {
			if r.Status != StatusFailed {
				t.Fatalf("canceled result = %+v", r)
			}
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
}

func TestConfigAndCacheFiles(t *testing.T) {
	dir := t.TempDir()
	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseURL != "https://api.deepseek.com/v1" || cfg.Model != "deepseek-flash" || cfg.Concurrency != 4 || cfg.TimeoutSeconds != 60 || cfg.Language != "de-DE" {
		t.Fatalf("defaults = %+v", cfg)
	}
	if cfg.TypeColumn != "" || len(cfg.LangValueMap) != 0 || cfg.Schema != ConfigSchema {
		t.Fatalf("defaults type/langmap/schema = %q %v %q", cfg.TypeColumn, cfg.LangValueMap, cfg.Schema)
	}
	cfg.APIKey = "local-secret"
	cfg.Concurrency = 99
	cfg.TimeoutSeconds = 1
	cfg.Language = "da"
	if err := SaveConfig(dir, cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.APIKey != "local-secret" || loaded.Concurrency != 16 || loaded.TimeoutSeconds != 60 || loaded.Language != "da-DK" {
		t.Fatalf("normalized = %+v", loaded)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json")); err != nil {
		t.Fatal(err)
	}

	c, err := OpenCache(dir)
	if err != nil {
		t.Fatal(err)
	}
	key := CacheKey("messages", "svc", "intent", "simple", "de", "hash", "model", false)
	if _, ok := c.Get(key); ok {
		t.Fatal("cache should start empty")
	}
	res := CachedResult{Label: Label{Type: "simple", StandQuery: "打开车窗"}, Type: "simple", Status: StatusOK}
	if err := c.Put(key, res); err != nil {
		t.Fatal(err)
	}
	c2, _ := OpenCache(dir)
	got, ok := c2.Get(key)
	if !ok || got.Label.StandQuery != "打开车窗" || got.Status != StatusOK {
		t.Fatalf("cached = %+v ok=%v", got, ok)
	}
	if CacheKey("messages", "svc", "intent", "simple", "de", "hash2", "model", false) == key {
		t.Fatal("protocol hash should change cache key")
	}
	if err := ClearCache(dir); err != nil {
		t.Fatal(err)
	}
	c3, _ := OpenCache(dir)
	if _, ok := c3.Get(key); ok {
		t.Fatal("cache should be cleared")
	}
}

func TestExportAppendsColumns(t *testing.T) {
	dir := t.TempDir()
	headers := []string{"uid", "text", "service"}
	rows := [][]string{{"1", "Hallo", "chat"}, {"2", "Öffne", "carControl"}}
	results := []Result{
		{StandQuery: "", Type: "", Status: StatusSkipped},
		{StandQuery: "打开车窗", Type: "simple", Status: StatusRepaired, Issues: []string{"警告：x"}},
	}
	for _, name := range []string{"out.csv", "out.xlsx", "out.jsonl"} {
		path := filepath.Join(dir, name)
		if err := Export(path, headers, rows, results); err != nil {
			t.Fatalf("export %s: %v", name, err)
		}
		tbl, err := converter.Load(path)
		if err != nil {
			t.Fatalf("load %s: %v", name, err)
		}
		want := []string{"uid", "text", "service", "stand_query", "type", "status", "issues"}
		if len(tbl.Fields) != len(want) {
			t.Fatalf("%s fields = %v", name, tbl.Fields)
		}
		for i, w := range want {
			if tbl.Fields[i].Name != w {
				t.Fatalf("%s field %d = %q, want %q", name, i, tbl.Fields[i].Name, w)
			}
		}
		if len(tbl.Rows) != 2 || tbl.Rows[1][3] != "打开车窗" || tbl.Rows[1][6] != "警告：x" {
			t.Fatalf("%s rows = %v", name, tbl.Rows)
		}
	}
}

func TestExportOverwritesExistingColumns(t *testing.T) {
	headers := []string{"uid", "text", "type", "stand_query"}
	rows := [][]string{{"u1", "Öffne", "simple", "旧值"}}
	results := []Result{{StandQuery: "打开车窗", Type: "simple", Status: StatusOK, Issues: []string{"warn"}}}
	outHeaders, outRows := AppendResultColumns(headers, rows, results)
	wantHeaders := []string{"uid", "text", "type", "stand_query", "status", "issues"}
	if len(outHeaders) != len(wantHeaders) {
		t.Fatalf("headers = %v", outHeaders)
	}
	for i, want := range wantHeaders {
		if outHeaders[i] != want {
			t.Fatalf("header %d = %q, want %q", i, outHeaders[i], want)
		}
	}
	// Existing type/stand_query columns are overwritten in place, not duplicated.
	if outRows[0][2] != "simple" || outRows[0][3] != "打开车窗" || outRows[0][4] != "ok" || outRows[0][5] != "warn" {
		t.Fatalf("row = %v", outRows[0])
	}
}

func TestPlanCounts(t *testing.T) {
	p := testProtocol()
	rows := []RowInput{
		{Text: "hi", Service: "chat", Intent: ""},
		{Text: "öffne wetter", Service: "weather", Intent: "open_weather"},
		{Text: "Spiele Eason", Service: "musicX", Intent: "with_stand", Type: "knowledge"},
		{Text: "Öffne", Service: "carControl", Intent: "open_window", Type: "simple"},
		{Text: "Spiele Eason", Service: "musicX", Intent: "play"},
		{Text: "", Service: "chat"},
	}
	plan := BuildPlan(p, rows, "de", false)
	if plan.Total != 6 || plan.CallCount != 2 || plan.Skipped != 4 {
		t.Fatalf("plan counts = total %d calls %d skipped %d", plan.Total, plan.CallCount, plan.Skipped)
	}
	if plan.Rows[0].Action != ActionSkip || plan.Rows[1].Action != ActionFixed || plan.Rows[2].Action != ActionSkip || plan.Rows[3].Action != ActionCall || plan.Rows[4].Action != ActionCall || plan.Rows[5].Action != ActionError {
		t.Fatalf("actions = %+v", plan.Rows)
	}
}

func TestCacheKeyIncludesLangAndModel(t *testing.T) {
	a := CacheKey("m", "s", "i", "simple", "de", "h", "model", false)
	if a == CacheKey("m", "s", "i", "simple", "da", "h", "model", false) {
		t.Fatal("lang should change key")
	}
	if a == CacheKey("m", "s", "i", "simple", "de", "h", "model2", false) {
		t.Fatal("model should change key")
	}
	if a == CacheKey("m", "s", "i", "simple", "de", "h", "model", true) {
		t.Fatal("ignore entity should change key")
	}
}

func TestValidateChineseBodyWithProtocolLatinTokens(t *testing.T) {
	p := testProtocol()
	turns := []Turn{{User: "Starte PM2.5 und EQ"}}
	// Protocol template abbreviations (PM2.5, EQ) are allowed.
	for _, tc := range []struct{ intent, sq string }{
		{"pm25", "打开PM2.5监测"},
		{"eq", "均衡器预设EQ设置为舞曲"},
	} {
		in := ValidationInput{Service: "carControl", Intent: tc.intent, Type: "simple", StandQuery: tc.sq, Turns: turns, Lang: "de"}
		if errs := Errors(Validate(p, in)); len(errs) != 0 {
			t.Fatalf("protocol Latin token rejected for %s: %v", tc.intent, errs)
		}
	}
	// A single unknown Latin token is only a warning (avoids killing abbreviations).
	warnIn := ValidationInput{Service: "carControl", Intent: "open_window", Type: "simple", StandQuery: "打开车窗AC", Turns: turns, Lang: "de"}
	issues := Validate(p, warnIn)
	if len(Errors(issues)) != 0 || len(issues) != 1 || !issues[0].Warning {
		t.Fatalf("single unknown Latin token should be a warning: %+v", issues)
	}
	// Two non-protocol Latin tokens (a foreign phrase) are an error.
	phrase := ValidationInput{Service: "carControl", Intent: "open_window", Type: "simple", StandQuery: "打开Fenster offnen", Turns: turns, Lang: "de"}
	if errs := Errors(Validate(p, phrase)); len(errs) == 0 || !strings.Contains(strings.Join(errs, "|"), "外语") {
		t.Fatalf("foreign phrase should error: %v", errs)
	}
	// Chinese skeleton is mandatory even when Latin tokens are allowed.
	noCJK := ValidationInput{Service: "carControl", Intent: "pm25", Type: "simple", StandQuery: "PM2.5", Turns: turns, Lang: "de"}
	if errs := Errors(Validate(p, noCJK)); len(errs) == 0 || !strings.Contains(strings.Join(errs, "|"), "中文") {
		t.Fatalf("missing CJK should error: %v", errs)
	}
	// Latin tokens from extracted slot values (user proper nouns) are allowed.
	slotLatin := ValidationInput{Service: "musicX", Intent: "play", Type: "simple", StandQuery: "播放<singer0>的歌&&singer0=eason", Turns: []Turn{{User: "Spiele Eason"}}, Lang: "de"}
	if errs := Errors(Validate(p, slotLatin)); len(errs) != 0 {
		t.Fatalf("slot value Latin should be allowed: %v", errs)
	}
}

func minimalProtocolBytes(standQuery bool, templates []string) []byte {
	doc := map[string]any{
		"schema": "intent_protocol/v9",
		"services": map[string]any{
			"demo": map[string]any{
				"summary": "演示服务",
				"allowed_slots": map[string]any{
					"poi": map[string]any{
						"zh": "地点", "indexed": true, "扣槽": true, "抽槽": true,
						"zh_pool": []string{"上海"},
					},
				},
				"intents": map[string]any{
					"go": map[string]any{
						"status": "active", "zh": "去某地",
						"types": []any{
							map[string]any{
								"type": "simple", "stand_query": standQuery,
								"description":            "导航去某地",
								"templates":              templates,
								"slots":                  []any{},
								"slot_values":            map[string]any{},
								"nlu":                    "",
								"nlu_values":             "",
								"infinite_slot_examples": []any{},
								"fc_supported":           true,
							},
						},
					},
				},
			},
		},
	}
	b, _ := json.MarshalIndent(doc, "", "  ")
	return b
}

func TestProtocolImportExportRestoreAndBehavior(t *testing.T) {
	dir := t.TempDir()
	builtin, err := LoadEffectiveProtocol(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if builtin.Source != SourceBuiltin || builtin.Hash == "" || len(builtin.RawJSON) == 0 {
		t.Fatalf("builtin protocol = source %q hash %q raw %d", builtin.Source, builtin.Hash, len(builtin.RawJSON))
	}

	// Import a valid modified protocol.
	good := minimalProtocolBytes(true, []string{"导航到<poi>"})
	imported, err := ImportProtocol(dir, good)
	if err != nil {
		t.Fatalf("import valid protocol: %v", err)
	}
	if imported.Hash == builtin.Hash {
		t.Fatal("modified protocol hash should differ from builtin")
	}
	effective, err := LoadEffectiveProtocol(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if effective.Source != SourceImported || effective.Hash != imported.Hash {
		t.Fatalf("effective = source %q hash %q, want imported %q", effective.Source, effective.Hash, imported.Hash)
	}
	rows := []RowInput{{Text: "导航去上海", Service: "demo", Intent: "go", Type: "simple"}}
	plan := BuildPlan(effective, rows, "de", false)
	if plan.Rows[0].Action != ActionCall {
		t.Fatalf("imported intent action = %s, want call", plan.Rows[0].Action)
	}
	turns := []Turn{{User: "Navigiere nach Shanghai"}}
	in := ValidationInput{Service: "demo", Intent: "go", Type: "simple", StandQuery: "导航到<poi0>&&poi0=shanghai", Turns: turns, Lang: "de"}
	if errs := Errors(Validate(effective, in)); len(errs) != 0 {
		t.Fatalf("imported protocol validation rejected: %v", errs)
	}

	// Export, then import the exported file into another data dir: roundtrip keeps hash and bytes.
	exportPath := filepath.Join(dir, "exported.json")
	if err := ExportProtocol(effective, exportPath); err != nil {
		t.Fatal(err)
	}
	exported1, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(exported1, []byte("\n  \"schema\"")) {
		t.Fatalf("export is not pretty-printed: %s", exported1[:80])
	}
	dir2 := t.TempDir()
	reimported, err := ImportProtocol(dir2, exported1)
	if err != nil {
		t.Fatalf("reimport exported protocol: %v", err)
	}
	if reimported.Hash != effective.Hash {
		t.Fatalf("roundtrip hash = %q, want %q", reimported.Hash, effective.Hash)
	}
	exportPath2 := filepath.Join(dir2, "exported2.json")
	if err := ExportProtocol(reimported, exportPath2); err != nil {
		t.Fatal(err)
	}
	exported2, _ := os.ReadFile(exportPath2)
	if !bytes.Equal(exported1, exported2) {
		t.Fatal("export/import/re-export bytes differ")
	}

	// Invalid imports must fail clearly and never overwrite the active protocol.
	invalidCases := [][]byte{
		[]byte(`{"schema":"wrong","services":{}}`),
		[]byte(`not json`),
		bytes.Replace(good, []byte(`"stand_query": true,`), []byte(``), 1),
		bytes.Replace(good, []byte(`"templates": [`), []byte(`"templates": "oops", "old": [`), 1),
		bytes.Replace(good, []byte(`"indexed": true,`), []byte(`"indexed": "yes",`), 1),
	}
	for i, bad := range invalidCases {
		if _, err := ImportProtocol(dir, bad); err == nil {
			t.Fatalf("invalid case %d should fail", i)
		}
	}
	afterBad, err := LoadEffectiveProtocol(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if afterBad.Hash != effective.Hash || afterBad.Source != SourceImported {
		t.Fatalf("invalid import overwrote active protocol: %+v", afterBad)
	}

	// Behavior follows a modified protocol: stand_query=false skips, constant template is fixed.
	skippedProto, err := ImportProtocol(dir, minimalProtocolBytes(false, []string{"导航到<poi>"}))
	if err != nil {
		t.Fatal(err)
	}
	plan = BuildPlan(skippedProto, rows, "de", false)
	if plan.Rows[0].Action != ActionSkip || plan.Rows[0].Result.Status != StatusSkipped || plan.Rows[0].Result.StandQuery != "" {
		t.Fatalf("stand_query=false plan = %+v", plan.Rows[0])
	}
	fixedBytes := minimalProtocolBytes(true, []string{"去上海"})
	fixedProto, err := ImportProtocol(dir, fixedBytes)
	if err != nil {
		t.Fatal(err)
	}
	plan = BuildPlan(fixedProto, rows, "de", false)
	if plan.Rows[0].Action != ActionFixed || plan.Rows[0].Result.StandQuery != "去上海" {
		t.Fatalf("constant template plan = %+v", plan.Rows[0])
	}
	// Changed template text changes the derived fixed phrase and validation.
	fixed2Proto, err := ImportProtocol(dir, minimalProtocolBytes(true, []string{"前往上海"}))
	if err != nil {
		t.Fatal(err)
	}
	if fixedPhrase, ok := fixed2Proto.FixedStandQuery("demo", "go", "simple"); !ok || fixedPhrase != "前往上海" {
		t.Fatalf("fixed phrase = %q ok=%v", fixedPhrase, ok)
	}
	badFixed := in
	badFixed.StandQuery = "导航到<poi0>&&poi0=shanghai"
	if errs := Errors(Validate(fixed2Proto, badFixed)); len(errs) == 0 || !strings.Contains(strings.Join(errs, "|"), "固定话术") {
		t.Fatalf("fixed phrase validation = %v", errs)
	}

	// External path override takes precedence and reports its source.
	extPath := filepath.Join(t.TempDir(), "external.json")
	if err := os.WriteFile(extPath, fixedBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	ext, err := LoadEffectiveProtocol(dir, extPath)
	if err != nil || ext.Source != SourceExternal || ext.SourcePath != extPath {
		t.Fatalf("external protocol = %+v err=%v", ext, err)
	}

	// Restore builtin removes the imported file and returns to embedded.
	if err := RestoreBuiltinProtocol(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ImportedProtocolPath(dir)); !os.IsNotExist(err) {
		t.Fatalf("imported protocol still exists: %v", err)
	}
	restored, err := LoadEffectiveProtocol(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if restored.Source != SourceBuiltin || restored.Hash != builtin.Hash {
		t.Fatalf("restored = source %q hash %q", restored.Source, restored.Hash)
	}
}

func TestProtocolChangeInvalidatesCacheKey(t *testing.T) {
	pA, err := ParseProtocolBytes(minimalProtocolBytes(true, []string{"导航到<poi>"}))
	if err != nil {
		t.Fatal(err)
	}
	pB, err := ParseProtocolBytes(minimalProtocolBytes(true, []string{"前往<poi>"}))
	if err != nil {
		t.Fatal(err)
	}
	if pA.Hash == pB.Hash {
		t.Fatal("changed protocol template should change hash")
	}
	keyA := CacheKey("用户：去上海", "demo", "go", "simple", "de", pA.Hash, "m", false)
	keyB := CacheKey("用户：去上海", "demo", "go", "simple", "de", pB.Hash, "m", false)
	if keyA == keyB {
		t.Fatal("protocol hash change should change cache key")
	}

	f := newFakeLLM(t, func(call int, req chatRequest) (string, int) {
		return `{"type":"simple","stand_query":"导航到<poi0>&&poi0=shanghai"}`, 200
	})
	client := NewClient(ClientConfig{BaseURL: f.srv.URL, Model: "m"})
	dir := t.TempDir()
	cache, _ := OpenCache(dir)
	rows := []RowInput{{Text: "Navigiere nach Shanghai", Service: "demo", Intent: "go", Type: "simple"}}
	r1 := Run(context.Background(), pA, rows, RunOptions{Client: client, Cache: cache})
	if r1[0].Status != StatusOK || r1[0].UsedCache || f.calls.Load() != 1 {
		t.Fatalf("first run = %+v calls=%d", r1[0], f.calls.Load())
	}
	cache2, _ := OpenCache(dir)
	r2 := Run(context.Background(), pB, rows, RunOptions{Client: client, Cache: cache2})
	if r2[0].UsedCache || f.calls.Load() != 2 {
		t.Fatalf("protocol change should miss cache: %+v calls=%d", r2[0], f.calls.Load())
	}
}

func TestPlanAllNoSQMultiTypeSkipsWithoutModel(t *testing.T) {
	p := testProtocol()
	rows := []RowInput{{Text: "Spiele Eason", Service: "musicX", Intent: "all_no_sq"}}
	plan := BuildPlan(p, rows, "de", false)
	if plan.CallCount != 0 || plan.Skipped != 1 {
		t.Fatalf("plan = calls %d skipped %d", plan.CallCount, plan.Skipped)
	}
	rp := plan.Rows[0]
	if rp.Action != ActionSkip || rp.Result.Status != StatusSkipped || rp.Result.StandQuery != "" {
		t.Fatalf("row plan = %+v", rp)
	}
}

func TestResolveLangCustomParamsAndValueMap(t *testing.T) {
	custom := map[string]string{
		"de_DE":       "de-DE",
		"custom_raw":  "ja-JP",
		"custom_lang": "德语",
		"foo":         "en_us",
	}
	cases := []struct {
		raw  string
		mapv map[string]string
		want string
	}{
		{"&language=de_DE&accent=mandarin", nil, "de-DE"},
		{"&language=en_us", nil, "en-US"},
		{"&accent=mandarin&language=fr_FR", nil, "fr-FR"},
		{"&attachparams.iat_params.language=da_DK", nil, "da-DK"},
		{"&language=de_DE&attachparams.iat_params.language=ja_JP", nil, "ja-JP"},
		{"de", nil, "de-DE"},
		{"de-DE", nil, "de-DE"},
		{"de_DE", nil, "de-DE"},
		{"德语", nil, "de-DE"},
		{"German", nil, "de-DE"},
		{"中文", nil, "zh-CN"},
		// User value map on the raw cell value (overrides built-in lookup).
		{"de", custom, "de-DE"},
		{"custom_raw", custom, "ja-JP"},
		{"custom_lang", custom, "de-DE"},
		// User value map on the language parsed from custom params.
		{"&language=foo&accent=mandarin", custom, "en-US"},
		{"&language=custom_lang", custom, "de-DE"},
		{"&language=de_DE&accent=mandarin", custom, "de-DE"},
	}
	for _, tc := range cases {
		got, ok := ResolveLang(tc.raw, tc.mapv)
		if !ok || got != tc.want {
			t.Errorf("ResolveLang(%q) = %q, %v; want %q, true", tc.raw, got, ok, tc.want)
		}
	}
	if got, ok := ResolveLang("&language=xx_XX", nil); ok || got != "" {
		t.Fatalf("unknown param language = %q, %v", got, ok)
	}
	if got, ok := ResolveLang("", custom); ok || got != "" {
		t.Fatalf("empty cell = %q, %v", got, ok)
	}

	// BuildPlan normalizes a custom-params lang cell for model calls and validation.
	p := testProtocol()
	plan := BuildPlan(p, []RowInput{{
		Text: "Öffne das Fenster", Service: "carControl", Intent: "open_window", Type: "simple",
		Lang: "&language=en_us&accent=mandarin",
	}}, DefaultLanguage, false)
	if plan.Rows[0].Action != ActionCall || plan.Rows[0].Lang != "en-US" {
		t.Fatalf("custom param plan = %+v", plan.Rows[0])
	}
	// The resolved lang reaches the model request and validation.
	var gotLang string
	f := newFakeLLM(t, func(call int, req chatRequest) (string, int) {
		for _, m := range req.Messages {
			if m.Role == "system" {
				gotLang = m.Content
			}
		}
		return `{"type":"simple","stand_query":"打开车窗"}`, 200
	})
	client := NewClient(ClientConfig{BaseURL: f.srv.URL, Model: "m"})
	res := Run(context.Background(), p, []RowInput{{
		Text: "Öffne das Fenster", Service: "carControl", Intent: "open_window", Type: "simple",
		Lang: "&language=de_DE&accent=mandarin",
	}}, RunOptions{Client: client})
	if res[0].Status != StatusOK {
		t.Fatalf("run with custom param lang = %+v", res[0])
	}
	if !strings.Contains(gotLang, "de-DE") {
		t.Fatalf("system prompt lacks resolved lang de-DE: %s", gotLang)
	}
}

func TestLangValueMapConfigAndTextParsing(t *testing.T) {
	dir := t.TempDir()
	// Version 1 config without lang_value_map still loads and upgrades on save.
	old := `{"schema":"fieldgo/standquery-config@1","base_url":"https://example/v1","model":"m","language":"de"}`
	if err := os.WriteFile(ConfigPath(dir), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Schema != ConfigSchema || cfg.LangValueMap != nil || cfg.TypeColumn != "" || cfg.Language != "de-DE" {
		t.Fatalf("v1 load = %+v", cfg)
	}
	cfg.LangValueMap = map[string]string{" de_DE ": "德语", "foo": "en_us", "": "de", "bar": " "}
	if err := SaveConfig(dir, cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Schema != ConfigSchema {
		t.Fatalf("schema = %q", loaded.Schema)
	}
	if len(loaded.LangValueMap) != 2 || loaded.LangValueMap["de_DE"] != "de-DE" || loaded.LangValueMap["foo"] != "en-US" {
		t.Fatalf("lang value map = %v", loaded.LangValueMap)
	}

	text := "\ufeff# comment\n\ncustom=日语\nfoo,fr_FR\nbar\tGerman\nbadline\n"
	m := ParseValueMapText(text)
	if len(m) != 3 || m["custom"] != "日语" || m["foo"] != "fr_FR" || m["bar"] != "German" {
		t.Fatalf("parsed map = %v", m)
	}
	if ParseValueMapText("   \n# only comments\n") != nil {
		t.Fatal("empty text should produce nil map")
	}
	round := ParseValueMapText(FormatValueMapText(map[string]string{"b": "de-DE", "a": "en-US"}))
	if len(round) != 2 || round["a"] != "en-US" || round["b"] != "de-DE" {
		t.Fatalf("roundtrip map = %v", round)
	}
}

func TestRunNotifiesRowStartOnlyForModelRows(t *testing.T) {
	p := testProtocol()
	release := make(chan struct{})
	started := make(chan int, 4)
	completed := make(chan Result, 4)
	f := newFakeLLM(t, func(call int, req chatRequest) (string, int) {
		<-release
		return `{"type":"simple","stand_query":"打开车窗"}`, 200
	})
	client := NewClient(ClientConfig{BaseURL: f.srv.URL, Model: "m", Timeout: 5 * time.Second})
	rows := []RowInput{
		{Text: "hi", Service: "chat", Intent: ""},                                                 // skipped
		{Text: "Öffne das Fenster", Service: "carControl", Intent: "open_window", Type: "simple"}, // model call
		{Text: "öffne Wetter", Service: "weather", Intent: "open_weather"},                        // fixed
		{Text: "", Service: "chat", Intent: ""},                                                   // pre-validation error
	}
	done := make(chan []Result, 1)
	go func() {
		done <- Run(context.Background(), p, rows, RunOptions{
			DefaultLang: "de",
			Client:      client,
			Concurrency: 2,
			OnRowStart:  func(i int) { started <- i },
			OnResult:    func(i int, res Result, done, total int) { completed <- res },
		})
	}()
	var startedIdx []int
	select {
	case idx := <-started:
		startedIdx = append(startedIdx, idx)
	case <-time.After(3 * time.Second):
		t.Fatal("OnRowStart was not called for the in-flight row")
	}
	if startedIdx[0] != 1 {
		t.Fatalf("OnRowStart index = %v, want only model row 1", startedIdx)
	}
	// While the model request is blocked, only non-model rows have completed.
	<-time.After(50 * time.Millisecond)
	select {
	case res := <-completed:
		if res.Status == StatusOK && res.StandQuery == "打开车窗" {
			t.Fatalf("model row completed before the model replied: %+v", res)
		}
	default:
	}
	close(release)
	select {
	case results := <-done:
		if results[1].Status != StatusOK || results[1].StandQuery != "打开车窗" {
			t.Fatalf("model row result = %+v", results[1])
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not finish")
	}
	close(started)
	for idx := range started {
		startedIdx = append(startedIdx, idx)
	}
	if len(startedIdx) != 1 || startedIdx[0] != 1 {
		t.Fatalf("OnRowStart fired for %v, want only [1]", startedIdx)
	}
}

func TestProtocolHashIgnoresFormatting(t *testing.T) {
	pretty := minimalProtocolBytes(true, []string{"导航到<poi>"})
	var compact bytes.Buffer
	if err := json.Compact(&compact, pretty); err != nil {
		t.Fatal(err)
	}
	p1, err := ParseProtocolBytes(pretty)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := ParseProtocolBytes(compact.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if p1.Hash != p2.Hash {
		t.Fatalf("formatting-only change altered hash: %s != %s", p1.Hash, p2.Hash)
	}
	changed, err := ParseProtocolBytes(minimalProtocolBytes(true, []string{"前往<poi>"}))
	if err != nil {
		t.Fatal(err)
	}
	if changed.Hash == p1.Hash {
		t.Fatal("template change should alter hash")
	}
}
