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
// conversations. Input tables carry no system replies, so Turn.System stays
// empty; RenderMessages keeps the empty 系统: line for every non-final turn.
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
		histories[uid] = append(hist, Turn{User: text})
	}
	return out
}

// MessagesText returns the canonical rendered conversation text that the
// training-side checker searches for slot values.
func MessagesText(turns []Turn) string {
	return RenderMessages(turns)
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
// Empty system replies are omitted from history to keep payloads compatible
// with strict OpenAI-compatible endpoints; the canonical context field keeps
// every 系统: line, including the empty ones.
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

// RenderMessages turns rounds into the canonical context text used by the
// training pipeline (step0_build_query.py): one 用户:<text> line per turn,
// each non-final turn followed by a 系统: line (empty when the table has no
// system reply), and the final turn with no system line. The colon is ASCII
// and no space follows 系统:.
func RenderMessages(turns []Turn) string {
	var b strings.Builder
	for i, t := range turns {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString("用户:")
		b.WriteString(t.User)
		if i < len(turns)-1 {
			b.WriteByte('\n')
			b.WriteString("系统:")
			b.WriteString(t.System)
		}
	}
	return b.String()
}
