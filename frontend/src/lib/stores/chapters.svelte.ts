import {CreateChapter, DeleteChapter, LoadChapter, RenameChapter, SaveChapter} from "$lib/wailsjs/go/backend/App"
import {stories} from "./stories.svelte"
import {backend} from "$lib/wailsjs/go/models"

let _chapters = $state<backend.ChapterListItem[]>([])

export const chapters = {
	get all(): Readonly<backend.ChapterListItem[]> {
		return _chapters
	},
}

export async function loadChapters(storyID: string) {
	_chapters = stories.all[storyID].chapters
	return _chapters
}

export async function createChapter(title: string, storyID: string) {
	const chapterID = await CreateChapter(title, storyID)
	_chapters.push(new backend.ChapterListItem({id: chapterID, title}))
	return chapterID
}

export async function deleteChapter(storyID: string, chapterID: string) {
	await DeleteChapter(storyID, chapterID)
	const index = _chapters.findIndex(chapter => chapter.id === chapterID)
	if (index !== -1) {
		_chapters.splice(index, 1)
	}
}

export async function renameChapter(storyID: string, chapterID: string, newTitle: string) {
	await RenameChapter(storyID, chapterID, newTitle)
	const index = _chapters.findIndex(chapter => chapter.id === chapterID)
	if (index !== -1) {
		_chapters[index] = new backend.ChapterListItem({id: chapterID, title: newTitle})
	}
}

export async function loadChapter(storyID: string, chapterID: string) {
	return await LoadChapter(storyID, chapterID)
}

export async function saveChapter(storyID: string, chapterID: string, content: string) {
	await SaveChapter(storyID, chapterID, content)
}
