<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import type { Data } from '~/types/data'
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
    if (!isOpen) return
    meal.value = props.defaults?.meal ?? null
    phone.value = props.defaults?.phone ?? ''
    contactMethod.value = props.defaults?.contactMethod ?? (email.value ? 'email' : 'phone')
    await nextTick()
    firstMeal.value?.[0]?.focus()
  }
)

async function choosePhone() {
  contactMethod.value = 'phone'
  await nextTick()
  if (!phone.value) phoneInput.value?.focus()
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && !props.loading) {
    event.preventDefault()
    emit('close')
  }
}

function onBackdropClick() {
  if (!props.loading) emit('close')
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
  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-150 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="open"
        class="fixed inset-0 z-[80] flex items-end md:items-center justify-center"
        @keydown="onKeydown"
      >
        <button
          type="button"
          class="absolute inset-0 w-full h-full bg-black/55 backdrop-blur-sm cursor-default"
          aria-label="Close dialog"
          @click="onBackdropClick"
        />

        <Transition
          enter-active-class="transition duration-200 ease-out"
          enter-from-class="translate-y-8 opacity-0 md:translate-y-4 md:scale-95"
          enter-to-class="translate-y-0 opacity-100 md:scale-100"
          leave-active-class="transition duration-150 ease-in"
          leave-from-class="translate-y-0 opacity-100 md:scale-100"
          leave-to-class="translate-y-8 opacity-0 md:translate-y-4 md:scale-95"
          appear
        >
          <div
            v-if="open"
            role="dialog"
            aria-modal="true"
            aria-labelledby="rsvp-details-title"
            aria-describedby="rsvp-details-desc"
            class="relative w-full md:max-w-md md:mx-4 bg-white dark:bg-verse-950 border border-gray-200 dark:border-verse-800 rounded-t-2xl md:rounded-2xl shadow-2xl"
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
                      pattern="^\+?[0-9 \-()]+$"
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
                  <button
                    type="submit"
                    :disabled="loading || !complete"
                    class="px-4 py-2.5 text-sm font-semibold text-white bg-verse-600 hover:bg-verse-700 rounded-xl transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    {{ loading ? 'Saving…' : submitLabel }}
                  </button>
                </div>
              </form>
            </div>
          </div>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>
