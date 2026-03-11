import {LogError} from "$lib/wailsjs/runtime/runtime"
import {loadStories} from "$lib/stores/stories.svelte"

export const prerender = true
export const ssr = false

export async function load() {
	await loadStories().catch(e => LogError(e))
}
