package backend

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"

	"github.com/google/uuid"
)

type ChapterService struct {
	logger *slog.Logger
}

func NewChapterService(logger *slog.Logger) *ChapterService {
	return &ChapterService{logger: logger}
}

type ChapterListItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func findChapterIndex(chapters []ChapterListItem, chapterID string) (int, error) {
	idx := slices.IndexFunc(chapters, func(chapter ChapterListItem) bool {
		return chapter.ID == chapterID
	})
	if idx == -1 {
		return -1, errChapterNotFound
	}
	return idx, nil
}

func (chapterService *ChapterService) CreateChapter(title string, storyID string) (chapterID string, err error) {
	if title == "" {
		return "", errEmptyTitle
	}
	if storyID == "" {
		return "", errEmptyStoryID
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

	// Delete the file if we face an error adding the chapter to the metadata
	defer func() {
		if err != nil {
			if removeErr := os.Remove(chapterPath); removeErr != nil {
				chapterService.logger.Error("CreateChapter cleanup failed", "chapter", chapterID, "error", err, "cleanupError", removeErr)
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

func (chapterService *ChapterService) DeleteChapter(storyID string, chapterID string) error {
	if storyID == "" {
		return errEmptyStoryID
	}
	if chapterID == "" {
		return errEmptyChapterID
	}

	// Scope metadata update to release mutex early
	err := func() error {
		mutex := getMetadataMutex(storyID)
		mutex.Lock()
		defer mutex.Unlock()

		storyMetadata, err := loadStoryMetadata(storyID)
		if err != nil {
			return err
		}

		idx, err := findChapterIndex(storyMetadata.Chapters, chapterID)
		if err != nil {
			return err
		}

		storyMetadata.Chapters = slices.Delete(storyMetadata.Chapters, idx, idx+1)
		return saveStoryMetadata(storyID, storyMetadata)
	}()
	if err != nil {
		return err
	}

	// Once the metadata is updated, the chapter is considered deleted from the app's perspective
	// We now attempt to delete the physical file, but we do not return an error if this fails

	storiesPath, err := getStoriesPath()
	if err != nil {
		chapterService.logger.Error("DeleteChapter cleanup skipped: failed to get stories path", "story", storyID, "chapter", chapterID, "error", err)
		return nil // Stop here to avoid joining paths with an empty string
	}

	chapterPath := filepath.Join(storiesPath, storyID, chapterID)
	if err := os.Remove(chapterPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		chapterService.logger.Error("DeleteChapter orphaned file: failed to delete physical file", "path", chapterPath, "error", err)
	}

	return nil
}

func (chapterService *ChapterService) RenameChapter(storyID string, chapterID string, newTitle string) error {
	if storyID == "" {
		return errEmptyStoryID
	}
	if chapterID == "" {
		return errEmptyChapterID
	}
	if newTitle == "" {
		return errEmptyTitle
	}

	mutex := getMetadataMutex(storyID)
	mutex.Lock()
	defer mutex.Unlock()

	storyMetadata, err := loadStoryMetadata(storyID)
	if err != nil {
		return err
	}

	idx, err := findChapterIndex(storyMetadata.Chapters, chapterID)
	if err != nil {
		return err
	}

	storyMetadata.Chapters[idx].Title = newTitle
	return saveStoryMetadata(storyID, storyMetadata)
}

func (chapterService *ChapterService) LoadChapter(storyID string, chapterID string) (string, error) {
	if storyID == "" {
		return "", errEmptyStoryID
	}
	if chapterID == "" {
		return "", errEmptyChapterID
	}

	storiesPath, err := getStoriesPath()
	if err != nil {
		return "", err
	}

	chapterPath := filepath.Join(storiesPath, storyID, chapterID)
	content, err := os.ReadFile(chapterPath)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func (chapterService *ChapterService) SaveChapter(storyID string, chapterID string, content string) error {
	if storyID == "" {
		return errEmptyStoryID
	}
	if chapterID == "" {
		return errEmptyChapterID
	}

	storyMetadata, err := loadStoryMetadata(storyID)
	if err != nil {
		return err
	}

	// Ensure the chapter exists
	_, err = findChapterIndex(storyMetadata.Chapters, chapterID)
	if err != nil {
		return err
	}

	storiesPath, err := getStoriesPath()
	if err != nil {
		return err
	}

	chapterPath := filepath.Join(storiesPath, storyID, chapterID)
	return writeFileAtomic(chapterPath, []byte(content))
}
