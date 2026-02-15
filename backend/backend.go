package backend

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"github.com/google/uuid"
)

const (
	AppName          = "Plotgot"
	SettingsFileName = "settings.json"
	MetadataFileName = "metadata.json"
)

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

	tempFilename := filename + ".tmp"

	file, err := os.OpenFile(tempFilename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}

	defer func() {
		file.Close()
		os.Remove(tempFilename)
	}()

	if _, err := file.Write(data); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	if err := os.Rename(tempFilename, filename); err != nil {
		return err
	}

	return nil
}

func getSettingsPath() string {
	dir, _ := os.UserConfigDir()
	// Win: AppData/Roaming/plotgot
	// Mac: Library/Application Support/plotgot
	// Linux: ~/.config/plotgot
	return filepath.Join(dir, AppName)
}

func (a *App) GetSettings() string {
	path := filepath.Join(getSettingsPath(), SettingsFileName)
	content, _ := os.ReadFile(path)
	return string(content)
}

func (a *App) SaveSettings(data string) {
	path := getSettingsPath()
	_ = WriteFileAtomic(filepath.Join(path, SettingsFileName), []byte(data))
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

func getStoriesPath() string {
	return filepath.Join(getDataPath(), "stories")
}

type ChapterListItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type StoryListItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type StoryMetadata struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Chapters    []ChapterListItem `json:"chapters"`
}

func (a *App) CreateStory(title string, description string) (string, error) {
	metadata := StoryMetadata{
		Title:       title,
		Description: description,
		Chapters:    []ChapterListItem{},
	}

	data, err := json.MarshalIndent(metadata, "", "\t")
	if err != nil {
		return "", err
	}

	storyID := "story-" + uuid.NewString()
	metadataPath := filepath.Join(getStoriesPath(), storyID, MetadataFileName)

	if err := WriteFileAtomic(metadataPath, data); err != nil {
		return "", err
	}

	return storyID, nil
}

func (a *App) DeleteStory(id string) error {
	if id == "" {
		return errors.New("empty id")
	}

	storyPath := filepath.Join(getStoriesPath(), id)
	return os.RemoveAll(storyPath)
}

func (a *App) ListStories() ([]StoryListItem, error) {
	storiesPath := getStoriesPath()

	entries, err := os.ReadDir(storiesPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []StoryListItem{}, nil
		}
		return nil, err
	}

	resultList := make([]StoryListItem, 0, len(entries))

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		storyID := entry.Name()
		metadataPath := filepath.Join(storiesPath, storyID, MetadataFileName)

		// in the future we should treat this error someway
		// maybe using .bak files, maybe acumulatting and returning to the frontend
		data, err := os.ReadFile(metadataPath)
		if err != nil {
			continue
		}

		var partialStoryMeta struct {
			Title string `json:"title"`
		}
		// this too
		if err := json.Unmarshal(data, &partialStoryMeta); err != nil {
			continue
		}

		item := StoryListItem{
			ID:    storyID,
			Title: partialStoryMeta.Title,
		}

		resultList = append(resultList, item)
	}

	return resultList, nil
}

func (a *App) UpdateStoryDetails(id string, title *string, description *string) error {
	// TODO
	return nil
}

func (a *App) CreateChapter(title string) (string, error) {
	// TODO
	// this function shoud return the id of the created chapter
	// that way we can insert it into the list, as we already have the position and title
	return  "", nil
}
