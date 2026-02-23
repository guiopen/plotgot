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

func (a *App) LoadSettings() (string, error) {
	path := filepath.Join(getSettingsPath(), SettingsFileName)
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func (a *App) SaveSettings(data string) error {
	path := getSettingsPath()
	return writeFileAtomic(filepath.Join(path, SettingsFileName), []byte(data))
}
