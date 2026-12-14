package app

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Anymore0010/FieldGo/internal/converter"
)

const (
	builtinRuleID   = "builtin:fullchain"
	builtinRuleName = "全链路表格转换"
)

//go:embed presets/fullchain.json
var builtinFullChainJSON []byte

type userRuleInfo struct {
	ID    string
	Name  string
	Rules int
}

func ruleDir() (string, error) {
	dir, err := dataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "rules"), nil
}

func builtinRuleSet() (*converter.RuleSet, error) {
	set, err := converter.ParseRuleSet(builtinFullChainJSON, builtinRuleName)
	if err != nil {
		return nil, err
	}
	set.Name = builtinRuleName
	return set, nil
}

func listUserRules() []userRuleInfo {
	dir, err := ruleDir()
	if err != nil {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := make([]userRuleInfo, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		set, err := converter.LoadRuleSet(filepath.Join(dir, entry.Name()))
		if err != nil || len(set.Rules) == 0 {
			continue
		}
		name := strings.TrimSpace(set.Name)
		if name == "" {
			name = id
		}
		out = append(out, userRuleInfo{ID: id, Name: name, Rules: len(set.Rules)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == out[j].Name {
			return out[i].ID < out[j].ID
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func ruleFilePath(id string) (string, error) {
	if id == "" || filepath.Base(id) != id || strings.ContainsAny(id, `/\\`) {
		return "", fmt.Errorf("无效的规则标识")
	}
	dir, err := ruleDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, id+".json"), nil
}

func loadUserRule(id string) (*converter.RuleSet, error) {
	path, err := ruleFilePath(id)
	if err != nil {
		return nil, err
	}
	return converter.LoadRuleSet(path)
}

func saveUserRule(id, name string, rules []converter.Rule) error {
	path, err := ruleFilePath(id)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("无法创建规则目录：%w", err)
	}
	return converter.SaveRuleSet(path, name, rules)
}

var ruleIDSeq atomic.Uint64

func newUserRuleID() string {
	return fmt.Sprintf("rule-%d-%d", time.Now().UnixNano(), ruleIDSeq.Add(1))
}

func uniqueRuleName(name, exceptID string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "我的规则"
	}
	existing := map[string]bool{builtinRuleName: true}
	for _, r := range listUserRules() {
		if r.ID != exceptID {
			existing[r.Name] = true
		}
	}
	if !existing[name] {
		return name
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s (%d)", name, i)
		if !existing[candidate] {
			return candidate
		}
	}
}

// migrateLegacyRules moves the old single rules.json store into the rule
// library once, so existing users keep their last rules as a normal rule set.
func (a *App) migrateLegacyRules() (string, bool) {
	dir, err := dataDir()
	if err != nil {
		return "", false
	}
	legacy := filepath.Join(dir, "rules.json")
	data, err := os.ReadFile(legacy)
	if err != nil {
		return "", false
	}
	set, err := converter.ParseRuleSet(data, "上次规则")
	if err != nil || len(set.Rules) == 0 {
		return "", false
	}
	name := uniqueRuleName(set.Name, "")
	id := newUserRuleID()
	if err := saveUserRule(id, name, set.Rules); err != nil {
		return "", false
	}
	done := legacy + ".migrated"
	_ = os.Remove(done)
	_ = os.Rename(legacy, done)
	return id, true
}

func (a *App) selectStoredRule(id string) bool {
	a.settlePendingRules()
	if id == builtinRuleID {
		set, err := builtinRuleSet()
		if err != nil {
			return false
		}
		a.savedRules = set.Rules
		a.ruleID = builtinRuleID
		a.ruleName = builtinRuleName
		a.ruleBuiltin = true
		return true
	}
	set, err := loadUserRule(id)
	if err != nil {
		return false
	}
	a.savedRules = set.Rules
	a.ruleID = id
	a.ruleName = set.Name
	a.ruleBuiltin = false
	return true
}

func (a *App) selectDefaultRule() {
	if !a.selectStoredRule(builtinRuleID) {
		a.clearActiveRule()
	}
}

func (a *App) clearActiveRule() {
	a.settlePendingRules()
	a.ruleID = ""
	a.ruleName = ""
	a.ruleBuiltin = false
	a.savedRules = nil
	a.rulesDirty = false
}
