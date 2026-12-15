# Project Context: Plotgot

Plotgot is a desktop application designed for writers to create, manage, and write their stories. It follows a backend-frontend architecture utilizing Wails v3. The backend is written in Go, and the frontend is built with TypeScript using Svelte 5 and SvelteKit.

## Architecture & Integration Details

- **Wails OS Interaction:** The frontend interacts with the OS through the `@wailsio/runtime` package.
- **Backend API:** Go services are exposed to the frontend as asynchronous functions in the generated bindings at `frontend/bindings/plotgot/backend/` (`StoryService`, `ChapterService`, `SettingsService`).
- **Data Models:** Backend data structures are generated as TypeScript interfaces and available at `frontend/bindings/plotgot/backend/models.ts`.
- **State Management & Persistence:** Data is persisted to the user's filesystem. The frontend accesses and mutates this data through centralized `$state` objects and helper functions located at `frontend/src/lib/data/`.
- **UI & Styling:** The application uses a minimalistic two-color palette (`--color-ink` for text/foreground, `--color-paper` for backgrounds) and the IBM Plex font family (Mono, Sans, Serif). Global styles and variables are defined in their respective files at `frontend/src/css/`.

## Naming Conventions

- **Go Receivers:** Method receivers use the type name in lower camelCase (`storyService`, `chapterService`, `settingsService`), identical across all methods of the type.
- **Errors:** Error variables are always named `err`, in both Go and TypeScript.
- **Events:** Variables and parameters representing events are always named `event`, in both Go and TypeScript.
- **No Single-Letter Variables:** Variable names are never a single letter. The only exception is loop indices (`i`, `j`, `k`).

## Svelte 5 Guidelines

- **Reactivity Only When Necessary:** Standard JavaScript variables (`let`, `const`) and inline calculations are highly performant in Svelte and should be your default. Unlike React, you do not need to wrap everything in state. Reserve `$state`, `$derived`, and `$effect` for data that must trigger a UI update when it changes.
- **State Consolidation & Smart Props:** Avoid cluttering parent components with excessive `$state` variables just to orchestrate children or modals. Prioritize passing data via function parameters and component props rather than relying on shared `$state`.
- **Deep Reactivity & Direct Mutation:** Svelte 5's `$state` uses JavaScript Proxies, meaning plain objects and arrays are deeply reactive by default. You do not need to use spread operators to clone entire objects/arrays just to trigger a re-render. Instead, mutate the state directly at any depth.

## TypeScript Guidelines

- **Function Declarations:** Always use the `function` keyword for named functions. Avoid assigning arrow functions to variables for standard functions, though inline arrow functions are acceptable for callbacks.
- **Module Pattern over Classes:** Do not use ES6 `class` syntax for object orientation. If encapsulation or stateful objects are needed, use the Module Pattern (returning objects with methods that leverage closures). Reference `frontend/src/lib/data/stories.svelte.ts` for the standard implementation style.
- **Fail-Fast Principle ("Let it crash"):** Do not swallow errors or use excessive defensive programming. If the application encounters an inconsistent or unexpected state (e.g., trying to access a value that should absolutely exist but is `undefined`), it is better to propagate the error than masking it with `if` checks or optional chaining.

## CSS Guidelines

- **Vanilla CSS:** All component styling must be done using standard CSS inside Svelte's `<style>` tags. Rely heavily on the CSS variables defined in `frontend/src/css/variables.css`.
- **Scoped CSS & Direct Tag Styling:** Svelte's `<style>` tags are inherently scoped to the component. Take advantage of this by styling HTML elements directly when they are the only ones of their kind in the file.
- **Rule Consolidation & Minimal Selectors:** Keep CSS flat. Avoid generating separate pseudo-class selectors to override default browser behaviors if the property can simply be added to the base selector. Only create state-specific selectors when you explicitly need a visual change for that state.
- **No Useless CSS:** Do not define CSS classes or selectors in the `<style>` block that are absent from the markup. Conversely, do not apply `class` attributes to HTML elements if the class is not defined. Do not repeat properties already handled by global styles, and never write redundant declarations (e.g., adding `display: block` to a `div`).
- **Strict Declaration Order:** Declare CSS classes in the exact order they appear in the HTML markup. Place all direct HTML element selectors below the class definitions, also maintaining their respective top-down order from the markup.
