import {loadStories} from "$lib/data/stories.svelte"

export const prerender = true
export const ssr = false

export async function load() {
	await loadStories().catch(e => console.error(e))
}
