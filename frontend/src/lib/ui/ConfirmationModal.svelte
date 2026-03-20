<script lang="ts">
	import BaseModal from "./BaseModal.svelte"

	type ConfirmationModalProps = {
		onClose: () => void
		onConfirm: () => void
		message: string
	}

	let {onClose, onConfirm, message}: ConfirmationModalProps = $props()
</script>

<BaseModal
	showModal={true}
	onclose={onClose}
>
	<div class="modal">
		<div class="message">
			{message}
		</div>
		<div class="actions">
			<button
				class="action-button"
				type="button"
				onclick={onClose}
			>
				Cancel
			</button>
			<button
				class="action-button action-button-primary"
				type="button"
				onclick={() => {
					onConfirm()
					onClose()
				}}
			>
				Delete
			</button>
		</div>
	</div>
</BaseModal>

<style>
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

	.action-button:focus,
	.action-button:focus-visible {
		outline: none;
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
