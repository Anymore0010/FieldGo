// Package store owns FieldGo's on-disk layout. Every document is a versioned
// JSON file written atomically, so a crash never leaves half a settings file or
// project behind.
//
//	<data>/
//	  app.json                    global appearance and zoom
//	  tools/<tool>/workspace.json active project, tab and sample state
//	  tools/<tool>/projects/      one batch project per JSON file
//	  tools/<tool>/rules/         reusable rule sets for that tool
//	  tools/<tool>/runs/          batch run records for that tool
//	  legacy/                     archived files from older versions
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

const (
	SettingsSchema  = "fieldgo/settings@2"
	WorkspaceSchema = "fieldgo/workspace@2"
	ProjectSchema   = "fieldgo/project@2"
	RunSchema       = "fieldgo/run@2"

	DefaultProjectID = "default"
	ConvertTool      = "table-convert"
	StandQueryTool   = "stand-query"
)

// Root is the per-user application data directory. FIELDGO_DATA_DIR overrides
// it for tests and portable installs.
func Root() (string, error) {
	if dir := os.Getenv("FIELDGO_DATA_DIR"); dir != "" {
		return dir, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "FieldGo"), nil
}

// Settings is the app's appearance, zoom and active tool state.
type Settings struct {
	Schema     string  `json:"schema"`
	Zoom       float64 `json:"zoom"`
	Appearance string  `json:"appearance,omitempty"`
	Tool       string  `json:"tool,omitempty"`
}

// Workspace is the part of the UI restored on the next launch.
type Workspace struct {
	Schema        string `json:"schema"`
	ActiveProject string `json:"active_project"`
	Tab           int    `json:"tab"`
	Sample        string `json:"sample,omitempty"`
}

// Project is one batch job: its inputs, merge mode and the rule set it runs.
// Output settings are intentionally left to the run request so the same
// project can be exported to another folder without editing it.
type Project struct {
	Schema    string    `json:"schema"`
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Tool      string    `json:"tool"`
	Inputs    []string  `json:"inputs,omitempty"`
	Merge     string    `json:"merge,omitempty"` // append | rows
	RuleSet   string    `json:"rule_set,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RunItem is one output produced by a run. A merged export writes one item;
// a per-file batch writes one item per input.
type RunItem struct {
	Inputs []string `json:"inputs,omitempty"`
	Output string   `json:"output,omitempty"`
	Rows   int      `json:"rows,omitempty"`
	Issues int      `json:"issues,omitempty"`
	Error  string   `json:"error,omitempty"`
}

// Run is the audit record of one export. It keeps the inputs, outputs and
// per-item validation counts even when the app is closed.
type Run struct {
	Schema     string    `json:"schema"`
	ID         string    `json:"id"`
	Project    string    `json:"project"`
	Tool       string    `json:"tool"`
	Status     string    `json:"status"` // ok | partial | failed
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	Items      []RunItem `json:"items,omitempty"`
}

func appPath(root string) string       { return filepath.Join(root, "app.json") }
func toolsDir(root string) string      { return filepath.Join(root, "tools") }
func toolDir(root, tool string) string { return filepath.Join(toolsDir(root), tool) }
func workspacePath(root, tool string) string {
	return filepath.Join(toolDir(root, tool), "workspace.json")
}
func projectsDir(root, tool string) string { return filepath.Join(toolDir(root, tool), "projects") }
func projectPath(root, tool, id string) string {
	return filepath.Join(projectsDir(root, tool), id+".json")
}
func runsDir(root, tool string) string { return filepath.Join(toolDir(root, tool), "runs") }
func runPath(root, tool, id string) string {
	return filepath.Join(runsDir(root, tool), id+".json")
}
func rulesDir(root, tool string) string { return filepath.Join(toolDir(root, tool), "rules") }

// ToolDir is one tool's data directory under tools/.
func ToolDir(tool string) (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	if !validID(tool) {
		return "", fmt.Errorf("无效的工具标识")
	}
	return toolDir(root, tool), nil
}

// RuleDir is the reusable rule library of one tool.
func RuleDir(tool string) (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	if !validID(tool) {
		return "", fmt.Errorf("无效的工具标识")
	}
	return rulesDir(root, tool), nil
}

// RulePath resolves a library rule ID to its file in a tool's library.
func RulePath(tool, id string) (string, error) {
	if !validID(id) {
		return "", fmt.Errorf("无效的规则标识")
	}
	dir, err := RuleDir(tool)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, id+".json"), nil
}

// LoadSettings returns defaults when no settings file exists yet.
func LoadSettings() (Settings, error) {
	st := Settings{Schema: SettingsSchema, Zoom: 1, Appearance: "system"}
	root, err := Root()
	if err != nil {
		return st, err
	}
	data, err := os.ReadFile(appPath(root))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return st, nil
		}
		return st, err
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return Settings{Schema: SettingsSchema, Zoom: 1, Appearance: "system"}, err
	}
	if st.Zoom < 0.5 || st.Zoom > 2 {
		st.Zoom = 1
	}
	if st.Appearance != "light" && st.Appearance != "dark" {
		st.Appearance = "system"
	}
	st.Schema = SettingsSchema
	return st, nil
}

// SaveSettings writes app.json atomically.
func SaveSettings(st Settings) error {
	root, err := Root()
	if err != nil {
		return err
	}
	st.Schema = SettingsSchema
	return writeJSON(appPath(root), st)
}

// LoadWorkspace returns the default workspace when none is stored.
func LoadWorkspace(tool string) (Workspace, error) {
	ws := Workspace{Schema: WorkspaceSchema, ActiveProject: DefaultProjectID, Tab: 1}
	root, err := Root()
	if err != nil {
		return ws, err
	}
	data, err := os.ReadFile(workspacePath(root, tool))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ws, nil
		}
		return ws, err
	}
	if err := json.Unmarshal(data, &ws); err != nil {
		return Workspace{Schema: WorkspaceSchema, ActiveProject: DefaultProjectID, Tab: 1}, err
	}
	if ws.ActiveProject == "" {
		ws.ActiveProject = DefaultProjectID
	}
	if ws.Tab < 0 || ws.Tab > 1 {
		ws.Tab = 1
	}
	ws.Schema = WorkspaceSchema
	return ws, nil
}

// SaveWorkspace writes workspace.json atomically.
func SaveWorkspace(tool string, ws Workspace) error {
	root, err := Root()
	if err != nil {
		return err
	}
	ws.Schema = WorkspaceSchema
	if ws.ActiveProject == "" {
		ws.ActiveProject = DefaultProjectID
	}
	return writeJSON(workspacePath(root, tool), ws)
}

// LoadProject reads one project. A missing file is not an error: the app
// starts with an empty project.
func LoadProject(tool, id string) (Project, error) {
	root, err := Root()
	if err != nil {
		return Project{}, err
	}
	if id == "" {
		id = DefaultProjectID
	}
	if !validID(id) {
		return Project{}, fmt.Errorf("无效的项目标识")
	}
	p := Project{Schema: ProjectSchema, ID: id, Name: "未命名批次", Tool: tool}
	data, err := os.ReadFile(projectPath(root, tool, id))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return p, nil
		}
		return p, err
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return Project{Schema: ProjectSchema, ID: id}, err
	}
	if p.ID == "" {
		p.ID = id
	}
	p.Tool = tool
	p.Schema = ProjectSchema
	return p, nil
}

// SaveProject stamps the schema and timestamps, preserving created_at across
// saves.
func SaveProject(tool string, p Project) error {
	root, err := Root()
	if err != nil {
		return err
	}
	if p.ID == "" {
		p.ID = DefaultProjectID
	}
	if !validID(p.ID) {
		return fmt.Errorf("无效的项目标识")
	}
	p.Tool = tool
	if p.Name == "" {
		p.Name = "未命名批次"
	}
	if prior, err := LoadProject(tool, p.ID); err == nil && !prior.CreatedAt.IsZero() {
		p.CreatedAt = prior.CreatedAt
	}
	now := time.Now()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	p.Schema = ProjectSchema
	return writeJSON(projectPath(root, tool, p.ID), p)
}

var runSeq atomic.Uint64

// NewRunID returns a sortable, file-name-safe run ID.
func NewRunID() string {
	return fmt.Sprintf("run-%s-%d", time.Now().UTC().Format("20060102T150405.000000000"), runSeq.Add(1))
}

// SaveRun writes a run record under runs/.
func SaveRun(tool string, r Run) error {
	root, err := Root()
	if err != nil {
		return err
	}
	if r.ID == "" {
		r.ID = NewRunID()
	}
	if !validID(r.ID) {
		return fmt.Errorf("无效的运行标识")
	}
	if r.Project == "" {
		r.Project = DefaultProjectID
	}
	r.Schema = RunSchema
	return writeJSON(runPath(root, tool, r.ID), r)
}

// ListRuns returns run IDs, newest first.
func ListRuns(tool string) ([]string, error) {
	root, err := Root()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(runsDir(root, tool))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		ids = append(ids, strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())))
	}
	sort.Sort(sort.Reverse(sort.StringSlice(ids)))
	return ids, nil
}

func validID(id string) bool {
	if id == "" || filepath.Base(id) != id || strings.ContainsAny(id, `/\`) {
		return false
	}
	for _, r := range id {
		if r < ' ' || strings.ContainsRune(`:*?"<>|`, r) {
			return false
		}
	}
	return true
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("无法创建目录：%w", err)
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
