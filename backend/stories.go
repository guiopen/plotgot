package backend

import (
	"encoding/json"
	"hash/crc32"
	"os"
	"path/filepath"
	"sync"

	"github.com/google/uuid"
)

const MetadataFileName = "metadata.json"

type StoryService struct{}

var metadataLocks [8]sync.Mutex

type StoryMetadata struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Chapters    []ChapterListItem `json:"chapters"`
}

func getStoriesPath() (string, error) {
	dataPath, err := getDataPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(dataPath, "stories"), nil
}

func loadStoryMetadata(storyID string) (*StoryMetadata, error) {
	if storyID == "" {
		return nil, errEmptyStoryID
	}

	storiesPath, err := getStoriesPath()
	if err != nil {
		return nil, err
	}
	metadataPath := filepath.Join(storiesPath, storyID, MetadataFileName)
	data, err := os.ReadFile(metadataPath)
	if err != nil {
		return nil, err
	}

	var storyMetadata StoryMetadata
	if err := json.Unmarshal(data, &storyMetadata); err != nil {
		return nil, err
	}

	return &storyMetadata, nil
}

func saveStoryMetadata(storyID string, storyMetadata *StoryMetadata) error {
	if storyID == "" {
		return errEmptyStoryID
	}
	if storyMetadata == nil {
		return errMissingMetadata
	}

	updatedData, err := json.MarshalIndent(storyMetadata, "", "\t")
	if err != nil {
		return err
	}

	storiesPath, err := getStoriesPath()
	if err != nil {
		return err
	}
	metadataPath := filepath.Join(storiesPath, storyID, MetadataFileName)
	if err = writeFileAtomic(metadataPath, updatedData); err != nil {
		return err
	}

	return nil
}

func getMetadataMutex(storyID string) *sync.Mutex {
	hash := crc32.ChecksumIEEE([]byte(storyID))
	index := int(hash % uint32(len(metadataLocks)))
	return &metadataLocks[index]
}

func (storyService *StoryService) CreateStory(title string, description string) (string, error) {
	if title == "" {
		return "", errEmptyTitle
	}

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
	storiesPath, err := getStoriesPath()
	if err != nil {
		return "", err
	}
	metadataPath := filepath.Join(storiesPath, storyID, MetadataFileName)

	if err := writeFileAtomic(metadataPath, data); err != nil {
		return "", err
	}

	return storyID, nil
}

func (storyService *StoryService) DeleteStory(storyID string) error {
	if storyID == "" {
		return errEmptyStoryID
	}

	mutex := getMetadataMutex(storyID)
	mutex.Lock()
	defer mutex.Unlock()

	storiesPath, err := getStoriesPath()
	if err != nil {
		return err
	}
	storyPath := filepath.Join(storiesPath, storyID)
	return os.RemoveAll(storyPath)
}

func (storyService *StoryService) LoadStories() (map[string]StoryMetadata, error) {
	storiesPath, err := getStoriesPath()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(storiesPath)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]StoryMetadata{}, nil
		}
		return nil, err
	}

	stories := make(map[string]StoryMetadata, len(entries))

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		storyID := entry.Name()
		storyMetadata, err := loadStoryMetadata(storyID)
		if err != nil {
			return nil, err
		}

		stories[storyID] = *storyMetadata
	}

	return stories, nil
}

func (storyService *StoryService) UpdateStoryDetails(storyID string, title string, description string) error {
	if storyID == "" {
		return errEmptyStoryID
	}
	if title == "" {
		return errEmptyTitle
	}

	mutex := getMetadataMutex(storyID)
	mutex.Lock()
	defer mutex.Unlock()

	storyMetadata, err := loadStoryMetadata(storyID)
	if err != nil {
		return err
	}

	storyMetadata.Title = title
	storyMetadata.Description = description

	return saveStoryMetadata(storyID, storyMetadata)
}
