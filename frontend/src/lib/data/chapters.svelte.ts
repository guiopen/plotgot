import {ChapterService} from "../../../bindings/plotgot/backend/index"

export async function createChapter(title: string, storyID: string) {
	const chapterID = await ChapterService.CreateChapter(title, storyID)
	return chapterID
}

export async function deleteChapter(storyID: string, chapterID: string) {
	await ChapterService.DeleteChapter(storyID, chapterID)
}

export async function renameChapter(storyID: string, chapterID: string, newTitle: string) {
	await ChapterService.RenameChapter(storyID, chapterID, newTitle)
}

export async function loadChapter(storyID: string, chapterID: string) {
	return await ChapterService.LoadChapter(storyID, chapterID)
}

export async function saveChapter(storyID: string, chapterID: string, content: string) {
	await ChapterService.SaveChapter(storyID, chapterID, content)
}
