<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
import { Link, router, usePage } from '@inertiajs/vue3'
import type { Data } from '~/types/data'
import LayoutBackdrop from '~/components/layout/LayoutBackdrop.vue'
import SiteNavigation from '~/components/layout/Navigation.vue'
import SiteFooter from '~/components/layout/Footer.vue'

const page = usePage<Data.SharedProps>()
const flash = ref<{ success?: string; error?: string }>({})
const showFlash = ref(false)
let flashTimer: ReturnType<typeof setTimeout> | null = null

function dismiss() {
  showFlash.value = false
}

function show(message: { success?: string; error?: string } | undefined) {
  if (!message?.success && !message?.error) return
  flash.value = message
  showFlash.value = true
  if (flashTimer) clearTimeout(flashTimer)
  flashTimer = setTimeout(dismiss, 5000)
}

show(page.props.flash)

// Follow visits rather than the prop: Inertia keeps the same object when the
// server flashes the same message twice, as resending a link does.
const unreachable = { error: "Couldn't reach the server. Try again." }
const stopListening = [
  router.on('success', () => show(page.props.flash)),
  router.on('networkError', () => show(unreachable)),
  // While the app restarts, its proxy answers with an empty page, which Inertia
  // would open over this one.
  router.on('httpException', (event) => {
    if (![502, 503, 504].includes(event.detail.response.status)) return
    event.preventDefault()
    show(unreachable)
  }),
]
onUnmounted(() => stopListening.forEach((stop) => stop()))
</script>

<template>
  <LayoutBackdrop>
    <SiteNavigation />

    <!-- Below the fixed menu, over the page, until the member verifies. -->
    <div
      v-if="page.props.auth.user?.mustVerifyEmail && !page.url.startsWith('/email/verify')"
      class="absolute top-24 md:top-28 inset-x-0 z-40 flex justify-center px-4 pointer-events-none"
    >
      <div
        role="status"
        class="pointer-events-auto flex flex-wrap items-center justify-center gap-x-2 px-4 py-2 text-sm rounded-md shadow-sm border border-amber-300 dark:border-amber-900 bg-amber-50 dark:bg-amber-950 text-amber-800 dark:text-amber-300"
      >
        <span>Please verify your email address to RSVP to meetups.</span>
        <Link href="/email/verify" class="font-medium underline">Resend the link</Link>
      </div>
    </div>

    <!-- Flash notifications -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition-all duration-200 ease-out"
        enter-from-class="opacity-0 translate-y-2"
        enter-to-class="opacity-100 translate-y-0"
        leave-active-class="transition-all duration-150 ease-in"
        leave-from-class="opacity-100 translate-y-0"
        leave-to-class="opacity-0 translate-y-2"
      >
        <div
          v-if="showFlash && (flash.success || flash.error)"
          class="fixed bottom-6 left-1/2 -translate-x-1/2 z-[100]"
        >
          <div
            :role="flash.success ? 'status' : 'alert'"
            class="flex items-center gap-3 pl-4 pr-2 py-2.5 rounded-lg border text-sm shadow-sm"
            :class="
              flash.success
                ? 'bg-white dark:bg-gray-900 border-gray-200 dark:border-gray-800 text-gray-900 dark:text-gray-100'
                : 'bg-white dark:bg-gray-900 border-red-300 dark:border-red-900 text-gray-900 dark:text-gray-100'
            "
          >
            <!-- Icon -->
            <svg
              v-if="flash.success"
              class="w-4 h-4 shrink-0 text-green-600 dark:text-green-400"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M5 13l4 4L19 7"
              />
            </svg>
            <svg
              v-else
              class="w-4 h-4 shrink-0 text-red-600 dark:text-red-400"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
              />
            </svg>

            <span class="whitespace-nowrap">{{ flash.success || flash.error }}</span>

            <button
              @click="dismiss"
              class="ml-1 p-1 rounded text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 transition-colors"
              aria-label="Dismiss"
            >
              <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M6 18L18 6M6 6l12 12"
                />
              </svg>
            </button>
          </div>
        </div>
      </Transition>
    </Teleport>

    <slot />

    <SiteFooter />
  </LayoutBackdrop>
</template>
