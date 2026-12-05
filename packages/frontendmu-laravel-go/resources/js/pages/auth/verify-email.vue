<script setup lang="ts">
import { Head } from '@inertiajs/vue3'

defineProps<{ email: string | null }>()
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

        <form method="POST" action="/email/verification-notification" class="mt-6">
          <input type="hidden" name="_token" :value="$page.props.auth.csrfToken" />
          <button
            type="submit"
            class="w-full py-2.5 bg-verse-600 text-white text-sm font-medium rounded-md hover:bg-verse-700 transition-colors"
          >
            Send a new link
          </button>
        </form>
      </div>
    </div>
  </main>
</template>
