import {CreateStory, DeleteStory, LoadStories, UpdateStoryDetails} from "$lib/wailsjs/go/backend/App"
import {backend} from "$lib/wailsjs/go/models"

let _stories = $state<Record<string, backend.StoryMetadata>>({})

export const stories = {
	get all(): Readonly<Record<string, backend.StoryMetadata>> {
		return _stories
	},
}

export async function loadStories() {
	_stories = await LoadStories()
}

export async function createStory(title: string, description: string) {
	const storyID = await CreateStory(title, description)
	_stories[storyID] = new backend.StoryMetadata({
		title,
		description,
		chapters: [],
	})
}

export async function deleteStory(storyID: string) {
	await DeleteStory(storyID)
	delete _stories[storyID]
}

export async function updateStoryDetails(storyID: string, title: string, description: string) {
	await UpdateStoryDetails(storyID, title, description)
	_stories[storyID] = new backend.StoryMetadata({
		title,
		description,
		chapters: _stories[storyID].chapters,
	})
}
