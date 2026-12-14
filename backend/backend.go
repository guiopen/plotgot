package backend

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

const AppName = "Plotgot"

var (
	errEmptyTitle      = errors.New("empty title")
	errEmptyStoryID    = errors.New("empty story ID")
	errEmptyChapterID  = errors.New("empty chapter ID")
	errChapterNotFound = errors.New("chapter not found")
	errMissingMetadata = errors.New("missing metadata")
)

func writeFileAtomic(filename string, data []byte) error {
	dir := filepath.Dir(filename)

	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	tempFile, err := os.CreateTemp(dir, filepath.Base(filename)+".*.tmp")
	if err != nil {
		return err
	}

	tempFilename := tempFile.Name()

	done := false
	defer func() {
		if !done {
			tempFile.Close()
			os.Remove(tempFilename)
		}
	}()

	if _, err := tempFile.Write(data); err != nil {
		return err
	}

	if err := tempFile.Sync(); err != nil {
		return err
	}

	if err := tempFile.Close(); err != nil {
		return err
	}

	if err := os.Rename(tempFilename, filename); err != nil {
		return err
	}

	done = true
	return nil
}

func getDataPath() (string, error) {
	var dir string
	var err error

	switch runtime.GOOS {
	case "linux":
		dir = os.Getenv("XDG_DATA_HOME")
		if dir == "" {
			dir, err = os.UserHomeDir()
			dir = filepath.Join(dir, ".local", "share")
		}

	case "windows":
		dir, err = os.UserCacheDir()

	default: // Primarily for macOS but also acting as a fallback
		dir, err = os.UserConfigDir()
	}

	if err != nil {
		return "", err
	}

	dataPath := filepath.Join(dir, AppName)
	return dataPath, nil
}
