package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// ruleDrag is the value a rule card's grip drags.
type ruleDrag struct{ id string }

// jsonFieldDrag is the value one selected JSON field row drags.
type jsonFieldDrag struct {
	rule  string
	field string
}

func ruleIndex(models []*RuleModel, id string) int {
	for i, m := range models {
		if m.id == id {
			return i
		}
	}
	return -1
}

func fieldIndex(fields []string, name string) int {
	for i, f := range fields {
		if f == name {
			return i
		}
	}
	return -1
}

// moveRule puts the dragged output rule before or after the target card.
func (a *App) moveRule(dragID, targetID string, before bool) {
	models := a.rules.Peek()
	from := ruleIndex(models, dragID)
	to := ruleIndex(models, targetID)
	if from < 0 || to < 0 || from == to {
		a.clearRuleDrag()
		return
	}
	insert := to
	if !before {
		insert++
	}
	moved := ui.MoveItems(models, []int{from}, insert)
	a.rules.Set(moved)
	a.reindex()
	a.layoutChanged()
	a.clearRuleDrag()
}

func (a *App) clearRuleDrag() {
	for _, m := range a.rules.Peek() {
		m.dragOver.Set(false)
		m.dragging.Set(false)
	}
}

// toggleJSONField adds a source field to the end of the JSON selection or
// removes it. The selection order is the JSON order.
func (a *App) toggleJSONField(m *RuleModel, name string) {
	if m.jsonMode.Peek() != "rows" {
		m.jsonMode.Set("rows")
		if strings.TrimSpace(m.jsonKeyText.Peek()) != "" {
			a.jsonModeChanged(m)
		}
	}
	fields := append([]string(nil), m.jsonFields.Peek()...)
	if i := fieldIndex(fields, name); i >= 0 {
		fields = append(fields[:i], fields[i+1:]...)
		delete(m.jsonKeys, name)
	} else {
		fields = append(fields, name)
	}
	m.jsonFields.Set(fields)
	a.syncJSONKeyText(m)
	a.cellsChanged()
}

// moveJSONField reorders selected JSON fields; compileJSON writes the object
// in this order.
func (a *App) moveJSONField(m *RuleModel, dragField, targetField string, before bool) {
	fields := m.jsonFields.Peek()
	from := fieldIndex(fields, dragField)
	to := fieldIndex(fields, targetField)
	if from < 0 || to < 0 || from == to {
		return
	}
	insert := to
	if !before {
		insert++
	}
	moved := ui.MoveItems(fields, []int{from}, insert)
	m.jsonFields.Set(moved)
	a.syncJSONKeyText(m)
	a.cellsChanged()
}

// syncJSONKeyText keeps the text-mode view in the same order as the rows.
func (a *App) syncJSONKeyText(m *RuleModel) {
	var lines []string
	for _, f := range m.jsonFields.Peek() {
		key := strings.TrimSpace(m.jsonKeys[f])
		if key == "" {
			key = f
		}
		lines = append(lines, f+"="+key)
	}
	m.jsonKeyText.Set(strings.Join(lines, "\n"))
}
