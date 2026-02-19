package backend

import (
	"encoding/json"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"sync"

	"github.com/google/uuid"
)

const MetadataFileName = "metadata.json"

var metadataLocks [8]sync.Mutex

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

func loadStoryMetadata(id string) (*StoryMetadata, error) {
	if id == "" {
		return nil, errors.New("empty id")
	}

	metadataPath := filepath.Join(getStoriesPath(), id, MetadataFileName)
	data, err := os.ReadFile(metadataPath)
	if err != nil {
		return nil, err
	}

	var storyMeta StoryMetadata
	if err := json.Unmarshal(data, &storyMeta); err != nil {
		return nil, err
	}

	return &storyMeta, nil
}

func saveStoryMetadata(id string, storyMeta *StoryMetadata) error {
	if id == "" {
		return errors.New("empty id")
	}
	if storyMeta == nil {
		return errors.New("missing metadata")
	}

	updatedData, err := json.MarshalIndent(storyMeta, "", "\t")
	if err != nil {
		return err
	}

	metadataPath := filepath.Join(getStoriesPath(), id, MetadataFileName)
	if err = WriteFileAtomic(metadataPath, updatedData); err != nil {
		return err
	}

	return nil
}

func getMetadataMutex(id string) *sync.Mutex {
	hash := crc32.ChecksumIEEE([]byte(id))
	index := int(hash % uint32(len(metadataLocks)))
	return &metadataLocks[index]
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

	mutex := getMetadataMutex(id)
	mutex.Lock()
	defer mutex.Unlock()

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
		storyMeta, err := loadStoryMetadata(storyID)
		if err != nil {
			return nil, err
		}

		item := StoryListItem{
			ID:    storyID,
			Title: storyMeta.Title,
		}

		resultList = append(resultList, item)
	}

	return resultList, nil
}

func (a *App) UpdateStoryDetails(id string, title string, description string) error {
	mutex := getMetadataMutex(id)
	mutex.Lock()
	defer mutex.Unlock()

	storyMeta, err := loadStoryMetadata(id)
	if err != nil {
		return err
	}

	storyMeta.Title = title
	storyMeta.Description = description

	return saveStoryMetadata(id, storyMeta)
}
