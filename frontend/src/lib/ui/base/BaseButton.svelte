<script lang="ts">
	import type {Snippet} from "svelte"
	import type {HTMLButtonAttributes} from "svelte/elements"

	type Props = {children: Snippet} & HTMLButtonAttributes

	const {children, ...rest}: Props = $props()
</script>

<button
	type="button"
	{...rest}
>
	{@render children()}
</button>

<style>
	button {
		background: var(--color-paper);
		color: var(--color-ink);
		border: var(--default-border);
		padding: 6px 12px;
		outline: none;
	}

	button:hover {
		background: var(--color-ink);
		color: var(--color-paper);
	}
</style>
