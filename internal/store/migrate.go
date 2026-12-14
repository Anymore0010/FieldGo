package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Migrate archives the flat v1 layout (settings.json, session.json, rules/)
// into the current versioned layout. It is safe to call on every launch: a
// step only runs when its old file is present and its new document is not.
func Migrate() error {
	root, err := Root()
	if err != nil {
		return err
	}
	var errs []error
	if err := migrateSettings(root); err != nil {
		errs = append(errs, err)
	}
	if err := migrateSession(root); err != nil {
		errs = append(errs, err)
	}
	if err := migrateRules(root); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

type legacySettings struct {
	Zoom       float64 `json:"zoom"`
	Appearance string  `json:"appearance,omitempty"`
}

func migrateSettings(root string) error {
	src := filepath.Join(root, "settings.json")
	if _, err := os.Stat(appPath(root)); err == nil {
		return nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	st := Settings{Zoom: 1, Appearance: "system"}
	var old legacySettings
	if json.Unmarshal(data, &old) == nil {
		st.Zoom = old.Zoom
		st.Appearance = old.Appearance
	}
	if st.Zoom < 0.5 || st.Zoom > 2 {
		st.Zoom = 1
	}
	if st.Appearance != "light" && st.Appearance != "dark" {
		st.Appearance = "system"
	}
	if err := SaveSettings(st); err != nil {
		return fmt.Errorf("迁移设置失败：%w", err)
	}
	return archive(root, "settings.json")
}

type legacySession struct {
	Sources []string `json:"sources,omitempty"`
	Sample  string   `json:"sample,omitempty"`
	Tab     int      `json:"tab,omitempty"`
	Merge   string   `json:"merge,omitempty"`
	RuleID  string   `json:"ruleId,omitempty"`
}

func migrateSession(root string) error {
	src := filepath.Join(root, "session.json")
	if _, err := os.Stat(workspacePath(root)); err == nil {
		return nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var old legacySession
	_ = json.Unmarshal(data, &old)
	if old.Tab < 0 || old.Tab > 1 {
		old.Tab = 0
	}
	if old.Merge != "append" && old.Merge != "rows" {
		old.Merge = ""
	}
	inputs := make([]string, 0, len(old.Sources))
	for _, p := range old.Sources {
		if strings.TrimSpace(p) != "" {
			inputs = append(inputs, p)
		}
	}
	project := Project{
		ID:      DefaultProjectID,
		Name:    "表格转换",
		Tool:    "table",
		Inputs:  inputs,
		Merge:   old.Merge,
		RuleSet: old.RuleID,
	}
	if err := SaveProject(project); err != nil {
		return fmt.Errorf("迁移项目失败：%w", err)
	}
	ws := Workspace{ActiveProject: DefaultProjectID, Tab: old.Tab, Sample: old.Sample}
	if err := SaveWorkspace(ws); err != nil {
		return fmt.Errorf("迁移工作区失败：%w", err)
	}
	return archive(root, "session.json")
}

func migrateRules(root string) error {
	srcDir := filepath.Join(root, "rules")
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	dstDir := filepath.Join(root, "library", "rules")
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		src := filepath.Join(srcDir, entry.Name())
		dst := filepath.Join(dstDir, entry.Name())
		if _, err := os.Stat(dst); err == nil {
			// Never overwrite a library file that already exists.
			continue
		}
		if err := os.Rename(src, dst); err != nil {
			return fmt.Errorf("迁移规则 %s 失败：%w", entry.Name(), err)
		}
	}
	// Only succeeds when every rule moved and no conflicting file was kept.
	_ = os.Remove(srcDir)
	return nil
}

// archive moves a migrated v1 file under legacy/ so it cannot be read again.
func archive(root, name string) error {
	src := filepath.Join(root, name)
	if _, err := os.Stat(src); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	dir := filepath.Join(root, "legacy")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	dst := filepath.Join(dir, name)
	for i := 2; ; i++ {
		if _, err := os.Stat(dst); err != nil {
			break
		}
		dst = filepath.Join(dir, fmt.Sprintf("%s.%d", name, i))
	}
	if err := os.Rename(src, dst); err != nil {
		return fmt.Errorf("归档 %s 失败：%w", name, err)
	}
	return nil
}
