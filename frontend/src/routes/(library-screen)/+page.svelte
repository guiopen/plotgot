<script lang="ts">
	import {stories} from "$lib/stores/stories.svelte"
</script>

<div class="list-container">
	{#each Object.entries(stories.all) as [storyID, story] (storyID)}
		<button class="story-item">{story.title}</button>
	{/each}
</div>

<style>
	.list-container {
		display: flex;
		height: 100%;
		background-color: var(--color-paper);
		flex-direction: column;
		justify-content: center;
		align-items: center;
	}

	.story-item {
		color: var(--color-ink);
	}
</style>
