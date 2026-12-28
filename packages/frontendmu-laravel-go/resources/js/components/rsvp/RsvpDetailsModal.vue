<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import type { Data } from '~/types/data'
import LoadingButton from '~/components/base/LoadingButton.vue'
import { MEAL_CHOICES, type ContactMethod, type Meal } from '~/constants'

export interface RsvpAnswers {
  meal: Meal
  contactMethod: ContactMethod
  phone: string | null
}

interface Props {
  open: boolean
  /** Saved answers to start from: the RSVP's meal, else the profile's. */
  defaults: Data.RsvpDetails | null
  submitLabel: string
  title: string
  loading?: boolean
  errors?: Record<string, string> | null
  error?: string | null
}

const props = defineProps<Props>()
const emit = defineEmits<{
  submit: [answers: RsvpAnswers]
  close: []
}>()

const dialog = ref<HTMLDialogElement | null>(null)
const meal = ref<Meal | null>(null)
const contactMethod = ref<ContactMethod | null>(null)
const phone = ref('')
const firstMeal = ref<HTMLInputElement[] | null>(null)
const phoneInput = ref<HTMLInputElement | null>(null)

const email = computed(() => props.defaults?.email ?? null)
const complete = computed(
  () => meal.value !== null && contactMethod.value !== null && (contactMethod.value === 'email' || phone.value.trim() !== '')
)

watch(
  () => props.open,
  async (isOpen) => {
    if (!isOpen) {
      dialog.value?.close()
      return
    }
    meal.value = props.defaults?.meal ?? null
    phone.value = props.defaults?.phone ?? ''
    contactMethod.value = props.defaults?.contactMethod ?? (email.value ? 'email' : 'phone')
    dialog.value?.showModal()
    await nextTick()
    firstMeal.value?.[0]?.focus()
  }
)

async function choosePhone() {
  contactMethod.value = 'phone'
  await nextTick()
  if (!phone.value) phoneInput.value?.focus()
}

function requestClose() {
  if (!props.loading) emit('close')
}

// Only a click that also began on the backdrop closes the dialog, not a text
// selection dragged past its edge.
let pressedBackdrop = false
function onPointerDown(event: PointerEvent) {
  pressedBackdrop = event.target === dialog.value
}
function onBackdropClick() {
  if (pressedBackdrop) requestClose()
}

// Browsers close a dialog on a second Escape, whatever the page says.
function onClosed() {
  if (!props.open) return
  if (props.loading) dialog.value?.showModal()
  else emit('close')
}

function onSubmit() {
  if (!complete.value || props.loading || !meal.value || !contactMethod.value) return
  emit('submit', {
    meal: meal.value,
    contactMethod: contactMethod.value,
    // Choosing email leaves the saved phone number as it was.
    phone: contactMethod.value === 'phone' ? phone.value.trim() : null,
  })
}

const optionClass = (selected: boolean) => [
  'flex items-center gap-2 px-3 py-3 rounded-xl border text-sm font-medium cursor-pointer transition-colors',
  'has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-verse-500/40',
  selected
    ? 'border-verse-500 bg-verse-50 text-verse-900 dark:bg-verse-900/60 dark:text-white'
    : 'border-gray-200 dark:border-verse-800 text-gray-700 dark:text-gray-300 hover:border-verse-300 dark:hover:border-verse-700',
]
</script>

<template>
  <!-- Native, so focus stays inside, returns on close, and Escape always works. -->
  <dialog
    ref="dialog"
    aria-labelledby="rsvp-details-title"
    aria-describedby="rsvp-details-desc"
    class="rsvp-dialog w-full max-w-full md:max-w-md max-h-dvh overflow-y-auto overscroll-contain bg-transparent mb-0! md:mb-auto!"
    @cancel.prevent="requestClose"
    @close="onClosed"
    @pointerdown="onPointerDown"
    @click.self="onBackdropClick"
  >
    <div
      class="bg-white dark:bg-verse-950 border border-gray-200 dark:border-verse-800 rounded-t-2xl md:rounded-2xl shadow-2xl"
      style="padding-bottom: env(safe-area-inset-bottom)"
    >
      <div class="px-5 pt-5 pb-4 md:p-6">
        <!-- Mobile drag handle -->
        <div
          aria-hidden="true"
          class="md:hidden mx-auto mb-3 h-1.5 w-10 rounded-full bg-gray-200 dark:bg-verse-800"
        />

        <h2 id="rsvp-details-title" class="text-lg font-semibold text-gray-900 dark:text-gray-100">
          {{ title }}
        </h2>
        <p id="rsvp-details-desc" class="mt-1 text-sm text-gray-500 dark:text-gray-400 leading-relaxed">
          Organizers check in with everyone a few days before the meetup, and the hosts order food from
          these numbers.
        </p>

        <form class="mt-5 space-y-5" @submit.prevent="onSubmit">
          <fieldset class="space-y-2">
            <legend class="text-xs font-medium text-gray-600 dark:text-gray-400 mb-2">Meal preference</legend>
            <div class="grid grid-cols-3 gap-2">
              <label
                v-for="choice in MEAL_CHOICES"
                :key="choice.value"
                :class="optionClass(meal === choice.value)"
                class="justify-center"
              >
                <input
                  ref="firstMeal"
                  v-model="meal"
                  type="radio"
                  name="meal"
                  :value="choice.value"
                  :disabled="loading"
                  required
                  class="sr-only"
                />
                {{ choice.label }}
              </label>
            </div>
            <p v-if="errors?.meal" role="alert" class="text-xs text-red-600 dark:text-red-400">
              {{ errors.meal }}
            </p>
          </fieldset>

          <fieldset class="space-y-2">
            <legend class="text-xs font-medium text-gray-600 dark:text-gray-400 mb-2">
              How should organizers reach you?
            </legend>
            <label
              :class="[optionClass(contactMethod === 'email'), !email && 'opacity-50 cursor-not-allowed']"
            >
              <input
                v-model="contactMethod"
                type="radio"
                name="contactMethod"
                value="email"
                :disabled="loading || !email"
                class="sr-only"
              />
              <span>Email</span>
              <span class="ml-auto truncate text-xs font-normal text-gray-500 dark:text-gray-400">
                {{ email ?? 'No email on your account' }}
              </span>
            </label>
            <label :class="optionClass(contactMethod === 'phone')">
              <input
                :checked="contactMethod === 'phone'"
                type="radio"
                name="contactMethod"
                value="phone"
                :disabled="loading"
                class="sr-only"
                @change="choosePhone"
              />
              <span>Phone / WhatsApp</span>
            </label>
            <div v-if="contactMethod === 'phone'" class="space-y-1.5 pt-1">
              <label for="rsvp-phone-input" class="sr-only">Phone number</label>
              <input
                id="rsvp-phone-input"
                ref="phoneInput"
                v-model="phone"
                type="tel"
                inputmode="tel"
                autocomplete="tel"
                required
                minlength="7"
                maxlength="20"
                pattern="\+?[0-9 \-\(\)]+"
                placeholder="+230 5 123 4567"
                :disabled="loading"
                class="w-full px-4 py-3 bg-white dark:bg-verse-900/60 border border-gray-200 dark:border-verse-800 rounded-xl text-base text-gray-900 dark:text-gray-100 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-verse-500/40 focus:border-verse-500 disabled:opacity-60 transition-colors"
              />
            </div>
            <p
              v-if="errors?.phone || errors?.contactMethod"
              role="alert"
              class="text-xs text-red-600 dark:text-red-400"
            >
              {{ errors?.phone || errors?.contactMethod }}
            </p>
          </fieldset>

          <p v-if="error" role="alert" class="text-xs text-red-600 dark:text-red-400">{{ error }}</p>
          <p v-else class="text-[11px] text-gray-400 dark:text-gray-500">
            Saved to your profile for your next RSVP. Only organizers see these details.
          </p>

          <div class="flex flex-col-reverse sm:flex-row sm:justify-end gap-2 pt-1">
            <button
              type="button"
              :disabled="loading"
              class="px-4 py-2.5 text-sm font-medium text-gray-700 dark:text-gray-200 bg-gray-100 dark:bg-verse-900 hover:bg-gray-200 dark:hover:bg-verse-800 rounded-xl transition-colors disabled:opacity-50"
              @click="$emit('close')"
            >
              Cancel
            </button>
            <LoadingButton
              type="submit"
              :loading="loading"
              loading-label="Saving…"
              :disabled="!complete"
              class="px-4 py-2.5 text-sm font-semibold text-white bg-verse-600 hover:bg-verse-700 rounded-xl transition-colors"
            >
              {{ submitLabel }}
            </LoadingButton>
          </div>
        </form>
      </div>
    </div>
  </dialog>
</template>

<style scoped>
.rsvp-dialog {
  opacity: 0;
  translate: 0 1rem;
  transition:
    opacity 0.15s,
    translate 0.2s ease-out,
    overlay 0.15s allow-discrete,
    display 0.15s allow-discrete;
}
.rsvp-dialog[open] {
  opacity: 1;
  translate: 0 0;
}
@starting-style {
  .rsvp-dialog[open] {
    opacity: 0;
    translate: 0 1rem;
  }
}
@media (prefers-reduced-motion: reduce) {
  .rsvp-dialog {
    transition: none;
  }
}
</style>
