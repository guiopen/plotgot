<script lang="ts">
	import {goto} from "$app/navigation"
	import {page} from "$app/state"
	import {backend} from "$lib/wailsjs/go/models"
	import {createChapter, deleteChapter, renameChapter} from "$lib/stores/chapters.svelte"
	import {stories} from "$lib/stores/stories.svelte"
	import ArrowLeftIcon from "phosphor-svelte/lib/ArrowLeftIcon"
	import PlusIcon from "phosphor-svelte/lib/PlusIcon"
	import NotePencilIcon from "phosphor-svelte/lib/NotePencilIcon"
	import TrashIcon from "phosphor-svelte/lib/TrashIcon"
	import ChapterModal from "./ChapterModal.svelte"
	import ConfirmationModal from "$lib/ui/ConfirmationModal.svelte"

	type ModalContext = {title: string; id: string | undefined}

	const storyID = (page.state as {storyID: string}).storyID
	let chapters = $state<backend.ChapterListItem[]>(stories.all[storyID].chapters)
	let modalContext = $state<ModalContext | null>(null)
	let deleteChapterID = $state<string | null>(null)

	function openModal(title = "", id: string | undefined = undefined) {
		modalContext = {title, id}
	}

	function openDeleteConfirmation(chapterID: string) {
		deleteChapterID = chapterID
	}

	async function handleModalConfirm(title: string) {
		const chapterID = modalContext?.id
		if (chapterID) {
			await renameChapter(storyID, chapterID, title)
			chapters = chapters.map(chapter =>
				chapter.id === chapterID ? new backend.ChapterListItem({id: chapterID, title}) : chapter,
			)
		} else {
			const newID = await createChapter(title, storyID)
			chapters = [...chapters, new backend.ChapterListItem({id: newID, title})]
		}
	}

	async function confirmDelete() {
		if (deleteChapterID) {
			await deleteChapter(storyID, deleteChapterID)
			chapters = chapters.filter(chapter => chapter.id !== deleteChapterID)
		}
		deleteChapterID = null
	}
</script>

<div class="main-container">
	<div class="list-container">
		<button
			class="back-button"
			onclick={() => goto("/")}
		>
			<ArrowLeftIcon
				class="back-icon"
				size={18}
				weight="bold"
			/>
		</button>
		<button
			class="add-chapter-button"
			onclick={() => openModal()}
		>
			<PlusIcon
				class="plus-icon"
				size={18}
				weight="bold"
			/>
		</button>
		{#each chapters as chapter (chapter.id)}
			<div
				class="chapter-item"
				role="button"
				tabindex="0"
				onclick={() => goto("/chapter-screen", {state: {storyID, chapterID: chapter.id}})}
				onkeydown={e => e.key === "Enter" && goto("/chapter-screen", {state: {storyID, chapterID: chapter.id}})}
			>
				<div class="chapter-title">{chapter.title}</div>
				<div class="chapter-actions">
					<button
						class="chapter-action-button"
						onclick={e => {
							e.stopPropagation()
							openModal(chapter.title, chapter.id)
						}}
					>
						<NotePencilIcon
							size={22}
							weight="regular"
						/>
					</button>
					<button
						class="chapter-action-button"
						onclick={e => {
							e.stopPropagation()
							openDeleteConfirmation(chapter.id)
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
		<ChapterModal
			initialTitle={modalContext.title}
			affirmativeLabel={modalContext.id ? "Rename" : "Create"}
			onConfirm={handleModalConfirm}
			onClose={() => (modalContext = null)}
		/>
	{/if}

	{#if deleteChapterID}
		<ConfirmationModal
			showModal={true}
			message="Are you sure you want to delete this chapter?"
			confirmLabel="Delete"
			onclose={() => (deleteChapterID = null)}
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

	.back-button {
		align-self: flex-start;
		background: var(--color-paper);
		border: 2px solid var(--color-ink);
		width: 25px;
		height: 25px;
		display: grid;
		place-content: center;
	}

	.back-button:hover {
		background-color: var(--color-ink);
		color: var(--color-paper);
	}

	.add-chapter-button {
		align-self: flex-end;
		background: var(--color-paper);
		border: 2px solid var(--color-ink);
		width: 25px;
		height: 25px;
		display: grid;
		place-content: center;
	}

	.add-chapter-button:hover {
		background-color: var(--color-ink);
		color: var(--color-paper);
	}

	.chapter-item {
		background-color: var(--color-paper);
		border: 2px solid var(--color-ink);
		height: 30px;
		color: var(--color-ink);
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 0 8px;
	}

	.chapter-item:hover {
		background-color: var(--color-ink);
		color: var(--color-paper);
	}

	.chapter-title {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.chapter-actions {
		display: flex;
		align-items: center;
		gap: 4px;
	}

	.chapter-action-button {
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
