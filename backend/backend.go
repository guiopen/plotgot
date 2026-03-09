package backend

import (
	"context"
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

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

// The context is saved so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// This is needed to make wails expose these types to the frontend
func (a *App) DummyExport(_ StoryMetadata) {}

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
