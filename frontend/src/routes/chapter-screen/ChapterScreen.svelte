<script lang="ts">
	import {goto} from "$app/navigation"
	import {page} from "$app/state"
	import ArrowLeftIcon from "phosphor-svelte/lib/ArrowLeftIcon"
	import {loadChapter, saveChapter} from "$lib/stores/chapters.svelte"
	import ChapterEditor from "./chapter-editor/ChapterEditor.svelte"

	const {storyID, chapterID} = page.state as {storyID: string; chapterID: string}

	const contentPromise = loadChapter(storyID, chapterID)
</script>

<div class="main-container">
	<button
		class="back-button"
		onclick={() => goto("/story-screen", {state: {storyID}})}
	>
		<ArrowLeftIcon
			class="back-icon"
			size={18}
			weight="bold"
		/>
	</button>

	{#await contentPromise then content}
		<ChapterEditor
			initialContent={content}
			onSave={text => saveChapter(storyID, chapterID, text)}
		/>
	{/await}
</div>

<style>
	.main-container {
		height: 100%;
		background-color: var(--color-paper);
		display: flex;
		flex-direction: column;
	}

	.back-button {
		align-self: flex-start;
		background: var(--color-paper);
		border: 2px solid var(--color-ink);
		width: 25px;
		height: 25px;
		display: grid;
		place-content: center;
		margin: 16px 16px 0;
	}

	.back-button:hover {
		background-color: var(--color-ink);
		color: var(--color-paper);
	}
</style>
