<script lang="ts">
interface TurnstileOptions {
  sitekey: string
  action: string
  theme: 'auto'
  callback: () => void
  'expired-callback': () => void
}

interface Turnstile {
  render(container: HTMLElement, options: TurnstileOptions): string
  reset(widgetId: string): void
  remove(widgetId: string): void
}

declare global {
  interface Window {
    turnstile?: Turnstile
  }
}

let script: Promise<Turnstile> | undefined

/** Loads Cloudflare's script once; pages render the widget explicitly, since Inertia visits don't reload it. */
function loadTurnstile(): Promise<Turnstile> {
  script ??= new Promise((resolve, reject) => {
    const tag = document.createElement('script')
    tag.src = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit'
    tag.async = true
    tag.onload = () => (window.turnstile ? resolve(window.turnstile) : reject(new Error('Turnstile did not load')))
    tag.onerror = () => {
      script = undefined
      reject(new Error('Turnstile did not load'))
    }
    document.head.appendChild(tag)
  })
  return script
}
</script>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

// Puts a Cloudflare Turnstile check inside the surrounding form. Cloudflare
// adds the cf-turnstile-response field the server verifies; `passed` is true
// while that field holds a token.
const props = defineProps<{ siteKey: string; action: string }>()
const passed = defineModel<boolean>('passed', { required: true })

const container = ref<HTMLDivElement | null>(null)
const failed = ref(false)
let widgetId: string | undefined

onMounted(async () => {
  try {
    const turnstile = await loadTurnstile()
    if (container.value) {
      widgetId = turnstile.render(container.value, {
        sitekey: props.siteKey,
        action: props.action,
        theme: 'auto',
        callback: () => (passed.value = true),
        'expired-callback': () => (passed.value = false),
      })
    }
  } catch {
    failed.value = true
  }
})

onBeforeUnmount(() => {
  if (widgetId) window.turnstile?.remove(widgetId)
  widgetId = undefined
})

/** Starts a new check: a token is good for one submission only. */
function reset() {
  if (!widgetId) return
  passed.value = false
  window.turnstile?.reset(widgetId)
}

defineExpose({ reset })
</script>

<template>
  <div>
    <div ref="container" class="flex justify-center min-h-[65px]" />
    <p v-if="failed" class="text-sm text-red-600 dark:text-red-400 text-center">
      The security check couldn't load. Disable any blocker for challenges.cloudflare.com and reload.
    </p>
  </div>
</template>
