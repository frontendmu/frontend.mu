---
name: inertia-frontend
description: Builds Inertia v3, Vue 3, TypeScript, and Tailwind frontend pages and forms in this Laravel for Go application. Use when creating or editing files under resources/js/, resources/views/, or wiring Inertia responses and shared props. This app uses Vue, never React.
---

# Inertia Frontend (Vue 3 + TypeScript + Vite)

Consult `<docs>/inertia.md` (via `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`) for Laravel for Go's server-side Inertia integration (rendering, deferred props, flash data, error pages, head metadata, and testing). For client-side Inertia v3 APIs (`@inertiajs/vue3`, `<Link>`, `<Head>`, `useForm`, `router`, persistent layouts), you can also consult https://inertiajs.com/docs/v3. Its server-side examples are Laravel PHP, so always check the installed `<docs>/inertia.md` for the Go API.

## Layout

- `resources/js/app.ts`: the Inertia client entry point (`createInertiaApp` from `@inertiajs/vue3`, with `serverHead: true` so the head tags from package `seo` survive hydration).
- `resources/js/pages/`: single-file Vue components matching `inertia.Render("meetups/show", ...)` → `resources/js/pages/meetups/show.vue`. Back-office pages live under `pages/admin/`.
- `resources/js/layouts/`: `DefaultLayout.vue` wraps every page unless the page sets its own `layout`.
- `resources/js/components/`, `composables/`, `utils/`, `types/`, `constants/`: shared pieces. Keep a type used by one page in that page.
- `resources/js/css/app.css`: the Tailwind CSS v4 entry point.
- `resources/views/app.html`: the root HTML template; `{{.Head}}` prints the head tags.
- `bootstrap/app.go`: `inertia.Middleware` configuration and the shared props (`share`).

The `~` import alias points at `resources/js`.

## Backend-to-Frontend Conventions

- Render pages from `web` routes with `inertia.Render("section/page", inertia.Props{...})`. Prop names are camelCase, built by the DTOs in `transform/`.
- Pass only the props the page needs, and never secrets (mark secret model fields `json:"-"`).
- Shared props (auth user, flash, feature flags) come from `share` in `bootstrap/app.go`. Read them with `usePage().props`.
- Titles, descriptions, canonical links and social tags come from `seo.Set` on the server. Use Vue's `<Head>` only for what the server doesn't render.
- Return `web.Redirect(...)` after `POST`/`PUT`/`PATCH`/`DELETE` handlers. Validation errors redirect back with the errors on `form.errors`.

## Vue, Inertia v3 & Tailwind v4 Conventions

- Use `<script setup lang="ts">` and type every page's props with `defineProps<...>()` to match the Go payload.
- Use Inertia's `<Link>` (not `<a>`) for internal links.
- Submit forms with `useForm` from `@inertiajs/vue3` (it sends the XSRF token and exposes `errors` and `processing`).
- Configure Tailwind v4 in `resources/js/css/app.css` (`@import 'tailwindcss';`, `@theme`); there is no `tailwind.config.js`. Match the existing `dark:` variants.
- If frontend changes don't appear, or you hit a Vite manifest error, run `npm run build` (or keep `npm run dev` running).

## Verification Commands

```sh
npm run build   # production frontend build (Vite)
```
