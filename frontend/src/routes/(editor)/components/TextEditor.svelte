<script lang="ts">
	import {
		history,
		historyKeymap,
		insertTab,
		standardKeymap,
	} from "@codemirror/commands"
	import {drawSelection, EditorView, keymap} from "@codemirror/view"
	import {Compartment} from "@codemirror/state"
	import {onMount, onDestroy} from "svelte"
	import {commonmarkLanguage} from "@codemirror/lang-markdown"
	import {defaultHighlightStyle, syntaxHighlighting} from "@codemirror/language"
	import {searchKeymap} from "@codemirror/search"
	import clamp from "$lib/utils/clamp"

	const MIN_FONT_SIZE = 12
	const MAX_FONT_SIZE = 36
	const FONT_SIZE_STEP = 4

	let fontSize = $state(20)

	// This is needed so codemirror can update the cursor when font size changes
	let fontSizeCompartment = new Compartment()

	let editorContainer: HTMLDivElement
	let editorView: EditorView

	function fontSizeTheme(size: number) {
		return EditorView.theme({
			".cm-content": {
				fontSize: `${size}px`,
			},
		})
	}

	function updateFontSize(newSize: number) {
		fontSize = clamp(newSize, MIN_FONT_SIZE, MAX_FONT_SIZE)
		if (editorView) {
			editorView.dispatch({
				effects: fontSizeCompartment.reconfigure(fontSizeTheme(fontSize)),
			})
		}
	}

	function increaseFontSize(): boolean {
		updateFontSize(fontSize + FONT_SIZE_STEP)
		return true
	}

	function decreaseFontSize(): boolean {
		updateFontSize(fontSize - FONT_SIZE_STEP)
		return true
	}

	onMount(() => {
		editorView = new EditorView({
			parent: editorContainer,
			extensions: [
				syntaxHighlighting(defaultHighlightStyle),
				drawSelection(),
				history(),
				commonmarkLanguage,
				EditorView.lineWrapping,
				fontSizeCompartment.of(fontSizeTheme(fontSize)),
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
		color: var(--main-text-color);
	}
</style>
