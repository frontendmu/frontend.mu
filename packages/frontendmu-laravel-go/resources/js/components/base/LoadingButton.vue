<script setup lang="ts">
import Spinner from '~/components/base/Spinner.vue'

// A button that shows a spinner and `loadingLabel` while its action runs. The
// caller's classes give it its look. While loading it ignores clicks (and
// Enter in its form) but isn't `disabled`, which would drop keyboard focus.
defineOptions({ inheritAttrs: false })

const props = defineProps<{
  loadingLabel: string
  loading?: boolean
  disabled?: boolean
  /** Another button on the page already announces this action. */
  silent?: boolean
}>()

function blockWhileLoading(event: MouseEvent) {
  if (!props.loading) return
  event.preventDefault()
  event.stopImmediatePropagation()
}
</script>

<template>
  <!-- Before the button, so that space-y-* on a form adds no margin below it. -->
  <span v-if="!silent" class="sr-only" role="status">{{ loading ? loadingLabel : '' }}</span>
  <button
    type="button"
    class="inline-flex items-center justify-center gap-2 disabled:opacity-50 disabled:cursor-not-allowed aria-disabled:opacity-75 aria-disabled:cursor-wait"
    v-bind="$attrs"
    :disabled="disabled"
    :aria-disabled="loading || undefined"
    :aria-busy="loading || undefined"
    @click.capture="blockWhileLoading"
  >
    <template v-if="loading">
      <Spinner />
      {{ loadingLabel }}
    </template>
    <slot v-else />
  </button>
</template>
