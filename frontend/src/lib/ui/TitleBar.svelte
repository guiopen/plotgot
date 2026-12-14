<script lang="ts">
	import XIcon from "phosphor-svelte/lib/XIcon"
	import ArrowLeftIcon from "phosphor-svelte/lib/ArrowLeftIcon"
	import SquareIcon from "phosphor-svelte/lib/SquareIcon"
	import MinusIcon from "phosphor-svelte/lib/MinusIcon"
	import {Application, Window} from "@wailsio/runtime"
</script>

<div class="titlebar">
	<!-- <button class="grid-center">
		<ArrowLeftIcon size={24} />
	</button> -->
	<!-- svelte-ignore a11y_no_static_element_interactions
	as there is no fitting aria role-->
	<div
		class="draggable-area"
		style="--wails-draggable:drag"
		ondblclick={Window.ToggleMaximise}
	>
		<span class="window-title flex-center">Plotgot</span>
	</div>
	<button
		class="grid-center minimise"
		onclick={Window.Minimise}
	>
		<MinusIcon size={24} />
	</button>

	<button
		class="grid-center"
		onclick={Window.ToggleMaximise}
	>
		<!-- Smaller than the others, otherwise it looks too big -->
		<SquareIcon size={22} />
	</button>
	<button
		class="grid-center"
		onclick={Application.Quit}
	>
		<XIcon size={24} />
	</button>
</div>

<style>
	.titlebar {
		display: flex;
		z-index: 3;
		height: var(--titlebar-height);
		background-color: var(--color-paper);
		border-bottom: var(--default-border);
	}

	.draggable-area {
		flex-grow: 1;
	}

	.window-title {
		height: 100%;
		font-family: "IBM Plex Mono";
		font-size: 1.2rem;
		font-weight: bold;
		padding-bottom: 2px;
	}

	.minimise {
		padding-top: 14px;
	}

	button {
		height: 100%;
		border: none;
		aspect-ratio: 1;
	}
</style>
