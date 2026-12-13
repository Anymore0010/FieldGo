package converter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// RuleSet is the saved form of a rule list. Source fields are referenced by
// header name, so the same set works on another file with the same columns.
type RuleSet struct {
	App     string    `json:"app"`
	Version int       `json:"version"`
	Name    string    `json:"name"`
	SavedAt time.Time `json:"saved_at"`
	Rules   []Rule    `json:"rules"`
}

const ruleSetVersion = 1

// SaveRuleSet writes rules as readable JSON.
func SaveRuleSet(path, name string, rules []Rule) error {
	if strings.TrimSpace(name) == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	set := RuleSet{
		App:     "fieldgo",
		Version: ruleSetVersion,
		Name:    name,
		SavedAt: time.Now(),
		Rules:   rules,
	}
	data, err := json.MarshalIndent(set, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("无法写入规则文件：%w", err)
	}
	if err := replaceFile(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// LoadRuleSet reads a saved rule set, also accepting a bare JSON array of
// rules for files written by hand.
func LoadRuleSet(path string) (*RuleSet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseRuleSet(data, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
}

// ParseRuleSet reads rule JSON, also accepting a bare JSON array of rules for
// files written by hand or embedded presets.
func ParseRuleSet(data []byte, fallbackName string) (*RuleSet, error) {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "[") {
		var rules []Rule
		if err := json.Unmarshal(data, &rules); err != nil {
			return nil, fmt.Errorf("规则文件不是有效的 JSON：%w", err)
		}
		return &RuleSet{App: "fieldgo", Version: ruleSetVersion, Name: fallbackName, Rules: rules}, nil
	}
	var set RuleSet
	if err := json.Unmarshal(data, &set); err != nil {
		return nil, fmt.Errorf("规则文件不是有效的 JSON：%w", err)
	}
	if set.App != "" && set.App != "fieldgo" {
		return nil, fmt.Errorf("这不是FieldGo的规则文件")
	}
	if set.Version > ruleSetVersion {
		return nil, fmt.Errorf("规则文件版本 %d 比当前版本新", set.Version)
	}
	if len(set.Rules) == 0 {
		return nil, fmt.Errorf("规则文件里没有规则")
	}
	if set.Name == "" {
		set.Name = fallbackName
	}
	return &set, nil
}

// RuleSetPath suggests a file name beside a table.
func RuleSetPath(t *Table) string {
	base := "输出表规则"
	if t != nil && t.Name != "" {
		base = strings.TrimSuffix(t.Name, filepath.Ext(t.Name)) + "_规则"
	}
	name := base + ".json"
	if t != nil && t.Path != "" {
		return filepath.Join(filepath.Dir(t.Path), name)
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, name)
	}
	return name
}
