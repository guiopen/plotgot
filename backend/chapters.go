package backend

type ChapterListItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func (a *App) CreateChapter(title string) (string, error) {
	// TODO
	// this function shoud return the id of the created chapter
	// that way we can insert it into the list, as we already have the position and title
	return "", nil
}
