<script lang="ts">
	import BaseModal from "$lib/ui/base/BaseModal.svelte"
	import TextButton from "$lib/ui/TextButton.svelte"

	type Props = {
		showModal: boolean
		message: string
		confirmLabel: string
		onconfirm: () => void
		onclose: () => void
	}
	const {showModal, message, confirmLabel, onconfirm, onclose}: Props = $props()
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
			<TextButton
				text="Cancel"
				onclick={onclose}
			/>
			<TextButton
				text={confirmLabel}
				onclick={onconfirm}
			/>
		</div>
	</div>
</BaseModal>

<style>
	.main-container {
		background: var(--color-paper);
		border: var(--default-border);
		display: grid;
		padding: 16px;
		gap: 16px;
		width: 90vw;
		max-width: 420px;
	}

	.buttons-container {
		display: flex;
		justify-content: flex-end;
		gap: 8px;
	}
</style>
