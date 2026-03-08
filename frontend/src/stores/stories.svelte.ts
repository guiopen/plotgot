import {LoadStories} from "$lib/wailsjs/go/backend/App"
import type {backend} from "$lib/wailsjs/go/models"

let _stories = $state<backend.Story[]>([])

export const stories = {
	get list(): readonly backend.Story[] {
		return _stories
	},
}

export async function loadStories() {
	_stories = await LoadStories()
}
