<script lang="ts">
	type ChapterModalProps = {
		initialTitle: string
		affirmativeLabel: string
		onClose: () => void
		onConfirm: (title: string) => Promise<void>
	}
	const {initialTitle, affirmativeLabel, onClose, onConfirm}: ChapterModalProps = $props()

	let title = $state(initialTitle)
	let saving = $state(false)

	async function handleConfirm() {
		saving = true
		try {
			await onConfirm(title)
			onClose()
		} finally {
			saving = false
		}
	}
</script>

<div class="overlay">
	<form
		class="modal"
		method="dialog"
	>
		<input
			class="field field-input"
			bind:value={title}
		/>
		<div class="actions">
			<button
				class="action-button"
				type="button"
				onclick={onClose}>Cancel</button
			>
			<button
				class="action-button action-button-primary"
				type="button"
				disabled={saving || title.trim() === "" || title === initialTitle}
				onclick={handleConfirm}
			>
				{affirmativeLabel}
			</button>
		</div>
	</form>
</div>

<style>
	.overlay {
		position: fixed;
		inset: 0;
		display: grid;
		place-items: center;
		background: rgb(var(--color-ink-raw) / 0.5);
		z-index: 1000;
	}

	.modal {
		background: var(--color-paper);
		border: 2px solid var(--color-ink);
		padding: 16px;
		display: grid;
		gap: 12px;
		width: min(90vw, 480px);
	}

	.field {
		box-sizing: border-box;
		width: 100%;
		border: 2px solid var(--color-ink);
		background: var(--color-paper);
		color: var(--color-ink);
		padding: 8px 10px;
		font: inherit;
	}

	.field:focus {
		outline: none;
		border-width: 3px;
	}

	.field-input {
		height: 40px;
		flex: 0 0 40px;
	}

	.actions {
		display: flex;
		justify-content: flex-end;
		gap: 8px;
	}

	.action-button {
		background: var(--color-paper);
		border: 2px solid var(--color-ink);
		color: var(--color-ink);
		height: 34px;
		padding: 0 14px;
		font: inherit;
	}

	.action-button:hover:not(:disabled) {
		background: var(--color-ink);
		color: var(--color-paper);
	}

	.action-button:disabled {
		opacity: 0.5;
	}
</style>
