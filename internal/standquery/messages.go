package standquery

import (
	"strings"
)

// Turn is one conversation round: the user utterance and the optional system
// reply. The last round normally has no system reply.
type Turn struct {
	User   string `json:"user"`
	System string `json:"system,omitempty"`
}

// RowContext is the conversation context resolved for one input row.
type RowContext struct {
	Turns []Turn
	Err   string
}

// BuildContexts groups rows by uid and builds each row's cumulative context:
// rows sharing a non-empty uid are turns of one conversation (in table order),
// so row i's context is the earlier same-uid rows as history followed by row i
// itself as the final turn. Rows with an empty uid are independent single-turn
// conversations. When a row has a non-empty system column, that reply follows
// its user text once the row becomes history for a later turn; the final turn
// never carries a system reply.
func BuildContexts(rows []RowInput) []RowContext {
	out := make([]RowContext, len(rows))
	histories := map[string][]Turn{}
	for i, row := range rows {
		text := row.Text
		if strings.TrimSpace(text) == "" {
			out[i] = RowContext{Err: "text 为空"}
			continue
		}
		uid := strings.TrimSpace(row.UID)
		if uid == "" {
			out[i] = RowContext{Turns: []Turn{{User: text}}}
			continue
		}
		hist := histories[uid]
		turns := make([]Turn, 0, len(hist)+1)
		turns = append(turns, hist...)
		turns = append(turns, Turn{User: text})
		out[i] = RowContext{Turns: turns}
		histories[uid] = append(hist, Turn{User: text, System: row.System})
	}
	return out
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

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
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
