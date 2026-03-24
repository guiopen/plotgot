<script lang="ts">
	import BaseModal from "./BaseModal.svelte"

	type ConfirmationModalProps = {
		showModal: boolean
		message: string
		confirmLabel: string
		onconfirm: () => void
		onclose: () => void
	}

	let {showModal, message, confirmLabel, onconfirm, onclose}: ConfirmationModalProps = $props()
</script>

<BaseModal
	{showModal}
	{onclose}
>
	<div class="main-container">
		<div class="message">
			{message}
		</div>
		<div class="buttons-container">
			<button onclick={onclose}> Cancel </button>
			<button onclick={onconfirm}> {confirmLabel} </button>
		</div>
	</div>
</BaseModal>

<style>
	.main-container {
		background: var(--color-paper);
		border: 2px solid var(--color-ink);
		padding: 16px;
		display: grid;
		gap: 16px;
		width: 90vw;
		max-width: 400px;
	}

	.buttons-container {
		display: flex;
		justify-content: flex-end;
		gap: 8px;
	}

	button {
		background: var(--color-paper);
		border: 2px solid var(--color-ink);
		color: var(--color-ink);
		padding: 6px 14px;
		outline: none;
	}
</style>
