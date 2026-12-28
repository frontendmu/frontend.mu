<script setup lang="ts">
import { Form, Head, Link, usePage } from '@inertiajs/vue3'
import type { Data } from '~/types/data'
import { computed, ref, useTemplateRef } from 'vue'
import LoadingButton from '~/components/base/LoadingButton.vue'
import TurnstileWidget, { type TurnstileState } from '~/components/shared/TurnstileWidget.vue'

const page = usePage<Data.SharedProps>()
const errors = computed(() => page.props.errors as Record<string, string> | undefined)
const turnstile = useTemplateRef('turnstile')
const security = ref<TurnstileState>(page.props.turnstileSiteKey ? 'checking' : 'passed')
</script>

<template>
  <Head title="Forgot password" />
  <main class="min-h-[calc(100vh-5rem)] flex items-center justify-center p-4 md:p-8">
    <div class="w-full max-w-sm">
      <div
        class="bg-white dark:bg-verse-950 border border-gray-300 dark:border-verse-900 rounded-lg p-8"
      >
        <div class="mb-6">
          <h1 class="text-xl font-semibold tracking-tight text-gray-900 dark:text-gray-100">
            Forgot your password?
          </h1>
          <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
            Enter the email you signed up with and we'll send you a link to set a new password.
            This also works if you used to sign in on the old site.
          </p>
        </div>

        <div
          v-if="errors && Object.keys(errors).length"
          role="alert"
          class="mb-4 px-3 py-2 text-sm text-red-700 dark:text-red-400 bg-red-50 dark:bg-red-950/30 border border-red-300 dark:border-red-900 rounded-md"
        >
          {{ errors.form || errors.email || Object.values(errors)[0] }}
        </div>

        <Form
          v-slot="{ processing }"
          method="post"
          action="/forgot-password"
          class="space-y-4"
          @finish="turnstile?.reset()"
        >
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
              autocomplete="username"
              required
              class="w-full px-3 py-2 bg-white dark:bg-verse-900 border border-gray-300 dark:border-verse-800 rounded-md text-sm text-gray-900 dark:text-gray-100 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-verse-500/40 focus:border-verse-500 transition-colors"
              placeholder="you@example.com"
            />
          </div>

          <TurnstileWidget
            v-if="page.props.turnstileSiteKey"
            ref="turnstile"
            v-model:state="security"
            :site-key="page.props.turnstileSiteKey"
            action="forgot-password"
          />

          <LoadingButton
            type="submit"
            :loading="processing || security === 'checking'"
            :loading-label="processing ? 'Sending…' : 'Running a security check…'"
            :disabled="security === 'interactive' || security === 'failed'"
            class="w-full py-2.5 bg-verse-600 text-white text-sm font-medium rounded-md hover:bg-verse-700 transition-colors"
          >
            {{ security === 'interactive' ? 'Complete the security check above' : 'Email me a reset link' }}
          </LoadingButton>
        </Form>

        <p class="mt-6 text-center text-sm text-gray-500 dark:text-gray-400">
          Remembered it?
          <Link
            href="/login"
            class="text-verse-500 hover:text-verse-600 dark:text-verse-400 dark:hover:text-verse-300 ml-1 font-medium"
          >
            Sign in
          </Link>
        </p>
      </div>
    </div>
  </main>
</template>
