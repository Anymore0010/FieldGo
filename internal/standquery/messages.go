package standquery

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Turn is one conversation round: the user utterance and the optional system
// reply. The last round normally has no system reply.
type Turn struct {
	User   string `json:"user"`
	System string `json:"system,omitempty"`
}

// ParseMessages reads a messages cell in either supported form:
//
//  1. rendered multiline text: 用户：...\n系统：...\n用户：...
//  2. a JSON array string: [{"user":"...","system":"..."}]
func ParseMessages(cell string) ([]Turn, error) {
	trimmed := strings.TrimSpace(cell)
	if trimmed == "" {
		return nil, fmt.Errorf("messages 为空")
	}
	if strings.HasPrefix(trimmed, "[") {
		return parseMessagesJSON(trimmed)
	}
	return parseMessagesText(cell)
}

func parseMessagesJSON(raw string) ([]Turn, error) {
	var items []json.RawMessage
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, fmt.Errorf("messages JSON 解析失败：%w", err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("messages 数组为空")
	}
	turns := make([]Turn, 0, len(items))
	for i, item := range items {
		var obj struct {
			User   any `json:"user"`
			System any `json:"system"`
		}
		if err := json.Unmarshal(item, &obj); err != nil {
			var s string
			if err2 := json.Unmarshal(item, &s); err2 == nil {
				turns = append(turns, Turn{User: s})
				continue
			}
			return nil, fmt.Errorf("第 %d 轮不是对象", i+1)
		}
		user := anyString(obj.User)
		system := anyString(obj.System)
		if strings.TrimSpace(user) == "" && strings.TrimSpace(system) == "" {
			return nil, fmt.Errorf("第 %d 轮缺少 user/system", i+1)
		}
		turns = append(turns, Turn{User: user, System: system})
	}
	if len(turns) == 0 || strings.TrimSpace(turns[0].User) == "" {
		return nil, fmt.Errorf("第一轮缺少用户消息")
	}
	return turns, nil
}

func anyString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case json.Number:
		return x.String()
	case float64:
		return fmt.Sprint(x)
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprint(x)
	}
}

func parseMessagesText(cell string) ([]Turn, error) {
	cell = strings.ReplaceAll(cell, "\r\n", "\n")
	cell = strings.ReplaceAll(cell, "\r", "\n")
	lines := strings.Split(cell, "\n")
	var turns []Turn
	current := -1 // -1 none, 0 user, 1 system
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		role, rest, ok := splitSpeaker(line)
		if ok {
			if role == "user" {
				turns = append(turns, Turn{User: rest})
				current = 0
			} else {
				if len(turns) == 0 {
					return nil, fmt.Errorf("系统消息出现在用户消息之前")
				}
				if current == 0 && turns[len(turns)-1].System == "" {
					turns[len(turns)-1].System = rest
				} else if current == 1 {
					turns[len(turns)-1].System += "\n" + rest
				} else {
					return nil, fmt.Errorf("系统消息缺少对应用户轮")
				}
				current = 1
			}
			continue
		}
		if len(turns) == 0 {
			return nil, fmt.Errorf("无法识别的消息行：%s", truncate(line, 20))
		}
		// A continuation line belongs to the current speaker's message.
		if current == 1 {
			turns[len(turns)-1].System += "\n" + line
		} else {
			turns[len(turns)-1].User += "\n" + line
		}
	}
	if len(turns) == 0 {
		return nil, fmt.Errorf("messages 为空")
	}
	if strings.TrimSpace(turns[0].User) == "" {
		return nil, fmt.Errorf("第一轮缺少用户消息")
	}
	return turns, nil
}

func splitSpeaker(line string) (role, text string, ok bool) {
	prefixes := []struct {
		prefix string
		role   string
	}{
		{"用户", "user"},
		{"系统", "system"},
		{"user", "user"}, {"User", "user"},
		{"system", "system"}, {"System", "system"},
	}
	for _, p := range prefixes {
		if !strings.HasPrefix(line, p.prefix) {
			continue
		}
		rest := line[len(p.prefix):]
		rest = strings.TrimLeft(rest, " \t")
		if strings.HasPrefix(rest, "：") {
			rest = rest[len("："):]
		} else if strings.HasPrefix(rest, ":") {
			rest = rest[len(":"):]
		} else {
			continue
		}
		rest = strings.TrimLeft(rest, " \t")
		return p.role, rest, true
	}
	return "", "", false
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// MessagesText joins every user and system utterance, the same text the
// training-side checker searches for slot values.
func MessagesText(turns []Turn) string {
	parts := make([]string, 0, len(turns)*2)
	for _, t := range turns {
		if t.User != "" {
			parts = append(parts, t.User)
		}
		if t.System != "" {
			parts = append(parts, t.System)
		}
	}
	return strings.Join(parts, "\n")
}

// CurrentQuery returns the last user utterance.
func CurrentQuery(turns []Turn) string {
	for i := len(turns) - 1; i >= 0; i-- {
		if turns[i].User != "" {
			return turns[i].User
		}
	}
	return ""
}

// History returns prior rounds as role/content pairs for the prompt payload.
func History(turns []Turn) []map[string]string {
	out := make([]map[string]string, 0, len(turns)*2)
	for _, t := range turns[:maxInt(0, len(turns)-1)] {
		out = append(out, map[string]string{"role": "user", "content": t.User})
		if t.System != "" {
			out = append(out, map[string]string{"role": "assistant", "content": t.System})
		}
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// RenderMessages turns rounds back into the multiline review text.
func RenderMessages(turns []Turn) string {
	lines := make([]string, 0, len(turns)*2)
	for _, t := range turns {
		lines = append(lines, "用户："+t.User)
		if t.System != "" {
			lines = append(lines, "系统："+t.System)
		}
	}
	return strings.Join(lines, "\n")
}
