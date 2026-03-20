<script lang="ts">
	import type {Snippet} from "svelte"

	interface Props {
		showModal: boolean
		onclose: () => void
		children?: Snippet
	}
	const {showModal, onclose, children}: Props = $props()

	let dialog: HTMLDialogElement

	$effect(() => {
		showModal ? dialog.showModal() : dialog.close()
	})
</script>

<dialog
	bind:this={dialog}
	{onclose}
>
	{@render children?.()}
</dialog>

<style>
	dialog {
		padding: 0;
		border: 0;
	}

	dialog::backdrop {
		background: rgb(var(--color-ink-raw) / 0.5);
	}
</style>
