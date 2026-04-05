<script lang="ts">
	import type {Snippet} from "svelte"

	type Props = {
		showModal: boolean
		children: Snippet
	}
	const {showModal, children}: Props = $props()
</script>

{#if showModal}
	<div class="backdrop flex-center">
		<dialog>
			{@render children()}
		</dialog>
	</div>
{/if}

<style>
	.backdrop {
		position: fixed;
		z-index: 2;
		inset: var(--titlebar-height) 0 0 0;
		background: var(--color-backdrop);
	}

	dialog {
		display: block;
		padding: 0;
		border: 0;
	}
</style>
