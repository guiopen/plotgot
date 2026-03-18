<script lang="ts">
	import {stories, deleteStory} from "$lib/stores/stories.svelte"
	import {Plus, SquarePen, Trash2} from "@lucide/svelte"
	import StoryModal from "./StoryModal.svelte"
	import ConfirmationModal from "./ConfirmationModal.svelte"

	type ModalContext = {title: string; description: string; id: string | undefined}

	let modalContext = $state<ModalContext | null>(null)
	let deleteStoryID = $state<string | null>(null)

	function openModaCreation() {
		modalContext = {title: "", description: "", id: undefined}
	}

	function openModaEdit(storyID: string, title: string, description: string) {
		modalContext = {title, description, id: storyID}
	}

	function openDeleteConfirmation(storyID: string) {
		deleteStoryID = storyID
	}

	async function confirmDelete() {
		if (deleteStoryID) await deleteStory(deleteStoryID)
		deleteStoryID = null
	}
</script>

<div class="main-container">
	<div class="list-container">
		<button
			class="add-story-button"
			onclick={openModaCreation}
		>
			<Plus
				class="plus-icon"
				size={20}
				strokeWidth={1.5}
			/>
		</button>
		{#each Object.entries(stories.all) as [storyID, story] (storyID)}
			<div class="story-item">
				<div class="story-title">{story.title}</div>
				<div class="story-actions">
					<button
						class="story-action-button"
						onclick={() => openModaEdit(storyID, story.title, story.description)}
					>
						<SquarePen
							size={18}
							strokeWidth={1.5}
						/>
					</button>
					<button
						class="story-action-button"
						onclick={() => openDeleteConfirmation(storyID)}
					>
						<Trash2
							size={18}
							strokeWidth={1.5}
						/>
					</button>
				</div>
			</div>
		{/each}
	</div>

	{#if modalContext}
		<StoryModal
			initialTitle={modalContext.title}
			initialDescription={modalContext.description}
			storyID={modalContext.id}
			affirmativeLabel={modalContext.id ? "Update" : "Create"}
			onClose={() => (modalContext = null)}
		/>
	{/if}

	{#if deleteStoryID}
		<ConfirmationModal
			onClose={() => (deleteStoryID = null)}
			onConfirm={confirmDelete}
		/>
	{/if}
</div>

<style>
	.main-container {
		height: 100%;
		background-color: var(--color-paper);
	}

	.list-container {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding: 16px;
	}

	.add-story-button {
		align-self: flex-end;
		background: var(--color-paper);
		border: 2px solid var(--color-ink);
		width: 25px;
		height: 25px;
		display: grid;
		place-content: center;
	}

	.add-story-button:hover {
		background-color: var(--color-ink);
		color: var(--color-paper);
	}

	.story-item {
		background-color: var(--color-paper);
		border: 2px solid var(--color-ink);
		height: 30px;
		color: var(--color-ink);
		font-size: 18px;
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 0 8px;
	}

	.story-item:hover {
		background-color: var(--color-ink);
		color: var(--color-paper);
	}

	.story-title {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.story-actions {
		display: flex;
		align-items: center;
		gap: 4px;
	}

	.story-action-button {
		background: transparent;
		border: 0;
		color: inherit;
		display: grid;
		place-content: center;
		padding: 0;
		width: 24px;
		height: 24px;
	}
</style>