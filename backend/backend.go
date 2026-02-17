package backend

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
)

const AppName = "Plotgot"

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
// The context is saved so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

func WriteFileAtomic(filename string, data []byte) error {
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

func getDataPath() string {
	switch runtime.GOOS {
	case "linux":
		// /home/<user>/.local/share/plotgot
		dir, _ := os.UserHomeDir()
		return filepath.Join(dir, ".local", "share", AppName)

	case "windows":
		// C:\Users\<user>\AppData\Local\plotgot
		dir, _ := os.UserCacheDir()
		return filepath.Join(dir, AppName)

	case "darwin":
		// /Users/<user>/Library/Application Support/plotgot
		dir, _ := os.UserConfigDir()
		return filepath.Join(dir, AppName)

	default:
		dir, _ := os.UserConfigDir()
		return filepath.Join(dir, AppName)
	}
}
