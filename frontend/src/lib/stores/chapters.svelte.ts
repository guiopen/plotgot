import {CreateChapter, DeleteChapter, LoadChapter, RenameChapter, SaveChapter} from "$lib/wailsjs/go/backend/App"

export async function createChapter(title: string, storyID: string) {
	const chapterID = await CreateChapter(title, storyID)
	return chapterID
}

export async function deleteChapter(storyID: string, chapterID: string) {
	await DeleteChapter(storyID, chapterID)
}

export async function renameChapter(storyID: string, chapterID: string, newTitle: string) {
	await RenameChapter(storyID, chapterID, newTitle)
}

export async function loadChapter(storyID: string, chapterID: string) {
	return await LoadChapter(storyID, chapterID)
}

export async function saveChapter(storyID: string, chapterID: string, content: string) {
	await SaveChapter(storyID, chapterID, content)
}
