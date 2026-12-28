<script lang="ts">
interface TurnstileOptions {
  sitekey: string
  action: string
  theme: 'auto'
  callback: () => void
  'expired-callback': () => void
  'error-callback': () => void
  'before-interactive-callback': () => void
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

/** `interactive`: Cloudflare shows a checkbox and waits for the visitor. */
export type TurnstileState = 'checking' | 'interactive' | 'passed' | 'failed'

const CHECK_TIMEOUT_MS = 20_000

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
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

// Puts a Cloudflare Turnstile check inside the surrounding form. Cloudflare
// adds the cf-turnstile-response field the server verifies; `state` is
// 'passed' while that field holds a token.
const props = defineProps<{ siteKey: string; action: string }>()
const state = defineModel<TurnstileState>('state', { required: true })

const container = ref<HTMLDivElement | null>(null)
let widgetId: string | undefined

// A blocker can swallow the script or the challenge without any error. A
// check that still passes later replaces the failure.
watch(
  state,
  (value, _, onCleanup) => {
    if (value !== 'checking') return
    const timer = setTimeout(() => (state.value = 'failed'), CHECK_TIMEOUT_MS)
    onCleanup(() => clearTimeout(timer))
  },
  { immediate: true }
)

onMounted(async () => {
  try {
    const turnstile = await loadTurnstile()
    if (container.value) {
      widgetId = turnstile.render(container.value, {
        sitekey: props.siteKey,
        action: props.action,
        theme: 'auto',
        callback: () => (state.value = 'passed'),
        'expired-callback': () => (state.value = 'checking'),
        'error-callback': () => (state.value = 'failed'),
        'before-interactive-callback': () => (state.value = 'interactive'),
      })
    }
  } catch {
    state.value = 'failed'
  }
})

onBeforeUnmount(() => {
  if (widgetId) window.turnstile?.remove(widgetId)
  widgetId = undefined
})

/** Starts a new check: a token is good for one submission only. */
function reset() {
  if (!widgetId) return
  state.value = 'checking'
  window.turnstile?.reset(widgetId)
}

defineExpose({ reset })
</script>

<template>
  <div>
    <div ref="container" class="flex justify-center min-h-[65px]" />
    <p
      v-if="state === 'failed'"
      role="alert"
      class="text-sm text-red-600 dark:text-red-400 text-center"
    >
      The security check couldn't run. Disable any blocker for challenges.cloudflare.com and reload.
    </p>
  </div>
</template>
