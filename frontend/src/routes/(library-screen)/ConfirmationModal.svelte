<script lang="ts">
	type ConfirmationModalProps = {
		onClose: () => void
		onConfirm: () => void
		title?: string
	}

	let {onClose, onConfirm, title}: ConfirmationModalProps = $props()

	function handleCancel() {
		onClose()
	}

	function handleConfirm() {
		onConfirm()
		onClose()
	}
</script>

<div class="overlay">
	<div class="modal">
		<div class="message">
			{title ?? "Are you sure you want to delete this story?"}
		</div>
		<div class="actions">
			<button
				class="action-button"
				type="button"
				onclick={handleCancel}
			>
				Cancel
			</button>
			<button
				class="action-button action-button-primary"
				type="button"
				onclick={handleConfirm}
			>
				Delete
			</button>
		</div>
	</div>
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
		gap: 16px;
		width: min(90vw, 420px);
	}

	.message {
		color: var(--color-ink);
		font: inherit;
		font-size: 18px;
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

	.action-button:hover {
		background: var(--color-ink);
		color: var(--color-paper);
	}
</style>