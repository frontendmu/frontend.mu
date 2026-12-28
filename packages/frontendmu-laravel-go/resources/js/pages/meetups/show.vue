<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { DateTime } from 'luxon'
import { Head, usePage, router } from '@inertiajs/vue3'
import { Link } from '@inertiajs/vue3'
import type { Data } from '~/types/data'
import LoadingButton from '~/components/base/LoadingButton.vue'
import SpeakerAvatar from '~/components/shared/SpeakerAvatar.vue'
import AddToCalendar from '~/components/event/AddToCalendar.vue'
import RsvpDetailsModal, { type RsvpAnswers } from '~/components/rsvp/RsvpDetailsModal.vue'
import RsvpTimelineChart from '~/components/admin/RsvpTimelineChart.vue'
import { sanitizeHtml } from '~/composables/use_sanitize'
import { useApi } from '~/composables/use_api'
import { mealLabel } from '~/constants'

interface Props {
  meetup: Data.Event.Variants['detail'] | null
  userRsvp: Data.Rsvp | null
  rsvpDetails: Data.RsvpDetails | null
  /** Whether the server takes RSVPs, and changes to them, now. */
  canRsvp: boolean
  rsvpCount: number
  canEdit: boolean
  attendees: Data.PublicAttendee[]
  rsvpedAtList: string[]
  timeline: {
    rsvpOpenAt: string | null
    rsvpCloseAt: string | null
    eventAt: string | null
  }
}

const props = defineProps<Props>()

const page = usePage<Data.SharedProps>()
const { apiFetch } = useApi()
const isAuthenticated = computed(() => page.props.auth?.isAuthenticated)
const featureFlags = computed(() => page.props.featureFlags)
const loginHref = computed(() => `/login?next=${encodeURIComponent(page.url)}`)

// RSVP state
// check: whether the email is verified by now. save: the dialog. Each lasts
// until the page shows the result, so no button flashes its old label.
const pendingRsvp = ref<'check' | 'save' | 'cancel' | null>(null)
const rsvpError = ref<string | null>(null)
const rsvpNeedsVerification = ref(false)
const rsvpSuccess = ref<string | null>(null)
const showMobileRsvp = ref(false)
const showDetailsModal = ref(false)
const editingDetails = ref(false)
const detailsErrors = ref<Record<string, string> | null>(null)
const detailsError = ref<string | null>(null)

// Check if user has an active RSVP
const hasRsvp = computed(() => !!props.userRsvp)

// The dialog starts from the RSVP's own meal when there is one, else the profile's.
const detailsDefaults = computed<Data.RsvpDetails | null>(() =>
  props.rsvpDetails ? { ...props.rsvpDetails, meal: props.userRsvp?.meal ?? props.rsvpDetails.meal } : null
)
// RSVPs made before the dialog existed have no meal, and the hosts need one.
const rsvpNeedsMeal = computed(() => hasRsvp.value && !props.userRsvp?.meal)
const contactSummary = computed(() => {
  const details = props.rsvpDetails
  if (details?.contactMethod === 'phone') return `WhatsApp ${details.phone}`
  if (details?.contactMethod === 'email') return details.email
  return null
})

// RSVPs close when the meetup's day starts, but members can still give up their seat that day.
const canCancel = computed(() => {
  if (!props.meetup || !hasRsvp.value) return false
  if (props.canRsvp) return true
  if (!props.meetup.acceptingRsvp) return false
  if (!featureFlags.value.rsvpPastEvents && isPast.value) return false
  if (props.meetup.rsvpClosingDate) {
    const closingDate = DateTime.fromISO(props.meetup.rsvpClosingDate)
    if (closingDate < DateTime.now()) return false
  }
  return true
})

// What the RSVP button does for this visitor, if anything.
const rsvpAction = computed<'login' | 'rsvp' | 'cancel' | null>(() => {
  if (hasRsvp.value) return canCancel.value ? 'cancel' : null
  if (!props.canRsvp) return null
  return isAuthenticated.value ? 'rsvp' : 'login'
})

// Whether the footer CTA leads with RSVP controls. Also decides the calendar link's variant:
// it shares the row as an icon button when RSVP is present, and takes the full width when not.
const showRsvpActions = computed(() => {
  if (!props.meetup) return false
  return (
    isUpcoming.value ||
    isToday.value ||
    (featureFlags.value.rsvpPastEvents && isPast.value && props.meetup.acceptingRsvp)
  )
})

// Check if event is full
const isFull = computed(() => {
  if (!props.meetup?.seatsAvailable) return false
  return props.rsvpCount >= props.meetup.seatsAvailable
})

// Capacity percentage
const capacityPercent = computed(() => {
  if (!props.meetup?.seatsAvailable) return 0
  return Math.min(100, Math.round((props.rsvpCount / props.meetup.seatsAvailable) * 100))
})

// Spots remaining
const spotsRemaining = computed(() => {
  if (!props.meetup?.seatsAvailable) return null
  return Math.max(0, props.meetup.seatsAvailable - props.rsvpCount)
})

// Canonical speakers, derived by the API from talk/other sessions only.
const allSpeakers = computed(() => props.meetup?.speakers ?? [])

const RELOAD_WAIT_MS = 4000

// Shows a change that is already saved, then gives the message for it. Gives up
// after a few seconds, so a slow connection doesn't keep the news from the
// member, and a late answer can't bring back an older state.
async function reloadFor(message: string) {
  let shown = false
  await new Promise<void>((resolve) => {
    let cancel = () => {}
    const timer = setTimeout(() => {
      cancel()
      resolve()
    }, RELOAD_WAIT_MS)
    router.reload({
      onCancelToken: (token) => {
        cancel = token.cancel
      },
      onSuccess: () => {
        shown = true
      },
      // The message below covers these.
      onNetworkError: () => false,
      onHttpException: () => false,
      onFinish: () => {
        clearTimeout(timer)
        resolve()
      },
    })
  })
  return shown ? message : `${message} Refresh the page to see it.`
}

// RSVP handlers
function openDetails(editing: boolean) {
  if (!props.meetup || pendingRsvp.value) return
  editingDetails.value = editing
  detailsErrors.value = null
  detailsError.value = null
  showDetailsModal.value = true
}

function handleRsvp() {
  if (pendingRsvp.value) return
  if (!page.props.auth.user?.mustVerifyEmail) {
    openDetails(false)
    return
  }
  // They may have opened the emailed link in another tab, so ask again first.
  pendingRsvp.value = 'check'
  router.reload({
    only: ['auth'],
    onFinish: () => {
      pendingRsvp.value = null
      // Signed out meanwhile: the button now says "Login to RSVP".
      if (!page.props.auth.user) return
      if (page.props.auth.user.mustVerifyEmail) {
        // The sidebar says so, with a link to resend.
        rsvpNeedsVerification.value = true
        rsvpError.value = 'Please verify your email address before you RSVP. Check your inbox for the link.'
      } else {
        rsvpNeedsVerification.value = false
        rsvpError.value = null
        openDetails(false)
      }
    },
  })
}

async function submitDetails(answers: RsvpAnswers) {
  if (!props.meetup) return

  pendingRsvp.value = 'save'
  rsvpError.value = null
  rsvpNeedsVerification.value = false
  rsvpSuccess.value = null
  detailsErrors.value = null
  detailsError.value = null

  try {
    const { ok, data, response } = await apiFetch<{
      message: string
      code?: string
      errors?: Record<string, string[]>
    }>(`/api/events/${props.meetup.id}/rsvp`, {
      method: editingDetails.value ? 'PATCH' : 'POST',
      body: JSON.stringify(answers),
    })

    if (ok) {
      rsvpSuccess.value = await reloadFor(data.message)
      showDetailsModal.value = false
      return
    }

    if (response.status === 422 && data.errors) {
      detailsErrors.value = Object.fromEntries(
        Object.entries(data.errors).map(([field, messages]) => [field, messages[0]])
      )
      return
    }

    if (data.code === 'EMAIL_UNVERIFIED') {
      // The message and its link sit in the sidebar, behind the dialog.
      rsvpNeedsVerification.value = true
      rsvpError.value = data.message
      showDetailsModal.value = false
      return
    }

    if (response.status === 409) {
      // They RSVP'd in another tab: show that RSVP, whose details they can edit.
      rsvpError.value = await reloadFor(data.message)
      showDetailsModal.value = false
      return
    }

    detailsError.value = data.message || 'Something went wrong. Please try again.'
  } catch (error) {
    detailsError.value = 'An error occurred. Please try again.'
  } finally {
    pendingRsvp.value = null
  }
}

function onDetailsClose() {
  if (pendingRsvp.value) return
  showDetailsModal.value = false
}

async function handleCancelRsvp() {
  if (!props.meetup || pendingRsvp.value) return

  pendingRsvp.value = 'cancel'
  rsvpError.value = null
  rsvpSuccess.value = null

  try {
    const { ok, data } = await apiFetch<{ message: string }>(
      `/api/events/${props.meetup.id}/rsvp`,
      {
        method: 'DELETE',
      }
    )

    if (ok) {
      rsvpSuccess.value = await reloadFor(data.message)
    } else {
      rsvpError.value = data.message || 'Failed to cancel RSVP'
    }
  } catch (error) {
    rsvpError.value = 'An error occurred. Please try again.'
  } finally {
    pendingRsvp.value = null
  }
}

// Share event via Web Share API (used by the mobile RSVP bar share button)
async function shareEvent() {
  if (!props.meetup) return
  const shareData = {
    title: props.meetup.title,
    text: `Check out ${props.meetup.title} by front-end.mu`,
    url: window.location.href,
  }
  if (navigator.share) {
    await navigator.share(shareData)
  } else {
    await navigator.clipboard.writeText(window.location.href)
    rsvpSuccess.value = 'Link copied to clipboard'
    setTimeout(() => (rsvpSuccess.value = null), 2000)
  }
}

function shareText() {
  return props.meetup ? `${props.meetup.title} — Coders.mu` : 'Coders.mu meetup'
}

function shareToTwitter() {
  const url = encodeURIComponent(window.location.href)
  const text = encodeURIComponent(shareText())
  window.open(`https://x.com/intent/tweet?url=${url}&text=${text}`, '_blank', 'noopener')
}

function shareToLinkedIn() {
  const url = encodeURIComponent(window.location.href)
  window.open(
    `https://www.linkedin.com/sharing/share-offsite/?url=${url}`,
    '_blank',
    'noopener'
  )
}

async function copyEventLink() {
  await navigator.clipboard.writeText(window.location.href)
  rsvpSuccess.value = 'Link copied to clipboard'
  setTimeout(() => (rsvpSuccess.value = null), 2000)
}

const eventDate = computed(() => {
  if (!props.meetup?.date) return null
  return DateTime.fromISO(props.meetup.date)
})

const isUpcoming = computed(() => (eventDate.value ? eventDate.value > DateTime.now() : false))

const isToday = computed(() =>
  eventDate.value ? eventDate.value.hasSame(DateTime.now(), 'day') : false
)

const isPast = computed(() =>
  eventDate.value ? eventDate.value < DateTime.now() && !isToday.value : false
)

const eventStatus = computed(() => {
  if (isToday.value) return 'Live'
  if (isUpcoming.value) return 'Scheduled'
  return 'Past Record'
})

const statusLabel = computed(() => {
  if (isToday.value) return 'Happening Today'
  if (isUpcoming.value && daysUntil.value !== null) {
    return daysUntil.value === 1 ? 'In 1 day' : `In ${daysUntil.value} days`
  }
  return 'Past Event'
})

const formattedDate = computed(() => eventDate.value?.toFormat('EEEE, MMMM d, yyyy') ?? '')

// Split the title into a "plain" lead and an italicized tail for editorial emphasis.
// Italicizes the last word — unless the title is a single word, in which case it's all italic.
const titleParts = computed(() => {
  const title = props.meetup?.title ?? ''
  const words = title.trim().split(/\s+/)
  if (words.length <= 1) return { plain: '', italic: title }
  return {
    plain: words.slice(0, -1).join(' '),
    italic: words[words.length - 1],
  }
})

// First sentence of the description, with HTML stripped — used as an editorial subtitle
// beneath the hero title.
const heroSubtitle = computed(() => {
  const raw = props.meetup?.description
  if (!raw) return null
  const text = raw
    .replace(/<[^>]*>/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
  if (!text) return null
  const firstStop = text.search(/[.!?]\s/)
  const sentence = firstStop > 0 ? text.slice(0, firstStop + 1) : text
  return sentence.length > 220 ? sentence.slice(0, 200).trim() + '…' : sentence
})

const daysUntil = computed(() => {
  if (!eventDate.value || !isUpcoming.value) return null
  const diff = eventDate.value.diff(DateTime.now(), 'days').days
  return Math.ceil(diff)
})

// Handle scroll for mobile sticky bar
function handleScroll() {
  const rsvpSection = document.getElementById('rsvp-section')
  if (rsvpSection) {
    const rect = rsvpSection.getBoundingClientRect()
    showMobileRsvp.value = rect.bottom < 0
  }
}

// Lightbox
const lightboxIndex = ref<number | null>(null)
const photos = computed(() => props.meetup?.photos ?? [])
const activePhoto = computed(() =>
  lightboxIndex.value !== null ? photos.value[lightboxIndex.value] : null
)

function openLightbox(index: number) {
  lightboxIndex.value = index
  document.body.style.overflow = 'hidden'
}

function closeLightbox() {
  lightboxIndex.value = null
  document.body.style.overflow = ''
}

function nextPhoto() {
  if (lightboxIndex.value === null) return
  lightboxIndex.value = (lightboxIndex.value + 1) % photos.value.length
}

function prevPhoto() {
  if (lightboxIndex.value === null) return
  lightboxIndex.value =
    (lightboxIndex.value - 1 + photos.value.length) % photos.value.length
}

function handleLightboxKey(e: KeyboardEvent) {
  if (lightboxIndex.value === null) return
  if (e.key === 'Escape') closeLightbox()
  else if (e.key === 'ArrowRight') nextPhoto()
  else if (e.key === 'ArrowLeft') prevPhoto()
}

onMounted(() => {
  window.addEventListener('scroll', handleScroll, { passive: true })
  window.addEventListener('keydown', handleLightboxKey)
  highlightChangedSection()
})

onUnmounted(() => {
  window.removeEventListener('scroll', handleScroll)
  window.removeEventListener('keydown', handleLightboxKey)
  document.body.style.overflow = ''
})

// Highlight a section when arriving via ?changed=<section> from a notification link.
// Unknown values are ignored. Respects prefers-reduced-motion for the pulse animation.
const CHANGE_TARGETS = new Set(['schedule', 'location', 'rsvp', 'seats'])
const activeChange = ref<string | null>(null)

function highlightChangedSection() {
  const changed = new URLSearchParams(window.location.search).get('changed')
  if (!changed || !CHANGE_TARGETS.has(changed)) return

  activeChange.value = changed
  setTimeout(() => {
    if (activeChange.value === changed) activeChange.value = null
  }, 2000)

  requestAnimationFrame(() => {
    document
      .querySelector<HTMLElement>(`[data-change="${changed}"]`)
      ?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  })
}

// Event details for the "Add to Calendar" menu (Google, Outlook, .ics)
const calendarEvent = computed(() => {
  if (!props.meetup?.date) return null
  const place = [props.meetup.venue, props.meetup.location]
    .filter((part) => part && part.trim().toUpperCase() !== 'TBA')
    .join(', ')
  return {
    id: props.meetup.id,
    title: props.meetup.title,
    date: props.meetup.date,
    startTime: props.meetup.startTime,
    endTime: props.meetup.endTime,
    location: place,
    url: window.location.origin + window.location.pathname,
  }
})
</script>

<template>
  <Head :title="meetup?.title || 'Meetup'" />
  <main class="relative min-h-screen pt-32 md:pt-40 pb-24">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 relative z-10">
      <template v-if="meetup">
        <!-- ===== HERO ZONE ===== -->
        <section id="rsvp-section" class="pb-10 border-b border-gray-200 dark:border-verse-900">
          <!-- Breadcrumb + Edit -->
          <div class="flex items-center justify-between flex-wrap gap-3 mb-5">
            <p class="mono-eyebrow">
              <Link href="/meetups">MEETUPS</Link>
              <span v-if="eventDate" class="sep">/</span>
              <span v-if="eventDate">{{ eventDate.toFormat('yyyy') }}</span>
              <span v-if="eventDate" class="sep">/</span>
              <span v-if="eventDate">{{ eventDate.toFormat('MMMM').toUpperCase() }}</span>
            </p>
            <Link
              v-if="canEdit"
              :href="`/admin/events/${meetup.id}/edit`"
              class="inline-flex items-center gap-1.5 px-3 py-1 rounded-md text-xs font-medium border border-gray-200 dark:border-verse-800 text-gray-500 dark:text-gray-400 hover:border-verse-500 hover:text-verse-500 dark:hover:text-verse-400 transition-colors"
            >
              <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
              </svg>
              Edit
            </Link>
          </div>

          <!-- Status pill -->
          <div class="mb-4 flex items-center gap-3 flex-wrap">
            <span
              class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full font-mono text-[11px] font-semibold uppercase tracking-widest border"
              :class="
                isToday
                  ? 'border-coral/30 bg-coral-soft text-coral-strong'
                  : isUpcoming
                    ? 'bg-verse-50 dark:bg-verse-900 border-verse-200 dark:border-verse-800 text-verse-600 dark:text-verse-200'
                    : 'bg-gray-50 border-gray-200 text-gray-500 dark:bg-verse-900 dark:border-verse-800 dark:text-gray-400'
              "
            >
              <span v-if="isToday" class="w-2 h-2 rounded-full bg-coral coral-pulse" />
              {{ statusLabel }}
            </span>
          </div>

          <!-- Title + Sponsors row — editorial serif with italic tail; sponsors right-aligned -->
          <div class="flex items-end justify-between gap-8 flex-wrap mb-6">
            <h1
              class="font-display text-[clamp(44px,6.5vw,84px)] leading-[0.98] text-gray-900 dark:text-gray-100 text-balance max-w-[16ch]"
            >
              <template v-if="titleParts.plain">{{ titleParts.plain }}&nbsp;</template><span class="font-display-italic text-verse-500 dark:text-verse-300">{{ titleParts.italic }}</span>
            </h1>

            <div v-if="meetup.sponsors?.length" class="flex flex-col items-start md:items-end gap-3 shrink-0">
              <span class="font-mono text-[9.5px] uppercase tracking-[0.12em] text-gray-500 dark:text-gray-300">
                Sponsored by
              </span>
              <div class="flex flex-wrap justify-start md:justify-end gap-2.5">
                <Link
                  v-for="sponsor in meetup.sponsors"
                  :key="sponsor.id"
                  :href="`/sponsor/${sponsor.id}`"
                  class="flex items-center justify-center h-28 min-w-[180px] px-8 rounded-xl border border-gray-200 dark:border-verse-900 hover:border-verse-300 dark:hover:border-verse-700 transition-colors"
                  :class="sponsor.logoBg ? '' : 'bg-white dark:bg-white'"
                  :style="sponsor.logoBg ? { backgroundColor: sponsor.logoBg } : {}"
                >
                  <img
                    v-if="sponsor.logoUrl"
                    :src="sponsor.logoUrl"
                    :alt="sponsor.name"
                    class="max-h-16 w-auto object-contain"
                  />
                  <span
                    v-else
                    class="font-display text-[20px]"
                    :class="sponsor.logoBg && sponsor.logoBg !== '#ffffff' ? 'text-gray-100' : 'text-gray-900'"
                  >
                    {{ sponsor.name }}
                  </span>
                </Link>
              </div>
            </div>
          </div>

          <!-- Subtitle (first sentence of description, muted) -->
          <p
            v-if="heroSubtitle"
            class="text-[18px] leading-[1.55] text-gray-500 dark:text-gray-400 max-w-[56ch] mb-8"
          >
            {{ heroSubtitle }}
          </p>

          <!-- Meta row: icon-tiled Date / Time / Venue -->
          <div class="flex flex-wrap gap-x-9 gap-y-5 pt-2">
            <div v-if="eventDate" class="flex items-start gap-3">
              <div
                class="w-9 h-9 rounded-[10px] bg-verse-50 dark:bg-verse-900/60 text-verse-600 dark:text-verse-300 grid place-items-center shrink-0"
              >
                <svg class="w-[18px] h-[18px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                  <rect x="3" y="5" width="18" height="16" rx="2" />
                  <path d="M3 10h18M8 3v4M16 3v4" />
                </svg>
              </div>
              <div>
                <div class="font-mono text-[10.5px] uppercase tracking-[0.12em] text-gray-500 dark:text-gray-300 mb-0.5">Date</div>
                <div class="text-[15px] font-semibold text-gray-900 dark:text-gray-100">{{ formattedDate }}</div>
              </div>
            </div>

            <div v-if="meetup.startTime" class="flex items-start gap-3">
              <div
                class="w-9 h-9 rounded-[10px] bg-verse-50 dark:bg-verse-900/60 text-verse-600 dark:text-verse-300 grid place-items-center shrink-0"
              >
                <svg class="w-[18px] h-[18px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                  <circle cx="12" cy="12" r="9" />
                  <path d="M12 7v5l3 2" />
                </svg>
              </div>
              <div>
                <div class="font-mono text-[10.5px] uppercase tracking-[0.12em] text-gray-500 dark:text-gray-300 mb-0.5">Time</div>
                <div class="text-[15px] font-semibold text-gray-900 dark:text-gray-100">
                  {{ meetup.startTime }}<template v-if="meetup.endTime"> – {{ meetup.endTime }}</template>
                </div>
              </div>
            </div>

            <div v-if="meetup.venue" class="flex items-start gap-3">
              <div
                class="w-9 h-9 rounded-[10px] bg-verse-50 dark:bg-verse-900/60 text-verse-600 dark:text-verse-300 grid place-items-center shrink-0"
              >
                <svg class="w-[18px] h-[18px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M20 10c0 6-8 12-8 12s-8-6-8-12a8 8 0 1 1 16 0Z" />
                  <circle cx="12" cy="10" r="3" />
                </svg>
              </div>
              <div>
                <div class="font-mono text-[10.5px] uppercase tracking-[0.12em] text-gray-500 dark:text-gray-300 mb-0.5">Venue</div>
                <div class="text-[15px] font-semibold text-gray-900 dark:text-gray-100">
                  {{ meetup.venue }}<template v-if="meetup.location"> · {{ meetup.location }}</template>
                </div>
              </div>
            </div>
          </div>

          <!-- Cover image (optional) -->
          <div v-if="meetup.coverImageUrl" class="rounded-[var(--r-lg,16px)] overflow-hidden mt-10">
            <img
              :src="meetup.coverImageUrl"
              :alt="meetup.title"
              class="w-full h-auto object-cover max-h-[400px]"
            />
          </div>
        </section>

        <!-- ===== TWO-COLUMN GRID ===== -->
        <div class="grid grid-cols-1 lg:grid-cols-[1fr_380px] gap-10 lg:gap-14 mt-12">
          <!-- Left Column: Content -->
          <div class="min-w-0">
            <!-- About -->
            <section v-if="meetup.description" class="pb-12 border-b border-gray-200 dark:border-verse-900">
              <h2 class="section-label">About this meetup</h2>
              <div
                class="prose prose-lg dark:prose-invert max-w-[68ch] mt-6 text-[19px] leading-[1.75] text-gray-700 dark:text-gray-400"
                v-html="sanitizeHtml(meetup.description)"
              />
            </section>

            <!-- Agenda -->
            <section v-if="meetup.sessions?.length" class="pb-12 border-b border-gray-200 dark:border-verse-900">
              <h2 class="section-label">Agenda</h2>

              <ol class="mt-6 divide-y divide-dashed divide-gray-200 dark:divide-verse-900">
                <li
                  v-for="session in meetup.sessions"
                  :key="session.id"
                  class="agenda-session flex gap-4 py-5"
                  :class="session.kind === 'talk' || session.kind === 'other' ? 'items-start' : 'items-center'"
                >
                  <!-- Left medallion: avatar (talk) OR sponsor logo OR icon -->
                  <div class="shrink-0">
                    <!-- Talks: first speaker's avatar -->
                    <SpeakerAvatar
                      v-if="session.kind === 'talk' && session.speakers?.[0]"
                      size="md"
                      :name="session.speakers[0].name"
                      :github-username="session.speakers[0].githubUsername"
                      :avatar-url="session.speakers[0].avatarUrl"
                      class="ring-2 ring-gray-100 dark:ring-verse-900"
                    />
                    <!-- Sponsored: sponsor logo if present, else icon -->
                    <div
                      v-else-if="session.kind === 'sponsored' && session.sponsor && (session.sponsor.logoUrl || session.sponsor.logomarkUrl)"
                      class="w-10 h-10 rounded-full border border-gray-200 dark:border-verse-800 grid place-items-center overflow-hidden"
                      :class="session.sponsor.logoBg ? '' : 'bg-white dark:bg-verse-900'"
                      :style="session.sponsor.logoBg ? { backgroundColor: session.sponsor.logoBg } : {}"
                    >
                      <img
                        :src="(session.sponsor.logomarkUrl || session.sponsor.logoUrl) as string"
                        :alt="session.sponsor.name"
                        class="w-7 h-7 object-contain"
                      />
                    </div>
                    <!-- Everything else: a coloured icon tile -->
                    <div
                      v-else
                      class="w-10 h-10 rounded-full grid place-items-center"
                      :class="{
                        'bg-verse-50 dark:bg-verse-900/60 text-verse-600 dark:text-verse-300':
                          session.kind === 'intro' || session.kind === 'quiz' || session.kind === 'talk' || session.kind === 'sponsored',
                        'bg-gray-50 dark:bg-verse-900/60 text-gray-500 dark:text-gray-400':
                          session.kind === 'break' || session.kind === 'photo' || session.kind === 'other',
                      }"
                    >
                      <!-- intro: mic -->
                      <svg v-if="session.kind === 'intro'" class="w-[18px] h-[18px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                        <rect x="9" y="2" width="6" height="12" rx="3" />
                        <path d="M5 10v2a7 7 0 0 0 14 0v-2M12 19v3M8 22h8" />
                      </svg>
                      <!-- quiz: sparkle / lightbulb -->
                      <svg v-else-if="session.kind === 'quiz'" class="w-[18px] h-[18px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                        <path d="M9 18h6M10 22h4M12 2a7 7 0 0 0-4 12.7c.7.7 1 1.7 1 2.3v1h6v-1c0-.6.3-1.6 1-2.3A7 7 0 0 0 12 2z" />
                      </svg>
                      <!-- sponsored (no logo): tag -->
                      <svg v-else-if="session.kind === 'sponsored'" class="w-[18px] h-[18px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                        <path d="M20.59 13.41 13.42 20.58a2 2 0 0 1-2.83 0L2 12V2h10l8.59 8.59a2 2 0 0 1 0 2.82z" />
                        <circle cx="7" cy="7" r="1.5" />
                      </svg>
                      <!-- break: cup -->
                      <svg v-else-if="session.kind === 'break'" class="w-[18px] h-[18px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                        <path d="M17 8h1a4 4 0 0 1 0 8h-1" />
                        <path d="M3 8h14v9a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4z" />
                        <path d="M6 2v3M10 2v3M14 2v3" />
                      </svg>
                      <!-- photo: camera -->
                      <svg v-else-if="session.kind === 'photo'" class="w-[18px] h-[18px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                        <path d="M23 19a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4l2-3h6l2 3h4a2 2 0 0 1 2 2z" />
                        <circle cx="12" cy="13" r="4" />
                      </svg>
                      <!-- fallback (talk without speaker, other): document -->
                      <svg v-else class="w-[18px] h-[18px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                        <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
                        <path d="M14 2v6h6M9 13h6M9 17h4" />
                      </svg>
                    </div>
                  </div>

                  <!-- Content -->
                  <div class="flex-1 min-w-0">
                    <!-- Break / photo: small italic single line -->
                    <p
                      v-if="session.kind === 'break' || session.kind === 'photo'"
                      class="text-[15px] italic text-gray-500 dark:text-gray-400 flex items-center gap-3 flex-wrap"
                    >
                      <span>{{ session.title }}</span>
                      <span
                        v-if="session.durationMinutes"
                        class="font-mono text-[11.5px] not-italic text-gray-500 dark:text-gray-300"
                      >
                        {{ session.durationMinutes }} min
                      </span>
                    </p>

                    <!-- Talk / other: title + speakers stacked -->
                    <template v-else-if="session.kind === 'talk' || session.kind === 'other'">
                      <div class="flex items-baseline gap-3 flex-wrap">
                        <h3 class="font-display text-[22px] md:text-[24px] leading-[1.2] text-gray-900 dark:text-gray-100">
                          {{ session.title }}
                        </h3>
                        <span
                          v-if="session.durationMinutes"
                          class="font-mono text-[11.5px] text-gray-500 dark:text-gray-300"
                        >
                          {{ session.durationMinutes }} min
                        </span>
                      </div>
                      <div
                        v-if="session.speakers?.length"
                        class="mt-1.5 flex flex-wrap gap-x-3 gap-y-1 text-[14px] text-gray-500 dark:text-gray-400"
                      >
                        <Link
                          v-for="(speaker, i) in session.speakers"
                          :key="speaker.id"
                          :href="`/speaker/${speaker.id}`"
                          class="hover:text-verse-500 dark:hover:text-verse-400 transition-colors"
                        >
                          {{ speaker.name }}<template v-if="i < session.speakers.length - 1">,</template>
                        </Link>
                      </div>
                    </template>

                    <!-- Intro / quiz / sponsored: title + related entity inline -->
                    <div v-else class="flex items-baseline gap-x-3 gap-y-1 flex-wrap">
                      <Link
                        v-if="session.kind === 'sponsored' && session.sponsor"
                        :href="`/sponsor/${session.sponsor.id}`"
                        class="font-display text-[22px] md:text-[24px] leading-[1.2] text-gray-900 dark:text-gray-100 hover:text-verse-500 transition-colors"
                      >
                        {{ session.title }}
                      </Link>
                      <h3
                        v-else
                        class="font-display text-[22px] md:text-[24px] leading-[1.2] text-gray-900 dark:text-gray-100"
                      >
                        {{ session.title }}
                      </h3>
                      <span
                        v-if="session.kind === 'sponsored' && session.sponsor"
                        class="text-[14px] text-gray-500 dark:text-gray-400"
                      >
                        ·
                        <Link
                          :href="`/sponsor/${session.sponsor.id}`"
                          class="hover:text-verse-500 transition-colors"
                        >
                          {{ session.sponsor.name }}
                        </Link>
                      </span>
                      <span
                        v-else-if="session.kind === 'quiz' && session.speakers?.length"
                        class="text-[14px] text-gray-500 dark:text-gray-400"
                      >
                        · Hosted by
                        <Link
                          v-for="(speaker, i) in session.speakers"
                          :key="speaker.id"
                          :href="`/speaker/${speaker.id}`"
                          class="hover:text-verse-500 dark:hover:text-verse-400 transition-colors"
                        >{{ speaker.name }}<template v-if="i < session.speakers.length - 1">,</template></Link>
                      </span>
                      <span
                        v-else-if="session.speakers?.length"
                        class="text-[14px] text-gray-500 dark:text-gray-400"
                      >
                        · by
                        <Link
                          v-for="(speaker, i) in session.speakers"
                          :key="speaker.id"
                          :href="`/speaker/${speaker.id}`"
                          class="hover:text-verse-500 dark:hover:text-verse-400 transition-colors"
                        >{{ speaker.name }}<template v-if="i < session.speakers.length - 1">,</template></Link>
                      </span>
                      <span
                        v-if="session.durationMinutes"
                        class="font-mono text-[11.5px] text-gray-500 dark:text-gray-300"
                      >
                        {{ session.durationMinutes }} min
                      </span>
                    </div>
                  </div>
                </li>
              </ol>
            </section>

            <!-- Photo Gallery (past only) -->
            <section v-if="meetup.photos?.length" class="py-12 border-b border-gray-200 dark:border-verse-900">
              <div class="flex items-center justify-between gap-4 flex-wrap">
                <h2 class="section-label">Photos</h2>
                <span class="font-mono text-[11px] uppercase tracking-[0.08em] text-gray-500 dark:text-gray-300">
                  {{ meetup.photos.length }} photos · tap to expand
                </span>
              </div>
              <div class="mt-6 grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3">
                <button
                  v-for="(photo, index) in meetup.photos"
                  :key="photo.id"
                  type="button"
                  class="relative rounded-md overflow-hidden aspect-square group focus:outline-none focus:ring-2 focus:ring-verse-500"
                  @click="openLightbox(index)"
                >
                  <img
                    :src="photo.thumbnailUrl"
                    :alt="photo.caption || 'Event photo'"
                    loading="lazy"
                    class="w-full h-full object-cover transition-transform duration-300 group-hover:scale-[1.04]"
                  />
                </button>
              </div>
            </section>

            <!-- Speakers (dedicated card grid when we have them) -->
            <section v-if="allSpeakers.length" class="py-12 border-b border-gray-200 dark:border-verse-900">
              <h2 class="section-label">Speakers</h2>
              <div class="mt-6 grid grid-cols-1 sm:grid-cols-2 gap-4">
                <Link
                  v-for="sp in allSpeakers"
                  :key="sp.id"
                  :href="`/speaker/${sp.id}`"
                  class="flex items-start gap-4 p-5 rounded-xl border border-gray-200 dark:border-verse-900 hover:border-verse-300 dark:hover:border-verse-700 bg-white dark:bg-verse-950 transition-colors"
                >
                  <SpeakerAvatar
                    size="md"
                    :name="sp.name"
                    :github-username="sp.githubUsername"
                    :avatar-url="sp.avatarUrl"
                    class="shrink-0"
                  />
                  <div class="min-w-0">
                    <p class="font-display text-[22px] text-gray-900 dark:text-gray-100 leading-[1.15]">
                      {{ sp.name }}
                    </p>
                    <p v-if="sp.githubUsername" class="font-mono text-[12px] uppercase tracking-[0.08em] text-verse-600 dark:text-verse-300 mt-2">
                      @{{ sp.githubUsername }}
                    </p>
                  </div>
                </Link>
              </div>
            </section>

            <!-- Attendees -->
            <section
              v-if="attendees.length > 0 || rsvpedAtList.length > 0"
              class="py-12 border-b border-gray-200 dark:border-verse-900"
            >
              <h2 class="section-label">{{ isPast ? 'Who came' : "Who's coming" }}</h2>
              <div v-if="attendees.length > 0" class="mt-6 flex items-center gap-4 flex-wrap">
                <div class="flex -space-x-2.5">
                  <template v-for="attendee in attendees.slice(0, 8)" :key="attendee.id">
                    <div
                      v-if="!attendee.avatarUrl && !attendee.githubUsername"
                      :title="attendee.name"
                      class="w-12 h-12 rounded-2xl border-2 border-white dark:border-verse-950 bg-verse-100 dark:bg-verse-800 flex items-center justify-center text-sm font-bold text-verse-700 dark:text-verse-200 shrink-0"
                    >
                      {{ attendee.name.charAt(0).toUpperCase() }}
                    </div>
                    <SpeakerAvatar
                      v-else
                      size="md"
                      :name="attendee.name"
                      :github-username="attendee.githubUsername"
                      :avatar-url="attendee.avatarUrl"
                      class="border-2 border-white dark:border-verse-950"
                    />
                  </template>
                  <div
                    v-if="attendees.length > 8"
                    class="w-12 h-12 rounded-2xl bg-gray-100 dark:bg-verse-900 border-2 border-white dark:border-verse-950 flex items-center justify-center text-[12px] font-bold text-gray-600 dark:text-gray-300 shrink-0"
                  >
                    +{{ attendees.length - 8 }}
                  </div>
                </div>
                <p class="font-mono text-[14px] text-gray-500 dark:text-gray-400">
                  <strong class="text-gray-900 dark:text-gray-100 font-bold">{{ rsvpCount }} attending</strong>
                  <template v-if="spotsRemaining !== null && !isPast"> · {{ spotsRemaining }} spots left</template>
                </p>
              </div>
              <RsvpTimelineChart
                v-if="rsvpedAtList.length > 0"
                bare
                class="mt-8"
                :rsvped-at-list="rsvpedAtList"
                :rsvp-open-at="timeline.rsvpOpenAt"
                :rsvp-close-at="timeline.rsvpCloseAt"
                :event-at="timeline.eventAt"
                :seats-available="meetup?.seatsAvailable ?? null"
              />
            </section>

            <!-- Share bar -->
            <div
              class="flex items-center gap-3 flex-wrap py-6 border-b border-gray-200 dark:border-verse-900"
            >
              <span class="font-mono text-[11px] uppercase tracking-[0.12em] text-gray-500 dark:text-gray-300">
                Share this meetup
              </span>
              <button
                type="button"
                class="share-btn w-9 h-9 rounded-full border border-gray-200 dark:border-verse-800 grid place-items-center text-gray-500 dark:text-gray-400 hover:border-verse-400 hover:text-verse-500 transition-colors"
                aria-label="Share on X / Twitter"
                @click="shareToTwitter"
              >
                <svg class="w-4 h-4" viewBox="0 0 24 24" fill="currentColor"><path d="M18 2h3l-7 8 8 12h-6l-5-7-6 7H2l7-9L2 2h6l4 6 6-6z" /></svg>
              </button>
              <button
                type="button"
                class="share-btn w-9 h-9 rounded-full border border-gray-200 dark:border-verse-800 grid place-items-center text-gray-500 dark:text-gray-400 hover:border-verse-400 hover:text-verse-500 transition-colors"
                aria-label="Share on LinkedIn"
                @click="shareToLinkedIn"
              >
                <svg class="w-4 h-4" viewBox="0 0 24 24" fill="currentColor"><path d="M4 4h4v4H4zM4 10h4v10H4zM10 10h4v1.5c.8-1.1 2.2-2 4-2 3 0 4 2 4 5V20h-4v-5c0-1.5-.5-2.5-2-2.5s-2 1-2 2.5V20h-4V10z" /></svg>
              </button>
              <button
                type="button"
                class="share-btn w-9 h-9 rounded-full border border-gray-200 dark:border-verse-800 grid place-items-center text-gray-500 dark:text-gray-400 hover:border-verse-400 hover:text-verse-500 transition-colors"
                aria-label="Copy link"
                @click="copyEventLink"
              >
                <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M10 13a5 5 0 0 0 7.07 0l3-3a5 5 0 0 0-7.07-7.07l-1 1" />
                  <path d="M14 11a5 5 0 0 0-7.07 0l-3 3a5 5 0 0 0 7.07 7.07l1-1" />
                </svg>
              </button>
              <span class="ml-auto font-mono text-[11px] text-gray-500 dark:text-gray-300 truncate max-w-[260px]">
                coders.mu/meetup/{{ meetup.slug || meetup.id }}
              </span>
            </div>

            <!-- Code of Conduct callout -->
            <div
              class="mt-8 flex items-start gap-4 p-5 rounded-xl border bg-[oklch(95%_0.03_155)] border-[color-mix(in_oklch,oklch(72%_0.10_155)_25%,transparent)] dark:bg-verse-900/40 dark:border-verse-800"
            >
              <div class="w-9 h-9 rounded-[10px] bg-white dark:bg-verse-950 grid place-items-center text-[oklch(45%_0.1_155)] shrink-0">
                <svg class="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M12 2 3 6v6c0 5 4 9 9 10 5-1 9-5 9-10V6l-9-4Z" />
                  <path d="m9 12 2 2 4-4" />
                </svg>
              </div>
              <div>
                <h2 class="font-display text-[17px] text-[oklch(28%_0.08_155)] dark:text-gray-100 mb-0.5">
                  A welcoming space for everyone
                </h2>
                <p class="text-[13.5px] leading-[1.55] text-[oklch(32%_0.05_155)] dark:text-gray-400">
                  Coders.mu meetups follow a simple code of conduct: be kind, be curious, no harassment.
                  First time attending? Come say hi — we'll introduce you around.
                  <Link href="/code-of-conduct" class="underline underline-offset-[3px] font-semibold text-[oklch(38%_0.12_155)] dark:text-verse-300">
                    Read the full code of conduct →
                  </Link>
                </p>
              </div>
            </div>
          </div>

          <!-- Right Column: Sticky RSVP Card -->
          <aside class="lg:row-start-1 lg:col-start-2">
            <div class="sticky top-24">
              <div
                class="bg-white dark:bg-verse-950 border border-gray-200 dark:border-verse-900 rounded-2xl overflow-hidden shadow-[0_4px_16px_-4px_rgba(13,20,51,0.08),0_2px_6px_-2px_rgba(13,20,51,0.05)]"
              >
                <!-- Header -->
                <div class="flex items-center justify-between px-6 pt-5 pb-4 border-b border-gray-100 dark:border-verse-900">
                  <div class="font-display text-[18px] text-gray-900 dark:text-gray-100">
                    <template v-if="isToday">Happening now</template>
                    <template v-else-if="isUpcoming">Reserve your spot</template>
                    <template v-else>Event details</template>
                  </div>
                  <span
                    v-if="isToday"
                    class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full font-mono text-[10px] font-semibold uppercase tracking-[0.1em] text-coral-strong bg-coral-soft border border-coral/30"
                  >
                    <span class="w-1.5 h-1.5 rounded-full bg-coral coral-pulse" />
                    Live
                  </span>
                </div>

                <!-- Body -->
                <div class="px-6 pt-5 pb-2">
                  <div
                    data-change="schedule"
                    :data-changed-active="activeChange === 'schedule' ? '' : null"
                    class="space-y-0"
                  >
                    <div class="flex items-baseline justify-between py-2.5">
                      <span class="font-mono text-[11px] uppercase tracking-[0.08em] text-gray-500 dark:text-gray-300">Date</span>
                      <span class="text-[15px] font-semibold text-gray-900 dark:text-gray-100">{{ eventDate?.toFormat('dd MMM yyyy') || 'TBA' }}</span>
                    </div>
                    <div class="flex items-baseline justify-between py-2.5 border-t border-dashed border-gray-200 dark:border-verse-800">
                      <span class="font-mono text-[11px] uppercase tracking-[0.08em] text-gray-500 dark:text-gray-300">Time</span>
                      <span class="text-[15px] font-semibold text-gray-900 dark:text-gray-100">{{ meetup.startTime || 'TBA' }}</span>
                    </div>
                    <div class="flex items-baseline justify-between py-2.5 border-t border-dashed border-gray-200 dark:border-verse-800">
                      <span class="font-mono text-[11px] uppercase tracking-[0.08em] text-gray-500 dark:text-gray-300">Price</span>
                      <span class="text-[15px] font-semibold text-[oklch(45%_0.1_155)] dark:text-emerald-400">Free</span>
                    </div>
                  </div>

                  <!-- Capacity -->
                  <div
                    v-if="meetup.seatsAvailable"
                    data-change="seats"
                    :data-changed-active="activeChange === 'seats' ? '' : null"
                    class="mt-4"
                  >
                    <div class="flex items-baseline justify-between">
                      <span class="font-mono text-[11px] uppercase tracking-[0.08em] text-gray-500 dark:text-gray-300">Capacity</span>
                      <span class="text-[14px] font-semibold">
                        <span :class="capacityPercent >= 80 ? 'text-coral-strong' : 'text-gray-900 dark:text-gray-100'">{{ rsvpCount }}</span>
                        <span class="text-gray-500 dark:text-gray-300"> / {{ meetup.seatsAvailable }}</span>
                      </span>
                    </div>
                    <div class="mt-2 h-1.5 rounded-full bg-gray-100 dark:bg-verse-900 overflow-hidden">
                      <div
                        class="h-full rounded-full transition-all duration-500"
                        :class="
                          capacityPercent >= 80
                            ? 'bg-gradient-to-r from-coral-strong to-amber-400'
                            : 'bg-gradient-to-r from-verse-500 to-verse-400'
                        "
                        :style="{ width: `${capacityPercent}%` }"
                      />
                    </div>
                    <p v-if="spotsRemaining !== null && spotsRemaining <= 10 && spotsRemaining > 0" class="mt-1.5 font-mono text-[11.5px] text-coral-strong">
                      Only {{ spotsRemaining }} spot<template v-if="spotsRemaining !== 1">s</template> left
                    </p>
                  </div>

                  <!-- Venue block -->
                  <div
                    v-if="meetup.venue"
                    data-change="location"
                    :data-changed-active="activeChange === 'location' ? '' : null"
                    class="mt-5"
                  >
                    <span class="font-mono text-[10.5px] uppercase tracking-[0.12em] text-gray-500 dark:text-gray-300">Venue</span>
                    <div class="text-[15px] font-semibold text-gray-900 dark:text-gray-100 mt-1.5 leading-snug">{{ meetup.venue }}</div>
                    <div v-if="meetup.location" class="text-[13.5px] text-gray-500 dark:text-gray-400 leading-snug">{{ meetup.location }}</div>
                    <div v-if="meetup.mapUrl || meetup.parkingLocation" class="mt-3 flex flex-wrap gap-2">
                      <a
                        v-if="meetup.mapUrl"
                        :href="meetup.mapUrl"
                        target="_blank"
                        rel="noopener noreferrer"
                        class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md border border-gray-200 dark:border-verse-800 font-mono text-[11.5px] font-semibold text-gray-600 dark:text-gray-300 hover:border-verse-400 hover:text-verse-600 dark:hover:text-verse-400 transition-colors"
                      >
                        <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                          <path d="M20 10c0 6-8 12-8 12s-8-6-8-12a8 8 0 1 1 16 0Z" />
                          <circle cx="12" cy="10" r="3" />
                        </svg>
                        Directions
                      </a>
                      <a
                        v-if="meetup.parkingLocation"
                        :href="meetup.parkingLocation"
                        target="_blank"
                        rel="noopener noreferrer"
                        class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md border border-gray-200 dark:border-verse-800 font-mono text-[11.5px] font-semibold text-gray-600 dark:text-gray-300 hover:border-verse-400 hover:text-verse-600 dark:hover:text-verse-400 transition-colors"
                      >
                        <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                          <rect x="3" y="3" width="18" height="18" rx="3" />
                          <path d="M9 17V7h4a3 3 0 0 1 0 6H9" />
                        </svg>
                        Parking
                      </a>
                    </div>
                  </div>
                </div>

                <!-- Footer CTA -->
                <div
                  data-change="rsvp"
                  :data-changed-active="activeChange === 'rsvp' ? '' : null"
                  class="px-6 py-5 border-t border-gray-100 dark:border-verse-900 flex gap-2.5"
                >
                  <template v-if="showRsvpActions">
                    <template v-if="rsvpAction === 'login'">
                      <Link
                        :href="loginHref"
                        class="flex-1 py-3 text-center text-sm font-semibold bg-verse-600 text-white rounded-lg hover:bg-verse-700 transition-colors"
                      >
                        Login to RSVP
                      </Link>
                    </template>
                    <template v-else-if="rsvpAction">
                      <LoadingButton
                        v-if="rsvpAction === 'cancel'"
                        :loading="pendingRsvp === 'cancel'"
                        loading-label="Cancelling…"
                        class="flex-1 py-3 text-sm font-semibold border border-gray-200 dark:border-verse-800 bg-[oklch(95%_0.03_155)] text-[oklch(38%_0.08_155)] rounded-lg cursor-pointer transition-colors"
                        @click="handleCancelRsvp"
                      >
                        ✓ You're in — tap to cancel
                      </LoadingButton>
                      <LoadingButton
                        v-else
                        :loading="pendingRsvp === 'check'"
                        loading-label="Checking…"
                        class="flex-1 py-3 text-sm font-semibold bg-verse-600 text-white rounded-lg cursor-pointer hover:bg-verse-700 transition-colors"
                        @click="handleRsvp"
                      >
                        {{ isFull ? 'Join waitlist' : 'RSVP — claim your spot' }}
                      </LoadingButton>
                    </template>
                    <div
                      v-else
                      class="flex-1 py-3 text-center rounded-lg border border-gray-200 dark:border-verse-800 text-xs font-medium text-gray-500 dark:text-gray-400"
                    >
                      RSVPs Closed
                    </div>
                  </template>
                  <AddToCalendar v-if="calendarEvent" :event="calendarEvent" :filename="meetup.slug || 'meetup'" :variant="showRsvpActions ? 'icon' : 'full'" />
                  <button
                    type="button"
                    class="w-11 h-11 rounded-lg border border-gray-200 dark:border-verse-800 grid place-items-center text-gray-500 dark:text-gray-400 cursor-pointer hover:text-verse-500 transition-colors"
                    aria-label="Share"
                    @click="shareEvent"
                  >
                    <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                      <circle cx="18" cy="5" r="3" /><circle cx="6" cy="12" r="3" /><circle cx="18" cy="19" r="3" />
                      <path d="m8.59 13.51 6.83 3.98M15.41 6.51l-6.82 3.98" />
                    </svg>
                  </button>
                </div>

                <div
                  v-if="isAuthenticated && hasRsvp && canRsvp"
                  class="px-6 pb-5 -mt-1 text-[13px] text-gray-500 dark:text-gray-400"
                >
                  <template v-if="rsvpNeedsMeal">
                    <button
                      type="button"
                      class="font-semibold text-verse-600 dark:text-verse-400 hover:underline cursor-pointer"
                      @click="openDetails(true)"
                    >
                      Add your meal preference
                    </button>
                    so the hosts can order food.
                  </template>
                  <template v-else>
                    <span class="font-medium text-gray-700 dark:text-gray-300">{{ mealLabel(userRsvp?.meal) }}</span>
                    <template v-if="contactSummary"> · {{ contactSummary }}</template>
                    ·
                    <button
                      type="button"
                      class="font-semibold text-verse-600 dark:text-verse-400 hover:underline cursor-pointer"
                      @click="openDetails(true)"
                    >
                      Edit details
                    </button>
                  </template>
                </div>

                <p v-if="rsvpError" class="px-6 pb-5 text-[13px] text-red-500 font-medium">
                  {{ rsvpError }}
                  <Link v-if="rsvpNeedsVerification" href="/email/verify" class="underline">Resend the link</Link>
                </p>
                <p v-if="rsvpSuccess" class="px-6 pb-5 text-[13px] text-emerald-600 dark:text-emerald-400 font-medium">{{ rsvpSuccess }}</p>
                <!-- Announced once here; the card and the mobile bar both show it. -->
                <p class="sr-only" role="status">{{ rsvpError ?? rsvpSuccess }}</p>
              </div>
            </div>
          </aside>
        </div>
      </template>

      <!-- Not Found -->
      <template v-else>
        <div class="text-center py-32 space-y-8">
          <div
            class="w-24 h-24 bg-gray-50 dark:bg-verse-900 rounded-lg flex items-center justify-center mx-auto"
          >
            <svg
              class="w-12 h-12 text-verse-500"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M9.172 9.172a4 4 0 0112.728 0M5.657 5.657a8 8 0 0116.97 0M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
              />
            </svg>
          </div>
          <h2 class="text-4xl font-display tracking-tight dark:text-white">Meetup not found.</h2>
          <Link
            href="/meetups"
            class="inline-flex items-center gap-3 px-6 py-2.5 bg-verse-600 text-white rounded-md font-medium text-sm hover:bg-verse-700 transition-colors"
          >
            Return to Archives
          </Link>
        </div>
      </template>
    </div>
  </main>

  <!-- Mobile RSVP Bar -->
  <Teleport to="body">
    <Transition
      enter-active-class="transition-transform duration-500 cubic-bezier(0.87, 0, 0.13, 1)"
      enter-from-class="translate-y-full"
      enter-to-class="translate-y-0"
      leave-active-class="transition-transform duration-300 ease-in"
      leave-from-class="translate-y-0"
      leave-to-class="translate-y-full"
    >
      <div
        v-if="showMobileRsvp && meetup && (rsvpAction || rsvpSuccess)"
        class="lg:hidden fixed bottom-0 left-0 right-0 z-50 p-5 bg-gray-900 text-white border-t border-gray-700 safe-area-bottom"
      >
        <p v-if="rsvpError" class="mb-3 text-[13px] text-red-300 font-medium">
          {{ rsvpError }}
          <Link v-if="rsvpNeedsVerification" href="/email/verify" class="underline">Resend the link</Link>
        </p>
        <p v-else-if="rsvpSuccess" class="mb-3 text-[13px] text-emerald-300 font-medium">{{ rsvpSuccess }}</p>
        <div class="flex items-center justify-between gap-6">
          <div class="flex-1 min-w-0">
            <p class="text-[10px] font-medium text-gray-400">{{ eventStatus }}</p>
            <p class="font-bold truncate">{{ meetup.title }}</p>
          </div>

          <template v-if="rsvpAction === 'login'">
            <Link
              :href="loginHref"
              class="px-6 py-2.5 bg-verse-600 text-white font-medium rounded-md text-sm"
            >
              Login
            </Link>
          </template>
          <LoadingButton
            v-else-if="rsvpAction === 'cancel'"
            silent
            :loading="pendingRsvp === 'cancel'"
            loading-label="Cancelling…"
            class="px-6 py-2.5 bg-red-600 text-white font-medium rounded-md text-sm"
            @click="handleCancelRsvp"
          >
            Cancel
          </LoadingButton>
          <LoadingButton
            v-else-if="rsvpAction === 'rsvp'"
            silent
            :loading="pendingRsvp === 'check'"
            loading-label="Checking…"
            class="px-6 py-2.5 bg-verse-600 text-white font-medium rounded-md text-sm"
            @click="handleRsvp"
          >
            RSVP
          </LoadingButton>
        </div>
      </div>
    </Transition>
  </Teleport>

  <!-- Photo Lightbox -->
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-150"
      leave-active-class="transition-opacity duration-150"
      enter-from-class="opacity-0"
      leave-to-class="opacity-0"
    >
      <div
        v-if="activePhoto && meetup"
        class="fixed inset-0 z-50 bg-black/90 flex items-center justify-center"
        role="dialog"
        aria-modal="true"
        aria-label="Photo viewer"
        @click.self="closeLightbox"
      >
        <button
          type="button"
          class="absolute top-4 right-4 w-10 h-10 flex items-center justify-center text-white/80 hover:text-white rounded-full hover:bg-white/10 transition-colors"
          aria-label="Close"
          @click="closeLightbox"
        >
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>

        <button
          v-if="meetup.photos.length > 1"
          type="button"
          class="absolute left-4 top-1/2 -translate-y-1/2 w-12 h-12 flex items-center justify-center text-white/80 hover:text-white rounded-full bg-black/40 hover:bg-black/60 transition-colors"
          aria-label="Previous photo"
          @click="prevPhoto"
        >
          <svg class="w-7 h-7" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
          </svg>
        </button>

        <button
          v-if="meetup.photos.length > 1"
          type="button"
          class="absolute right-4 top-1/2 -translate-y-1/2 w-12 h-12 flex items-center justify-center text-white/80 hover:text-white rounded-full bg-black/40 hover:bg-black/60 transition-colors"
          aria-label="Next photo"
          @click="nextPhoto"
        >
          <svg class="w-7 h-7" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>

        <img
          :key="activePhoto.id"
          :src="activePhoto.photoUrl"
          :alt="activePhoto.caption || 'Event photo'"
          class="max-w-[95vw] max-h-[90vh] object-contain select-none"
        />

        <div
          class="absolute bottom-4 left-1/2 -translate-x-1/2 px-3 py-1 rounded-full bg-black/50 text-white text-xs font-medium tabular-nums"
        >
          {{ (lightboxIndex ?? 0) + 1 }} / {{ meetup.photos.length }}
        </div>
      </div>
    </Transition>
  </Teleport>

  <RsvpDetailsModal
    :open="showDetailsModal"
    :defaults="detailsDefaults"
    :title="editingDetails ? 'Your RSVP details' : 'Before you RSVP'"
    :submit-label="editingDetails ? 'Save details' : isFull ? 'Join waitlist' : 'Confirm RSVP'"
    :loading="pendingRsvp === 'save'"
    :errors="detailsErrors"
    :error="detailsError"
    @submit="submitDetails"
    @close="onDetailsClose"
  />
</template>

<style scoped>
.safe-area-bottom {
  padding-bottom: max(1.5rem, env(safe-area-inset-bottom));
}

[data-changed-active] {
  animation: change-highlight 2s ease-out 1;
  border-radius: 0.5rem;
}

@keyframes change-highlight {
  0%, 20% {
    box-shadow: 0 0 0 3px var(--color-verse-400, #a78bfa);
  }
  100% {
    box-shadow: 0 0 0 3px transparent;
  }
}

@media (prefers-reduced-motion: reduce) {
  [data-changed-active] {
    animation: none;
  }
}
</style>
