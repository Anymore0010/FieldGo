package app

import (
	"fmt"

	"github.com/Anymore0010/FieldGo/internal/converter"
	"github.com/Anymore0010/FieldGo/internal/store"
)

// sessionState is the workspace state restored on the next launch. The source
// files themselves are never copied into app data; the project reopens their
// paths and the rules are resolved from the library.
type sessionState struct {
	Sources []string `json:"sources,omitempty"`
	Sample  string   `json:"sample,omitempty"`
	Tab     int      `json:"tab,omitempty"`
	Merge   string   `json:"merge,omitempty"`
	RuleID  string   `json:"ruleId,omitempty"`
}

// loadSession reads the active project and the window state that goes with it.
func loadSession(tool string) sessionState {
	var s sessionState
	ws, err := store.LoadWorkspace(tool)
	if err != nil {
		return s
	}
	p, err := store.LoadProject(tool, ws.ActiveProject)
	if err != nil {
		return sessionState{Tab: ws.Tab, Sample: ws.Sample}
	}
	s = sessionState{
		Sources: p.Inputs,
		Sample:  ws.Sample,
		Tab:     ws.Tab,
		Merge:   p.Merge,
		RuleID:  p.RuleSet,
	}
	if s.Tab < 0 || s.Tab > 1 {
		s.Tab = 0
	}
	if s.Merge != "rows" && s.Merge != "append" {
		s.Merge = ""
	}
	clean := s.Sources[:0]
	for _, p := range s.Sources {
		if p != "" {
			clean = append(clean, p)
		}
	}
	s.Sources = clean
	return s
}

// saveSession writes the active project first, then the workspace that points
// at it, so a partially written launch never loses the project.
func saveSession(tool string, s sessionState) error {
	p, err := store.LoadProject(tool, store.DefaultProjectID)
	if err != nil {
		p = store.Project{ID: store.DefaultProjectID, Tool: tool}
	}
	p.Tool = tool
	if p.Name == "" || p.Name == "未命名批次" {
		p.Name = "表格转换"
	}
	p.Inputs = append([]string(nil), s.Sources...)
	p.Merge = s.Merge
	p.RuleSet = s.RuleID
	if err := store.SaveProject(tool, p); err != nil {
		return fmt.Errorf("无法保存项目：%w", err)
	}
	ws := store.Workspace{
		ActiveProject: store.DefaultProjectID,
		Tab:           s.Tab,
		Sample:        s.Sample,
	}
	if err := store.SaveWorkspace(tool, ws); err != nil {
		return fmt.Errorf("无法保存工作区：%w", err)
	}
	return nil
}

func (a *App) saveSessionNow() {
	if !a.convertSessionLoaded {
		return
	}
	s := sessionState{
		Sources: append([]string(nil), a.sourcePaths...),
		Sample:  a.sessionSample,
		Tab:     a.tab.Peek(),
		Merge:   a.sessionMerge,
		RuleID:  a.ruleID,
	}
	_ = saveSession(store.ConvertTool, s)
}

// restoreSession reopens the source files from the previous run. When there
// is no session, the app stays on the first-run open prompt. It runs once,
// lazily: only when table-convert is the active tool at startup or when the
// user switches to it, so a stand_query launch never loads or announces
// table-convert rules and files in the background.
func (a *App) restoreSession() {
	if a.convertSessionLoaded {
		return
	}
	a.convertSessionLoaded = true
	s := loadSession(store.ConvertTool)
	migratedID, migrated := a.migrateLegacyRules()
	if s.RuleID != "" {
		if !a.selectStoredRule(s.RuleID) {
			a.selectDefaultRule()
		}
	} else if migrated {
		if !a.selectStoredRule(migratedID) {
			a.selectDefaultRule()
		}
	} else {
		a.selectDefaultRule()
	}
	if len(s.Sources) > 0 {
		a.sourcePaths = append([]string(nil), s.Sources...)
		a.sessionMerge = s.Merge
		a.busy.Set(true)
		go a.loadPaths(s.Sources, s.Tab, s.Merge)
		return
	}
	if s.Sample == "customer" {
		t, err := converter.NewCustomerSample()
		if err != nil {
			a.ready = true
			return
		}
		rules := converter.CustomerSampleRules()
		if len(a.savedRules) > 0 && rulesCompatible(t.Fields, a.savedRules) {
			rules = a.savedRules
		} else {
			a.clearActiveRule()
		}
		a.sessionSample = "customer"
		a.sessionMerge = ""
		a.applyTable(t, rules)
		if s.Tab == 1 {
			a.tab.Set(1)
		}
		a.ready = true
		a.schedulePersist()
		return
	}
	a.ready = true
}
