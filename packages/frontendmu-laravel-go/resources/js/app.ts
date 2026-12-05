import './css/app.css'
import { createApp, h } from 'vue'
import type { DefineComponent } from 'vue'
import { createInertiaApp } from '@inertiajs/vue3'
import DefaultLayout from '~/layouts/DefaultLayout.vue'

createInertiaApp({
  progress: { color: '#3B82F6' },

  // Match seo.titleSuffix on the server, so a page's own <Head title=…> gets
  // the same suffix. Titles that already name the site are left alone.
  title: (title: string) => {
    const trimmed = title.trim()
    if (!trimmed) return 'coders.mu'
    if (/coders\.mu|frontend\.mu/i.test(trimmed)) return trimmed
    return `${trimmed} · coders.mu`
  },

  // Keep the head tags package seo renders (also sent in the `head` prop)
  // after hydration, and update them on client-side navigation.
  serverHead: true,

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
