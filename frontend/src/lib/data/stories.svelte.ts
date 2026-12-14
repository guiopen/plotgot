import {StoryService, type StoryMetadata} from "../../../bindings/plotgot/backend/index"

let _stories = $state<Record<string, StoryMetadata>>({})

export const stories = {
	get all(): Readonly<Record<string, StoryMetadata>> {
		return _stories
	},
}

export async function loadStories() {
	_stories = ((await StoryService.LoadStories()) ?? {}) as Record<string, StoryMetadata>
}

export async function createStory(title: string, description: string) {
	const storyID = await StoryService.CreateStory(title, description)
	_stories[storyID] = {
		title,
		description,
		chapters: [],
	}
}

export async function deleteStory(storyID: string) {
	await StoryService.DeleteStory(storyID)
	delete _stories[storyID]
}

export async function updateStoryDetails(storyID: string, title: string, description: string) {
	await StoryService.UpdateStoryDetails(storyID, title, description)
	_stories[storyID] = {
		title,
		description,
		chapters: _stories[storyID].chapters,
	}
}
