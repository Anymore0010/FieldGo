package app

import (
	"math"
	"strings"
	"time"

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

// moveRuleLive reorders the output rules under the pointer. It only moves the
// models; preview refresh and persistence wait for finishRuleDrag.
func (a *App) moveRuleLive(dragID, targetID string, before bool) {
	models := a.rules.Peek()
	from := ruleIndex(models, dragID)
	to := ruleIndex(models, targetID)
	if from < 0 || to < 0 || from == to {
		return
	}
	insert := to
	if !before {
		insert++
	}
	if from == insert || from+1 == insert {
		return
	}
	oldY := make(map[string]float32, len(models))
	for _, m := range models {
		if m.cardSet {
			oldY[m.id] = m.card.Bounds().Y
		}
	}
	moved := ui.MoveItems(models, []int{from}, insert)
	a.rules.Set(moved)
	a.reindex()
	a.layout.Update(func(v int) int { return v + 1 })
	a.c.Post(func() { a.animateRuleShifts(dragID, oldY) })
}

// animateRuleShifts plays the other cards from where they were to where they
// moved, as a sortable list does.
func (a *App) animateRuleShifts(dragID string, oldY map[string]float32) {
	for _, m := range a.rules.Peek() {
		if m.id == dragID || m.shift == nil || !m.cardSet {
			continue
		}
		before, ok := oldY[m.id]
		if !ok {
			continue
		}
		delta := before - m.card.Bounds().Y
		if math.Abs(float64(delta)) < 0.5 {
			continue
		}
		m.shift.Jump(delta)
		m.shift.Animate(0, ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
	}
}

func (a *App) finishRuleDrag() {
	a.ruleDragging = false
	a.clearRuleDrag()
	a.layoutChanged()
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
		delete(m.jsonEls, name)
		delete(m.jsonShifts, name)
	} else {
		fields = append(fields, name)
	}
	m.jsonFields.Set(fields)
	a.syncJSONKeyText(m)
	a.cellsChanged()
}

// moveJSONFieldLive reorders selected fields while the row is dragged.
func (a *App) moveJSONFieldLive(m *RuleModel, dragField, targetField string, before bool) {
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
	if from == insert || from+1 == insert {
		return
	}
	oldY := make(map[string]float32, len(fields))
	for _, f := range fields {
		if el, ok := m.jsonEls[f]; ok {
			oldY[f] = el.Bounds().Y
		}
	}
	moved := ui.MoveItems(fields, []int{from}, insert)
	m.jsonFields.Set(moved)
	a.c.Post(func() { a.animateJSONShifts(m, dragField, oldY) })
}

func (a *App) animateJSONShifts(m *RuleModel, dragField string, oldY map[string]float32) {
	for _, f := range m.jsonFields.Peek() {
		if f == dragField {
			continue
		}
		el, ok := m.jsonEls[f]
		shift := m.jsonShifts[f]
		if !ok || shift == nil {
			continue
		}
		before, ok := oldY[f]
		if !ok {
			continue
		}
		delta := before - el.Bounds().Y
		if math.Abs(float64(delta)) < 0.5 {
			continue
		}
		shift.Jump(delta)
		shift.Animate(0, ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
	}
}

func (a *App) finishJSONFieldDrag(m *RuleModel) {
	a.jsonFieldDragging = false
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
