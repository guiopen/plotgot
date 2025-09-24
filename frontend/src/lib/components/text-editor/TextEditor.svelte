<script lang="ts">
	import {EditorView} from "@codemirror/view"
	import {onMount, onDestroy} from "svelte"

	let editorDiv: HTMLDivElement
	let view: EditorView

	onMount(() => {
		view = new EditorView({
			parent: editorDiv,
		})
	})

	onDestroy(() => {
		if (view) {
			view.destroy()
		}
	})
</script>

<div bind:this={editorDiv}></div>

<style>
	div {
		width: 100%;
		height: 100vh;
		display: flex;
		background: white;
	}
</style>
