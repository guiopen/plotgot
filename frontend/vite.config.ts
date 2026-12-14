import {sveltekit} from "@sveltejs/kit/vite"
import {defineConfig} from "vite"
import {sveltePhosphorOptimize} from "phosphor-svelte/vite"

export default defineConfig({
	plugins: [sveltekit(), sveltePhosphorOptimize()],
	server: {
		host: "127.0.0.1",
		port: Number(process.env.WAILS_VITE_PORT) || 9245,
		strictPort: true,
		fs: {
			allow: ["bindings"],
		},
	},
})
