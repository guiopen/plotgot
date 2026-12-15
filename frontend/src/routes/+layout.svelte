<script lang="ts">
	import "@wailsio/runtime"
	import "modern-normalize/modern-normalize.css"
	import "../css/variables.css"
	import "../css/fonts.css"
	import "../css/base.css"
	import "../css/classes.css"
	import TitleBar from "#lib/ui/TitleBar.svelte"

	const {children} = $props()
</script>

<TitleBar />
<main>
	{@render children()}
</main>

<style>
	main {
		height: 100%;
		overflow: auto;
	}
</style>
