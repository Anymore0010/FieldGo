package standquery

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ConfigSchema is written into tools/stand-query/config.json.
const ConfigSchema = "fieldgo/standquery-config@1"

// Config is persisted under the tool's data directory. The API key lives only
// on the user's machine and is never shipped in the repository.
type Config struct {
	Schema         string `json:"schema"`
	BaseURL        string `json:"base_url"`
	Model          string `json:"model"`
	APIKey         string `json:"api_key,omitempty"`
	Concurrency    int    `json:"concurrency"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	ProtocolPath   string `json:"protocol_path,omitempty"`
	Language       string `json:"language"`
	IgnoreEntity   bool   `json:"ignore_entity,omitempty"`
	UIDColumn      string `json:"uid_column,omitempty"`
	TextColumn     string `json:"text_column,omitempty"`
	SystemColumn   string `json:"system_column,omitempty"`
	ServiceColumn  string `json:"service_column,omitempty"`
	IntentColumn   string `json:"intent_column,omitempty"`
	TypeColumn     string `json:"type_column,omitempty"`
	LangColumn     string `json:"lang_column,omitempty"`
}

// DefaultConfig returns the DeepSeek-compatible defaults. The user fills in
// the API key in the tool settings panel.
func DefaultConfig() Config {
	return Config{
		Schema:         ConfigSchema,
		BaseURL:        "https://api.deepseek.com/v1",
		Model:          "deepseek-flash",
		Concurrency:    4,
		TimeoutSeconds: 60,
		Language:       "de",
	}
}

// Normalize applies defaults and clamps ranges.
func (c *Config) Normalize() {
	def := DefaultConfig()
	c.Schema = ConfigSchema
	c.BaseURL = strings.TrimSpace(c.BaseURL)
	if c.BaseURL == "" {
		c.BaseURL = def.BaseURL
	}
	c.Model = strings.TrimSpace(c.Model)
	if c.Model == "" {
		c.Model = def.Model
	}
	if c.Concurrency < 1 {
		c.Concurrency = def.Concurrency
	}
	if c.Concurrency > 16 {
		c.Concurrency = 16
	}
	if c.TimeoutSeconds < 5 {
		c.TimeoutSeconds = def.TimeoutSeconds
	}
	if c.TimeoutSeconds > 600 {
		c.TimeoutSeconds = 600
	}
	c.ProtocolPath = strings.TrimSpace(c.ProtocolPath)
	c.UIDColumn = strings.TrimSpace(c.UIDColumn)
	c.TextColumn = strings.TrimSpace(c.TextColumn)
	c.SystemColumn = strings.TrimSpace(c.SystemColumn)
	c.ServiceColumn = strings.TrimSpace(c.ServiceColumn)
	c.IntentColumn = strings.TrimSpace(c.IntentColumn)
	c.TypeColumn = strings.TrimSpace(c.TypeColumn)
	c.LangColumn = strings.TrimSpace(c.LangColumn)
	c.Language = NormalizeLang(c.Language)
}

// ConfigPath is the tool config file location.
func ConfigPath(dir string) string { return filepath.Join(dir, "config.json") }

// LoadConfig reads config.json, returning defaults when it does not exist.
func LoadConfig(dir string) (Config, error) {
	cfg := DefaultConfig()
	data, err := os.ReadFile(ConfigPath(dir))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), fmt.Errorf("配置文件解析失败：%w", err)
	}
	cfg.Normalize()
	return cfg, nil
}

// SaveConfig writes config.json atomically.
func SaveConfig(dir string, cfg Config) error {
	cfg.Normalize()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	path := ConfigPath(dir)
	tmp, err := os.CreateTemp(dir, ".config.*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("无法写入配置：%w", err)
	}
	return nil
}
