<script setup lang="ts">
import { Form, Head, Link, usePage } from '@inertiajs/vue3'
import type { Data } from '~/types/data'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import LoadingButton from '~/components/base/LoadingButton.vue'
import Spinner from '~/components/base/Spinner.vue'

const page = usePage<Data.SharedProps>()
const errors = computed(() => page.props.errors as Record<string, string> | undefined)
const googleOauthEnabled = computed(() => page.props.auth.providers.google)

const nextParam = computed(() => {
  const query = page.url.split('?')[1]
  if (!query) return null
  const value = new URLSearchParams(query).get('next')
  return value && value.startsWith('/') && !value.startsWith('//') ? value : null
})
const googleHref = computed(() =>
  nextParam.value ? `/auth/google?next=${encodeURIComponent(nextParam.value)}` : '/auth/google'
)
const registerHref = computed(() =>
  nextParam.value ? `/register?next=${encodeURIComponent(nextParam.value)}` : '/register'
)

const openingGoogle = ref(false)

function onGoogleClick(event: MouseEvent) {
  // These open a new tab or window, and this page stays.
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return
  openingGoogle.value = true
}

// Back from Google can restore this page as it was left, still loading.
function onPageShow() {
  openingGoogle.value = false
}

onMounted(() => window.addEventListener('pageshow', onPageShow))
onUnmounted(() => window.removeEventListener('pageshow', onPageShow))
</script>

<template>
  <Head title="Login" />
  <main class="min-h-[calc(100vh-5rem)] flex items-center justify-center p-4 md:p-8">
    <div class="w-full max-w-sm">
      <div
        class="bg-white dark:bg-verse-950 border border-gray-300 dark:border-verse-900 rounded-lg p-8"
      >
        <div class="mb-6">
          <h1 class="text-xl font-semibold tracking-tight text-gray-900 dark:text-gray-100">
            Sign in
          </h1>
          <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">Continue to frontend.mu</p>
        </div>

        <div
          v-if="errors && Object.keys(errors).length"
          role="alert"
          class="mb-4 px-3 py-2 text-sm text-red-700 dark:text-red-400 bg-red-50 dark:bg-red-950/30 border border-red-300 dark:border-red-900 rounded-md"
        >
          {{ errors.login || Object.values(errors)[0] }}
        </div>

        <!-- Google Sign In -->
        <span class="sr-only" role="status">{{ openingGoogle ? 'Opening Google…' : '' }}</span>
        <a
          v-if="googleOauthEnabled"
          :href="googleHref"
          :aria-busy="openingGoogle || undefined"
          class="w-full flex items-center justify-center gap-2.5 px-4 py-2.5 bg-white dark:bg-verse-900 border border-gray-300 dark:border-verse-800 rounded-md text-sm font-medium text-gray-700 dark:text-gray-200 hover:bg-gray-50 dark:hover:bg-verse-800 transition-colors"
          @click="onGoogleClick"
        >
          <Spinner v-if="openingGoogle" />
          <svg v-else class="w-4 h-4" viewBox="0 0 24 24">
            <path
              fill="#4285F4"
              d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"
            />
            <path
              fill="#34A853"
              d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"
            />
            <path
              fill="#FBBC05"
              d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"
            />
            <path
              fill="#EA4335"
              d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"
            />
          </svg>
          {{ openingGoogle ? 'Opening Google…' : 'Continue with Google' }}
        </a>

        <div
          v-else
          class="w-full px-4 py-2.5 bg-gray-100 dark:bg-verse-900/60 border border-gray-200 dark:border-verse-800 rounded-md text-sm text-gray-500 dark:text-gray-400 text-center"
        >
          Google sign-in is currently unavailable.
        </div>

        <div class="relative my-5">
          <div class="absolute inset-0 flex items-center">
            <div class="w-full border-t border-gray-300 dark:border-verse-900"></div>
          </div>
          <div class="relative flex justify-center text-xs">
            <span class="px-2 bg-white dark:bg-verse-950 text-gray-500 dark:text-gray-300">or</span>
          </div>
        </div>

        <Form
          v-slot="{ processing }"
          method="post"
          action="/login"
          class="space-y-4"
          :reset-on-error="['password']"
        >
          <input v-if="nextParam" type="hidden" name="next" :value="nextParam" />

          <div>
            <label
              for="email"
              class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1"
            >
              Email
            </label>
            <input
              id="email"
              name="email"
              type="email"
              required
              class="w-full px-3 py-2 bg-white dark:bg-verse-900 border border-gray-300 dark:border-verse-800 rounded-md text-sm text-gray-900 dark:text-gray-100 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-verse-500/40 focus:border-verse-500 transition-colors"
              placeholder="you@example.com"
            />
          </div>

          <div>
            <div class="flex items-center justify-between mb-1">
              <label for="password" class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                Password
              </label>
              <Link
                v-if="$page.props.auth.providers.passwordReset"
                href="/forgot-password"
                class="text-sm text-verse-500 hover:text-verse-600 dark:text-verse-400 dark:hover:text-verse-300"
              >
                Forgot password?
              </Link>
            </div>
            <input
              id="password"
              name="password"
              type="password"
              required
              class="w-full px-3 py-2 bg-white dark:bg-verse-900 border border-gray-300 dark:border-verse-800 rounded-md text-sm text-gray-900 dark:text-gray-100 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-verse-500/40 focus:border-verse-500 transition-colors"
              placeholder="••••••••"
            />
          </div>

          <LoadingButton
            type="submit"
            :loading="processing"
            loading-label="Signing in…"
            class="w-full py-2.5 bg-verse-600 text-white text-sm font-medium rounded-md hover:bg-verse-700 transition-colors"
          >
            Sign in
          </LoadingButton>
        </Form>

        <p class="mt-6 text-center text-sm text-gray-500 dark:text-gray-400">
          Don't have an account?
          <Link
            :href="registerHref"
            class="text-verse-500 hover:text-verse-600 dark:text-verse-400 dark:hover:text-verse-300 ml-1 font-medium"
          >
            Create account
          </Link>
        </p>
      </div>
    </div>
  </main>
</template>
