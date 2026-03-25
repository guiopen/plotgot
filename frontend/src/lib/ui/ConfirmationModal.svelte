<script lang="ts">
	import BaseModal from "$lib/ui/base/BaseModal.svelte"
	import BaseButton from "$lib/ui/base/BaseButton.svelte"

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
			<BaseButton onclick={onclose}>Cancel</BaseButton>
			<BaseButton onclick={onconfirm}>{confirmLabel}</BaseButton>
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
</style>
