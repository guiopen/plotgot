<script lang="ts">
	import {goto} from "$app/navigation"
	import {stories, deleteStory} from "$lib/stores/stories.svelte"
	import PlusIcon from "phosphor-svelte/lib/PlusIcon"
	import NotePencilIcon from "phosphor-svelte/lib/NotePencilIcon"
	import TrashIcon from "phosphor-svelte/lib/TrashIcon"
	import StoryModal from "./StoryModal.svelte"
	import ConfirmationModal from "$lib/ui/ConfirmationModal.svelte"

	type ModalContext = {title: string; description: string; id: string | undefined}

	let modalContext = $state<ModalContext | null>(null)
	let deleteStoryID = $state<string | null>(null)

	function openModal(title = "", description = "", id: string | undefined = undefined) {
		modalContext = {title, description, id}
	}

	async function confirmDelete() {
		if (deleteStoryID) await deleteStory(deleteStoryID)
		deleteStoryID = null
	}

	function navigateToStory(storyID: string) {
		goto("/story-screen", {state: {storyID}})
	}
</script>

<div class="main-container">
	<div class="list-container">
		<button
			class="add-story-button"
			onclick={() => openModal()}
		>
			<PlusIcon
				class="plus-icon"
				size={18}
				weight="bold"
			/>
		</button>
		{#each Object.entries(stories.all) as [storyID, story] (storyID)}
			<div
				class="story-item"
				role="button"
				tabindex="0"
				onclick={() => navigateToStory(storyID)}
				onkeydown={e => e.key === "Enter" && navigateToStory(storyID)}
			>
				<div class="story-title">{story.title}</div>
				<div class="story-actions">
					<button
						class="story-action-button"
						onclick={e => {
							e.stopPropagation()
							openModal(story.title, story.description, storyID)
						}}
					>
						<NotePencilIcon
							size={22}
							weight="regular"
						/>
					</button>
					<button
						class="story-action-button"
						onclick={e => {
							e.stopPropagation()
							deleteStoryID = storyID
						}}
					>
						<TrashIcon
							size={22}
							weight="regular"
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
			showModal={true}
			message="Are you sure you want to delete this story?"
			confirmLabel="Delete"
			onclose={() => (deleteStoryID = null)}
			onconfirm={confirmDelete}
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
