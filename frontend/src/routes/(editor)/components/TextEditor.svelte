<script lang="ts">
	import {
		history,
		historyKeymap,
		insertTab,
		standardKeymap,
	} from "@codemirror/commands"
	import {drawSelection, EditorView, keymap} from "@codemirror/view"
	import {onMount, onDestroy} from "svelte"
	import {commonmarkLanguage} from "@codemirror/lang-markdown"
	import {defaultHighlightStyle, syntaxHighlighting} from "@codemirror/language"
	import {searchKeymap} from "@codemirror/search"

	let fontSize = $state(20)

	let editorContainer: HTMLDivElement
	let editorView: EditorView

	function increaseFontSize(): boolean {
		const maxFontSize = 36
		fontSize = Math.min(fontSize + 4, maxFontSize)
		return true
	}
	function decreaseFontSize(): boolean {
		const minFontSize = 12
		fontSize = Math.max(fontSize - 4, minFontSize)
		return true
	}

	onMount(() => {
		editorView = new EditorView({
			parent: editorContainer,
			doc: `*CodeMirror* Markdown \`mode\` **negrito**`,
			extensions: [
				syntaxHighlighting(defaultHighlightStyle),
				EditorView.lineWrapping,
				drawSelection(),
				history(),
				commonmarkLanguage,
				keymap.of([
					...standardKeymap,
					...historyKeymap,
					...searchKeymap,
					{key: "Tab", run: insertTab},
					{key: "Mod-=", run: increaseFontSize},
					{key: "Mod--", run: decreaseFontSize},
				]),
			],
		})
	})

	onDestroy(() => {
		if (editorView) {
			editorView.destroy()
		}
	})
</script>

<div
	class="editorContainer"
	style="--editor-font-size: {fontSize}px;"
	bind:this={editorContainer}
></div>

<style>
	.editorContainer {
		width: 100%;
		height: 100%;
		background-color: var(--main-background-color);
	}

	:global(.cm-editor) {
		width: 100%;
		height: 100%;
		background-color: var(--main-background-color);
	}

	:global(.cm-editor .cm-content) {
		font-family: "Courier Prime";
		font-size: var(--editor-font-size);
		color: var(--main-text-color);
	}
</style>
