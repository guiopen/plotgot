<script lang="ts">
	import {history, historyKeymap, insertTab, standardKeymap} from "@codemirror/commands"
	import {drawSelection, EditorView, keymap} from "@codemirror/view"
	import {Compartment} from "@codemirror/state"
	import {onMount, onDestroy} from "svelte"
	import {syntaxHighlighting} from "@codemirror/language"
	import {searchKeymap} from "@codemirror/search"
	import clamp from "$lib/utils/clamp"
	import {highlightStyle, plotgotMarkdown} from "$lib/markdown/markdownConfiguration"

	const MIN_FONT_SIZE = 12
	const MAX_FONT_SIZE = 48
	const FONT_SIZE_STEP = 4

	let fontSize = $state(20)

	// This is needed so codemirror can update cursor size and position when font size changes
	let fontSizeCompartment = new Compartment()

	let editorContainer: HTMLDivElement
	let editorView: EditorView

	function fontSizeTheme(size: number) {
		return EditorView.theme({
			".cm-line": {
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
				syntaxHighlighting(highlightStyle),
				drawSelection(),
				history(),
				plotgotMarkdown,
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
		height: 100%;
	}

	:global(.cm-editor) {
		height: 100%;
		background-color: var(--main-background-color);
	}

	:global(.cm-editor.cm-focused) {
		outline: none;
	}

	.editorContainer :global(.cm-editor .cm-selectionLayer .cm-selectionBackground) {
		background-color: var(--selection-color);
	}

	:global(.cm-editor .cm-cursor) {
		border-left-width: 2px;
	}

	:global(.cm-editor .cm-content) {
		padding: 0px;
		padding-left: 1px; /* some left padding is needed so we dont partially  hide the cursor at the start of a newline */
		margin-top: -0.25em; /* A negative top margin is needed to compensate the line-height > 1.0 */
	}

	:global(.cm-editor .cm-line) {
		font-family: "Plotfont";
		color: var(--main-text-color);
		line-height: 1.5;
		letter-spacing: -0.03em;
		padding: 0;
	}
</style>
