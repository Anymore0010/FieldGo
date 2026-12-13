package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// settings is the small part of the app's preferences that lives in app data.
type settings struct {
	Zoom       float64 `json:"zoom"`
	Appearance string  `json:"appearance,omitempty"`
}

const (
	zoomMin = 50.0
	zoomMax = 200.0
)

// dataDir is the per-user application data directory. It is the same
// directory MyGo uses for PathUserData.
func dataDir() (string, error) {
	if dir := os.Getenv("FIELDGO_DATA_DIR"); dir != "" {
		return dir, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "FieldGo"), nil
}

func settingsPath() (string, error) {
	dir, err := dataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

func loadSettings() settings {
	st := settings{Zoom: 1, Appearance: "system"}
	path, err := settingsPath()
	if err != nil {
		return st
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return st
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return settings{Zoom: 1}
	}
	if st.Zoom < zoomMin/100 || st.Zoom > zoomMax/100 {
		st.Zoom = 1
	}
	if st.Appearance != "light" && st.Appearance != "dark" {
		st.Appearance = "system"
	}
	return st
}

func appearanceIndex(name string) int {
	switch name {
	case "light":
		return 1
	case "dark":
		return 2
	default:
		return 0
	}
}

func appearanceName(i int) string {
	switch i {
	case 1:
		return "light"
	case 2:
		return "dark"
	default:
		return "system"
	}
}

func saveSettings(zoomPercent float64, appearance string) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("无法创建应用数据目录：%w", err)
	}
	zoom := zoomPercent / 100
	if zoom < zoomMin/100 {
		zoom = zoomMin / 100
	}
	if zoom > zoomMax/100 {
		zoom = zoomMax / 100
	}
	if appearance != "light" && appearance != "dark" {
		appearance = "system"
	}
	data, err := json.MarshalIndent(settings{Zoom: zoom, Appearance: appearance}, "", "  ")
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

func monoStyleFont() string { return "Cascadia Mono" }

func osMkdirAll(dir string) error { return os.MkdirAll(dir, 0o755) }
