package app

import (
	"encoding/json"

	"github.com/Anymore0010/fieldgo/internal/converter"
	"os"
	"path/filepath"
)

// sessionState is the small amount of workspace state restored on the next
// launch. File data itself is not copied into app data; source paths are
// reopened and merged again.
type sessionState struct {
	Sources []string `json:"sources,omitempty"`
	Sample  string   `json:"sample,omitempty"`
	Tab     int      `json:"tab,omitempty"`
	Merge   string   `json:"merge,omitempty"`
	RuleID  string   `json:"ruleId,omitempty"`
}

func sessionPath() (string, error) {
	dir, err := dataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "session.json"), nil
}

func loadSession() sessionState {
	var s sessionState
	path, err := sessionPath()
	if err != nil {
		return s
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return sessionState{}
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

func saveSession(s sessionState) error {
	path, err := sessionPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func (a *App) saveSessionNow() {
	s := sessionState{
		Sources: append([]string(nil), a.sourcePaths...),
		Sample:  a.sessionSample,
		Tab:     a.tab.Peek(),
		Merge:   a.sessionMerge,
		RuleID:  a.ruleID,
	}
	_ = saveSession(s)
}

// restoreSession reopens the source files from the previous run. When there
// is no session, the app stays on the first-run open prompt.
func (a *App) restoreSession() {
	s := loadSession()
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
