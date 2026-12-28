<script setup lang="ts">
import { Form, Head, Link, usePage } from '@inertiajs/vue3'
import type { Data } from '~/types/data'
import { computed } from 'vue'
import LoadingButton from '~/components/base/LoadingButton.vue'

defineProps<{ token: string; email: string; expired: boolean }>()

const page = usePage<Data.SharedProps>()
const errors = computed(() => page.props.errors as Record<string, string> | undefined)
const inputClass =
  'w-full px-3 py-2 bg-white dark:bg-verse-900 border border-gray-300 dark:border-verse-800 rounded-md text-sm text-gray-900 dark:text-gray-100 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-verse-500/40 focus:border-verse-500 transition-colors'
</script>

<template>
  <Head title="Reset password" />
  <main class="min-h-[calc(100vh-5rem)] flex items-center justify-center p-4 md:p-8">
    <div class="w-full max-w-sm">
      <div
        class="bg-white dark:bg-verse-950 border border-gray-300 dark:border-verse-900 rounded-lg p-8"
      >
        <template v-if="expired">
          <h1 class="text-xl font-semibold tracking-tight text-gray-900 dark:text-gray-100">
            This link has expired
          </h1>
          <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
            Reset links work once, for an hour. Ask for a new one and use the latest email.
          </p>
          <Link
            href="/forgot-password"
            class="mt-6 block w-full py-2.5 bg-verse-600 text-white text-sm text-center font-medium rounded-md hover:bg-verse-700 transition-colors"
          >
            Send a new link
          </Link>
        </template>

        <template v-else>
          <div class="mb-6">
            <h1 class="text-xl font-semibold tracking-tight text-gray-900 dark:text-gray-100">
              Set a new password
            </h1>
            <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
              You'll be signed out on your other devices.
            </p>
          </div>

          <div
            v-if="errors && Object.keys(errors).length"
            role="alert"
            class="mb-4 px-3 py-2 text-sm text-red-700 dark:text-red-400 bg-red-50 dark:bg-red-950/30 border border-red-300 dark:border-red-900 rounded-md"
          >
            {{ errors.email || errors.password || Object.values(errors)[0] }}
          </div>

          <Form v-slot="{ processing }" method="post" action="/reset-password" class="space-y-4">
            <input type="hidden" name="token" :value="token" />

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
                readonly
                :value="email"
                :class="inputClass"
              />
            </div>

            <div>
              <label
                for="password"
                class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1"
              >
                New password
              </label>
              <input
                id="password"
                name="password"
                type="password"
                autocomplete="new-password"
                minlength="8"
                required
                :class="inputClass"
                placeholder="At least 8 characters"
              />
            </div>

            <div>
              <label
                for="password_confirmation"
                class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1"
              >
                Confirm new password
              </label>
              <input
                id="password_confirmation"
                name="password_confirmation"
                type="password"
                autocomplete="new-password"
                minlength="8"
                required
                :class="inputClass"
              />
            </div>

            <LoadingButton
              type="submit"
              :loading="processing"
              loading-label="Saving…"
              class="w-full py-2.5 bg-verse-600 text-white text-sm font-medium rounded-md hover:bg-verse-700 transition-colors"
            >
              Reset password
            </LoadingButton>
          </Form>
        </template>
      </div>
    </div>
  </main>
</template>
