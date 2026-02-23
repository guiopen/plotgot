package backend

import (
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/google/uuid"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type ChapterListItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func (a *App) CreateChapter(title string, storyID string) (chapterID string, err error) {
	if title == "" {
		return "", errors.New("Empty title")
	}
	if storyID == "" {
		return "", errors.New("Empty story ID")
	}

	var storiesPath string
	storiesPath, err = getStoriesPath()
	if err != nil {
		return "", err
	}

	chapterID = "chapter-" + uuid.NewString() + ".md"
	chapterPath := filepath.Join(storiesPath, storyID, chapterID)

	if err = writeFileAtomic(chapterPath, nil); err != nil {
		return "", err
	}

	// delete the file if we face an error adding the chapter to the metadata
	defer func() {
		if err != nil {
			if removeErr := os.Remove(chapterPath); removeErr != nil {
				wailsRuntime.LogErrorf(a.ctx, "CreateChapter cleanup failed | Chapter: %s | Original Error: %v | Cleanup Error: %v", chapterID, err, removeErr)
			}
		}
	}()

	mutex := getMetadataMutex(storyID)
	mutex.Lock()
	defer mutex.Unlock()

	storyMetadata, err := loadStoryMetadata(storyID)
	if err != nil {
		return "", err
	}

	chapter := ChapterListItem{
		ID:    chapterID,
		Title: title,
	}
	storyMetadata.Chapters = append(storyMetadata.Chapters, chapter)

	if err = saveStoryMetadata(storyID, storyMetadata); err != nil {
		return "", err
	}

	return chapterID, nil
}

func (a *App) DeleteChapter(storyID string, chapterID string) error {
	if storyID == "" {
		return errors.New("Empty story ID")
	}
	if chapterID == "" {
		return errors.New("Empty chapter ID")
	}

	mutex := getMetadataMutex(storyID)
	mutex.Lock()
	defer mutex.Unlock()

	storyMetadata, err := loadStoryMetadata(storyID)
	if err != nil {
		return err
	}

	idx := slices.IndexFunc(storyMetadata.Chapters, func(c ChapterListItem) bool {
		return c.ID == chapterID
	})
	if idx == -1 {
		return errors.New("Chapter not found")
	}
	storyMetadata.Chapters = slices.Delete(storyMetadata.Chapters, idx, idx+1)

	if err = saveStoryMetadata(storyID, storyMetadata); err != nil {
		return err
	}

	storiesPath, err := getStoriesPath()
	if err != nil {
		return err
	}
	chapterPath := filepath.Join(storiesPath, storyID, chapterID)
	err = os.Remove(chapterPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return nil
}
