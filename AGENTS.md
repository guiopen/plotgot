This is Plotgot, an app designed for writers to create their stories. It uses Wails v2 and follows a backend-frontend architecture. The backend is written in Go and the frontend in TypeScript using Svelte 5 and SvelteKit.

- The frontend can interact with the OS through the Wails runtime available at `frontend/src/lib/wailsjs/runtime`.
- The frontend can interact with the backend using async functions available at `frontend/src/lib/wailsjs/go`.
- Backend data structures are exposed at `frontend/src/lib/wailsjs/go/models.ts`.
- The UI uses IBM Plex fonts (Mono, Sans, Serif) and a two-color palette (`--color-ink`, `--color-paper`). Available at `frontend/src/app.css`.
- Data is persisted to the user's filesystem. The frontend accesses data through "stores" available at `frontend/src/stores`.
