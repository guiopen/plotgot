<script lang="ts">
	import {history, historyKeymap, insertTab, standardKeymap} from "@codemirror/commands"
	import {drawSelection, EditorView, keymap} from "@codemirror/view"
	import {Compartment} from "@codemirror/state"
	import {onMount, onDestroy} from "svelte"
	import {syntaxHighlighting} from "@codemirror/language"
	import {searchKeymap} from "@codemirror/search"
	import clamp from "$lib/utils/clamp"
	import {highlightStyle, plotgotMarkdown} from "./markdownConfiguration"

	const MIN_FONT_SIZE = 12
	const MAX_FONT_SIZE = 48
	const FONT_SIZE_STEP = 4

	type ChapterEditorProps = {
		initialContent?: string
		onSave?: (content: string) => void
	}

	const {initialContent = "", onSave = () => {}}: ChapterEditorProps = $props()

	let fontSize = $state(20)

	// This is needed so codemirror can update cursor size and position when font size changes
	let fontSizeCompartment = new Compartment()

	let editorContainer: HTMLDivElement
	let editorView: EditorView
	let saveTimer: ReturnType<typeof setTimeout> | null = null
	let dirty = false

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
			doc: initialContent,
			parent: editorContainer,
			extensions: [
				syntaxHighlighting(highlightStyle),
				drawSelection(),
				history(),
				plotgotMarkdown,
				EditorView.lineWrapping,
				fontSizeCompartment.of(fontSizeTheme(fontSize)),
				EditorView.updateListener.of(update => {
					if (update.docChanged) {
						dirty = true
						if (saveTimer) clearTimeout(saveTimer)
						saveTimer = setTimeout(() => {
							onSave(update.state.doc.toString())
							dirty = false
							saveTimer = null
						}, 2000)
					}
				}),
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
		if (saveTimer) clearTimeout(saveTimer)
		if (dirty && editorView) onSave(editorView.state.doc.toString())
		if (editorView) editorView.destroy()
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

	.editorContainer :global(.cm-editor) {
		height: 100%;
		background-color: var(--color-paper);
	}

	.editorContainer :global(.cm-editor.cm-focused) {
		outline: none;
	}

	.editorContainer :global(.cm-editor .cm-selectionLayer .cm-selectionBackground) {
		background-color: var(--color-ink);
	}

	.editorContainer :global(.cm-editor .cm-content ::selection) {
		color: var(--color-paper);
	}

	.editorContainer :global(.cm-editor .cm-cursor) {
		border-left-width: 2px;
	}

	.editorContainer :global(.cm-editor .cm-content) {
		padding: 0px;
		padding-left: 1px; /* some left padding is needed so we dont partially hide the cursor at the start of a newline */
		margin-top: -0.25em; /* A negative top margin is needed to compensate the line-height > 1.0 */
	}

	.editorContainer :global(.cm-editor .cm-line) {
		font-family: "IBM Plex Mono";
		color: var(--color-ink);
		line-height: 1.5;
		padding: 0;
	}
</style>
