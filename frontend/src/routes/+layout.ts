import {loadStories} from "#lib/data/stories.svelte.ts"
import {LogService} from "../../bindings/github.com/wailsapp/wails/v3/pkg/services/log/index"

export const prerender = true
export const ssr = false

export async function load() {
	await loadStories().catch(err => LogService.Error(String(err)))
}
