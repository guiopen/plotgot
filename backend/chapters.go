package backend

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type ChapterListItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func (a *App) CreateChapter(title string, storyID string) (chapterID string, err error) {
	if title == "" {
		return "", errors.New("empty title")
	}
	if storyID == "" {
		return "", errors.New("empty story id")
	}

	storiesPath, err := getStoriesPath()
	if err != nil {
		return "", err
	}

	chapterID = "chapter-" + uuid.NewString() + ".md"
	chapterPath := filepath.Join(storiesPath, storyID, chapterID)

	if err = WriteFileAtomic(chapterPath, nil); err != nil {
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

	storyMeta, err := loadStoryMetadata(storyID)
	if err != nil {
		return "", err
	}

	chapter := ChapterListItem{
		ID:    chapterID,
		Title: title,
	}
	storyMeta.Chapters = append(storyMeta.Chapters, chapter)

	if err = saveStoryMetadata(storyID, storyMeta); err != nil {
		return "", err
	}

	return chapterID, nil
}
