/// <reference path="../adonisrc.ts" />
/// <reference path="../app/middleware/inertia_middleware.ts" />

import './css/app.css'
import { createApp, h } from 'vue'
import type { DefineComponent } from 'vue'
import { createInertiaApp } from '@inertiajs/vue3'
import DefaultLayout from '~/layouts/DefaultLayout.vue'

createInertiaApp({
  progress: { color: '#3B82F6' },

  // Match the server-side TITLE_SUFFIX in app/utils/seo.ts so the title
  // stays consistent across the SSR HTML → hydration handoff. Pages that
  // already include the brand in their own <Head title=…> are checked
  // here to avoid double-suffixing.
  title: (title: string) => {
    const trimmed = title.trim()
    if (!trimmed) return 'coders.mu'
    if (/coders\.mu|frontend\.mu/i.test(trimmed)) return trimmed
    return `${trimmed} · coders.mu`
  },

  // Keep the head tags the Laravel Go backend renders (sent again in its `head`
  // prop) after hydration. Adonis sends no `head` prop, so it's a no-op there.
  serverHead: true,

  // Plain import.meta.glob lookup (no backend helper) so the Laravel Go app can
  // build this same entry.
  resolve: async (name: string) => {
    const pages = import.meta.glob<DefineComponent>('./pages/**/*.vue')
    const load = pages[`./pages/${name}.vue`]
    if (!load) throw new Error(`Page not found: ./pages/${name}.vue`)
    const page = await load()
    page.default.layout = page.default.layout || DefaultLayout
    return page
  },

  setup({ el, App, props, plugin }) {
    createApp({ render: () => h(App, props) })
      .use(plugin)
      .mount(el)
  },
})
