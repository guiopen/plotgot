package backend

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

const MetadataFileName = "metadata.json"

type StoryListItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type StoryMetadata struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Chapters    []ChapterListItem `json:"chapters"`
}

func getStoriesPath() string {
	return filepath.Join(getDataPath(), "stories")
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
