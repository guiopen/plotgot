<script lang="ts">
	import BaseModal from "$lib/ui/base/BaseModal.svelte"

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
		<p class="message selectable">
			{message}
		</p>
		<div class="buttons-container">
			<button
				class="padding-6-12"
				type="button"
				onclick={onclose}
			>
				Cancel
			</button>
			<button
				class="padding-6-12"
				type="button"
				onclick={onconfirm}
			>
				{confirmLabel}
			</button>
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

	.message {
		margin: 0;
	}

	.buttons-container {
		display: flex;
		justify-content: flex-end;
		gap: 8px;
	}
</style>
