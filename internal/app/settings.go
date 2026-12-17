package app

import (
	"fmt"
	"os"

	"github.com/Anymore0010/FieldGo/internal/store"
)

const (
	zoomMin = 50.0
	zoomMax = 200.0
)

// dataDir is the per-user application data directory. The store owns every
// path inside it.
func dataDir() (string, error) {
	return store.Root()
}

func loadSettings() store.Settings {
	st, err := store.LoadSettings()
	if err != nil {
		return store.Settings{Schema: store.SettingsSchema, Zoom: 1, Appearance: "system"}
	}
	if st.Zoom < zoomMin/100 || st.Zoom > zoomMax/100 {
		st.Zoom = 1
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

func saveSettings(zoomPercent float64, appearance, tool string) error {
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
	if tool != store.StandQueryTool && tool != store.ConvertTool {
		tool = store.ConvertTool
	}
	if err := store.SaveSettings(store.Settings{Zoom: zoom, Appearance: appearance, Tool: tool}); err != nil {
		return fmt.Errorf("无法保存设置：%w", err)
	}
	return nil
}

func monoStyleFont() string { return "Cascadia Mono" }

func osMkdirAll(dir string) error { return os.MkdirAll(dir, 0o755) }
