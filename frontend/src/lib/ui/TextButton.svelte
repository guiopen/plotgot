<script lang="ts">
	import type {HTMLButtonAttributes} from "svelte/elements"

	type Props = {text: string} & HTMLButtonAttributes
	const {text, ...rest}: Props = $props()
</script>

<button
	type="button"
	{...rest}
>
	{text}
</button>

<style>
	button {
		padding: 6px 12px;
	}
</style>
