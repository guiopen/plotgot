package backend

import (
	"os"
	"path/filepath"
)

const SettingsFileName = "settings.json"

func getSettingsPath() string {
	dir, _ := os.UserConfigDir()
	// Win: AppData/Roaming/plotgot
	// Mac: Library/Application Support/plotgot
	// Linux: ~/.config/plotgot
	return filepath.Join(dir, AppName)
}

func (a *App) LoadSettings() string {
	path := filepath.Join(getSettingsPath(), SettingsFileName)
	content, _ := os.ReadFile(path)
	return string(content)
}

func (a *App) SaveSettings(data string) {
	path := getSettingsPath()
	_ = WriteFileAtomic(filepath.Join(path, SettingsFileName), []byte(data))
}
