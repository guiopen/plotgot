<script lang="ts">
	import type {HTMLButtonAttributes} from "svelte/elements"

	type Props = {text: string} & HTMLButtonAttributes
	const {text, ...rest}: Props = $props()
</script>

<button
	class="text-button"
	type="button"
	{...rest}
>
	{text}
</button>
