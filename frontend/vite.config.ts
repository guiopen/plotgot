import adapter from "@sveltejs/adapter-static"
import {vitePreprocess} from "@sveltejs/vite-plugin-svelte"
import {sveltekit} from "@sveltejs/kit/vite"
import {defineConfig} from "vite"
import {sveltePhosphorOptimize} from "phosphor-svelte/vite"

export default defineConfig({
	plugins: [
		sveltekit({
			preprocess: vitePreprocess(),
			adapter: adapter({pages: "dist", assets: "dist"}),
		}),
		sveltePhosphorOptimize(),
	],
	server: {
		host: "127.0.0.1",
		port: Number(process.env.WAILS_VITE_PORT) || 9245,
		strictPort: true,
		fs: {
			allow: ["bindings"],
		},
	},
})
