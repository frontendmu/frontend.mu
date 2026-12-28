<script setup lang="ts">
import { Form, Head } from '@inertiajs/vue3'
import { onUnmounted, ref } from 'vue'
import LoadingButton from '~/components/base/LoadingButton.vue'

defineProps<{ email: string | null }>()

// Well under the server's limit of 6 a minute, and long enough for the email
// to arrive.
const RESEND_WAIT_SECONDS = 30

const secondsLeft = ref(0)
const error = ref<string | null>(null)
let timer: ReturnType<typeof setInterval> | undefined

function startCountdown(seconds: number) {
  const end = Date.now() + seconds * 1000
  const tick = () => {
    secondsLeft.value = Math.max(0, Math.ceil((end - Date.now()) / 1000))
    if (secondsLeft.value === 0) {
      clearInterval(timer)
      error.value = null
    }
  }
  clearInterval(timer)
  timer = setInterval(tick, 1000)
  tick()
}

// The countdown is lost on a reload, so the server's limit can still be hit.
function onHttpException(response: { status: number; headers: Record<string, string> }) {
  if (response.status !== 429) return
  error.value = "You've asked for several links. Please wait before you ask for another."
  startCountdown(Number(response.headers['retry-after']) || 60)
  return false
}

onUnmounted(() => clearInterval(timer))
</script>

<template>
  <Head title="Verify your email" />
  <main class="min-h-[calc(100vh-5rem)] flex items-center justify-center p-4 md:p-8">
    <div class="w-full max-w-sm">
      <div
        class="bg-white dark:bg-verse-950 border border-gray-300 dark:border-verse-900 rounded-lg p-8"
      >
        <h1 class="text-xl font-semibold tracking-tight text-gray-900 dark:text-gray-100">
          Verify your email
        </h1>
        <p class="text-sm text-gray-500 dark:text-gray-400 mt-2">
          We sent a link to <strong class="text-gray-700 dark:text-gray-200">{{ email }}</strong>.
          Open it to confirm your address, then you can RSVP to meetups.
        </p>
        <p class="text-sm text-gray-500 dark:text-gray-400 mt-2">
          Nothing arrived? Check your spam folder, or ask for a new link. Links work for an hour.
        </p>

        <div
          v-if="error"
          role="alert"
          class="mt-6 px-3 py-2 text-sm text-red-700 dark:text-red-400 bg-red-50 dark:bg-red-950/30 border border-red-300 dark:border-red-900 rounded-md"
        >
          {{ error }}
        </div>

        <Form
          v-slot="{ processing }"
          method="post"
          action="/email/verification-notification"
          class="mt-6"
          @success="startCountdown(RESEND_WAIT_SECONDS)"
          @http-exception="onHttpException"
        >
          <LoadingButton
            type="submit"
            :loading="processing"
            loading-label="Sending…"
            :disabled="secondsLeft > 0"
            class="w-full py-2.5 bg-verse-600 text-white text-sm font-medium rounded-md hover:bg-verse-700 transition-colors"
          >
            {{ secondsLeft > 0 ? `Send another in ${secondsLeft}s` : 'Send a new link' }}
          </LoadingButton>
        </Form>
      </div>
    </div>
  </main>
</template>
