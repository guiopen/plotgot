package backend

import (
	"os"
	"path/filepath"
)

func getSettingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, AppName, "settings.json"), nil
}

func (a *App) LoadSettings() (string, error) {
	path, err := getSettingsPath()
	if err != nil {
		return "", err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func (a *App) SaveSettings(data string) error {
	path, err := getSettingsPath()
	if err != nil {
		return err
	}

	return writeFileAtomic(path, []byte(data))
}
