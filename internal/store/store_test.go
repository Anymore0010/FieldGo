package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func useTempRoot(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	return dir
}

func TestSettingsAndProjectRoundTrip(t *testing.T) {
	useTempRoot(t)
	if err := SaveSettings(Settings{Zoom: 1.25, Appearance: "dark"}); err != nil {
		t.Fatal(err)
	}
	st, err := LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if st.Schema != SettingsSchema || st.Zoom != 1.25 || st.Appearance != "dark" {
		t.Fatalf("settings = %+v", st)
	}

	created := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	first := Project{ID: "batch-a", Name: "批次 A", Tool: "table", Inputs: []string{"a.csv"}, Merge: "append", RuleSet: "fullchain", CreatedAt: created}
	if err := SaveProject(ConvertTool, first); err != nil {
		t.Fatal(err)
	}
	first.Inputs = []string{"a.csv", "b.csv"}
	if err := SaveProject(ConvertTool, first); err != nil {
		t.Fatal(err)
	}
	got, err := LoadProject(ConvertTool, "batch-a")
	if err != nil {
		t.Fatal(err)
	}
	if got.Schema != ProjectSchema || len(got.Inputs) != 2 || got.RuleSet != "fullchain" {
		t.Fatalf("project = %+v", got)
	}
	if !got.CreatedAt.Equal(created) {
		t.Fatalf("created_at changed: %v", got.CreatedAt)
	}
	if !got.UpdatedAt.After(created) {
		t.Fatalf("updated_at not advanced: %v", got.UpdatedAt)
	}
}

func TestRunRecord(t *testing.T) {
	useTempRoot(t)
	started := time.Now()
	run := Run{
		Project:    DefaultProjectID,
		Tool:       "table",
		Status:     "ok",
		StartedAt:  started,
		FinishedAt: started,
		Items:      []RunItem{{Inputs: []string{"a.csv"}, Output: "a_新表.xlsx", Rows: 3, Issues: 1}},
	}
	if err := SaveRun(ConvertTool, run); err != nil {
		t.Fatal(err)
	}
	ids, err := ListRuns(ConvertTool)
	if err != nil || len(ids) != 1 {
		t.Fatalf("runs = %v, %v", ids, err)
	}
	data, err := os.ReadFile(filepath.Join(mustRoot(t), "tools", ConvertTool, "runs", ids[0]+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if !containsAll(string(data), `"schema": "fieldgo/run@2"`, `"issues": 1`, `"output": "a_新表.xlsx"`) {
		t.Fatalf("run file = %s", data)
	}
}

func TestWorkspaceDefaultsToNewTab(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	ws, err := LoadWorkspace(ConvertTool)
	if err != nil {
		t.Fatal(err)
	}
	if ws.Tab != 1 {
		t.Fatalf("default tab = %d, want 1", ws.Tab)
	}
}

func TestMigrateIntoToolDirectory(t *testing.T) {
	root := useTempRoot(t)
	write := func(name, body string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("workspace.json", `{"schema":"fieldgo/workspace@2","active_project":"default","tab":0}`)
	write(filepath.Join("projects", "default.json"), `{"schema":"fieldgo/project@2","id":"default","name":"旧项目","tool":"table","inputs":["a.csv"]}`)
	write(filepath.Join("library", "rules", "mine.json"), `{"schema":"fieldgo/rules@2","name":"旧规则","rules":[{"id":"r1","target":"x"}]}`)
	write(filepath.Join("runs", "run-1.json"), `{"schema":"fieldgo/run@2","id":"run-1","project":"default","status":"ok"}`)

	if err := Migrate(); err != nil {
		t.Fatal(err)
	}
	ws, err := LoadWorkspace(ConvertTool)
	if err != nil || ws.Tab != 0 {
		t.Fatalf("workspace = %+v, %v", ws, err)
	}
	p, err := LoadProject(ConvertTool, DefaultProjectID)
	if err != nil || len(p.Inputs) != 1 || p.Inputs[0] != "a.csv" {
		t.Fatalf("project = %+v, %v", p, err)
	}
	if ids, err := ListRuns(ConvertTool); err != nil || len(ids) != 1 {
		t.Fatalf("runs = %v, %v", ids, err)
	}
	dir, err := RuleDir(ConvertTool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "mine.json")); err != nil {
		t.Fatalf("rule not moved: %v", err)
	}
}

func TestMigrateFlatLayout(t *testing.T) {
	root := useTempRoot(t)
	write := func(name, body string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("settings.json", `{"zoom":1.5,"appearance":"dark"}`)
	write("session.json", `{"sources":["a.csv","b.csv"],"tab":1,"merge":"rows","ruleId":"fullchain"}`)
	write(filepath.Join("rules", "my-rule.json"), `{"app":"fieldgo","version":1,"name":"我的规则","rules":[{"id":"r1","target":"x"}]}`)

	if err := Migrate(); err != nil {
		t.Fatal(err)
	}
	st, err := LoadSettings()
	if err != nil || st.Zoom != 1.5 || st.Appearance != "dark" {
		t.Fatalf("settings = %+v, %v", st, err)
	}
	ws, err := LoadWorkspace(ConvertTool)
	if err != nil || ws.Tab != 1 || ws.ActiveProject != DefaultProjectID {
		t.Fatalf("workspace = %+v, %v", ws, err)
	}
	p, err := LoadProject(ConvertTool, DefaultProjectID)
	if err != nil || len(p.Inputs) != 2 || p.Merge != "rows" || p.RuleSet != "fullchain" {
		t.Fatalf("project = %+v, %v", p, err)
	}
	if _, err := os.Stat(filepath.Join(root, "tools", ConvertTool, "rules", "my-rule.json")); err != nil {
		t.Fatalf("rule not moved: %v", err)
	}
	for _, old := range []string{"settings.json", "session.json"} {
		if _, err := os.Stat(filepath.Join(root, "legacy", old)); err != nil {
			t.Errorf("%s not archived: %v", old, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "rules")); !os.IsNotExist(err) {
		t.Errorf("old rules dir still present: %v", err)
	}
}

func mustRoot(t *testing.T) string {
	t.Helper()
	root, err := Root()
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
