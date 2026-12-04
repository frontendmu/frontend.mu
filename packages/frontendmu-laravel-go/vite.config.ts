import { fileURLToPath, URL } from 'node:url'
import tailwindcss from '@tailwindcss/vite'
import vue from '@vitejs/plugin-vue'
import laravel from 'laravel-vite-plugin'
import { defineConfig } from 'vite'

// resources/js is a symlink to ../frontendmu-adonis/inertia: both backends render
// the same Vue pages. preserveSymlinks keeps module ids (and manifest keys) under
// resources/js and resolves bare imports from this package's node_modules.
export default defineConfig({
  plugins: [
    laravel({ input: ['resources/js/app.ts'], refresh: false, detectTls: false }),
    vue(),
    tailwindcss(),
  ],
  resolve: {
    alias: { '~': fileURLToPath(new URL('./resources/js', import.meta.url)) },
    preserveSymlinks: true,
  },
  build: { target: 'esnext' },
  server: { host: 'localhost' },
})
