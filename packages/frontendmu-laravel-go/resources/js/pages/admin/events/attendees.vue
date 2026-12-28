<script setup lang="ts">
import { computed, ref } from 'vue'
import { Head } from '@inertiajs/vue3'
import type { Data } from '~/types/data'
import AdminShell from '~/components/admin/ui/AdminShell.vue'
import AdminCard from '~/components/admin/ui/AdminCard.vue'
import AdminButton from '~/components/admin/ui/AdminButton.vue'
import AdminBadge from '~/components/admin/ui/AdminBadge.vue'
import AdminAvatar from '~/components/admin/ui/AdminAvatar.vue'
import AdminTable from '~/components/admin/ui/AdminTable.vue'
import AdminFilterChips from '~/components/admin/ui/AdminFilterChips.vue'
import AdminSearchInput from '~/components/admin/ui/AdminSearchInput.vue'
import AdminStatGrid from '~/components/admin/ui/AdminStatGrid.vue'
import AdminEmptyState from '~/components/admin/ui/AdminEmptyState.vue'
import RsvpTimelineChart from '~/components/admin/RsvpTimelineChart.vue'
import { formatEventDate } from '~/utils/date'
import { mealLabel, type ContactMethod, type Meal } from '~/constants'

type RsvpStatus = 'confirmed' | 'waitlist' | 'cancelled'
type StatusFilter = 'all' | RsvpStatus

interface Attendee {
  rsvpId: string
  status: RsvpStatus
  notes: string | null
  meal: Meal | null
  rsvpedAt: string | null
  user: {
    id: string
    name: string
    email: string | null
    githubUsername: string | null
    avatarUrl: string | null
    phone: string | null
    contactMethod: ContactMethod | null
  } | null
}

interface Timeline {
  rsvpOpenAt: string | null
  rsvpCloseAt: string | null
  eventAt: string | null
}

interface Props {
  event: Data.Event.Variants['detail']
  attendees: Attendee[]
  counts: {
    total: number
    confirmed: number
    waitlist: number
    cancelled: number
  }
  mealCounts: {
    veg: number
    non_veg: number
    no_food: number
    unanswered: number
  }
  timeline: Timeline
}

const props = defineProps<Props>()

const search = ref('')
const statusFilter = ref<StatusFilter>('all')

const activeRsvpedAtList = computed(() =>
  props.attendees
    .filter((a) => a.status !== 'cancelled' && a.rsvpedAt)
    .map((a) => a.rsvpedAt as string)
)

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  return props.attendees.filter((a) => {
    if (statusFilter.value !== 'all' && a.status !== statusFilter.value) return false
    if (!q) return true
    if (!a.user) return false
    return (
      a.user.name.toLowerCase().includes(q) ||
      (a.user.email?.toLowerCase().includes(q) ?? false) ||
      (a.user.phone?.includes(q) ?? false) ||
      (a.user.githubUsername?.toLowerCase().includes(q) ?? false)
    )
  })
})

const stats = computed(() => [
  { label: 'Total', value: props.counts.total },
  { label: 'Confirmed', value: props.counts.confirmed, tone: 'success' as const },
  { label: 'Waitlist', value: props.counts.waitlist, tone: 'warning' as const },
  { label: 'Cancelled', value: props.counts.cancelled, tone: 'danger' as const },
])

const mealStats = computed(() => [
  { label: 'Veg', value: props.mealCounts.veg },
  { label: 'Non-veg', value: props.mealCounts.non_veg },
  { label: 'No food', value: props.mealCounts.no_food },
  { label: 'Not answered', value: props.mealCounts.unanswered, tone: 'warning' as const },
])

// WhatsApp needs the country code without its + or 00. Local Mauritian numbers
// (up to 8 digits) get 230.
function whatsappHref(phone: string) {
  let digits = phone.replace(/\D/g, '')
  if (digits.startsWith('00')) digits = digits.slice(2)
  else if (!phone.trim().startsWith('+') && digits.length <= 8) digits = `230${digits}`
  return `https://wa.me/${digits}`
}

/** The attendee's email and phone, the way they asked to be reached first. */
function contactChannels(user: NonNullable<Attendee['user']>) {
  const channels: Array<{ label: string; href: string; preferred: boolean }> = []
  if (user.phone) {
    channels.push({ label: user.phone, href: whatsappHref(user.phone), preferred: user.contactMethod === 'phone' })
  }
  if (user.email) {
    channels.push({ label: user.email, href: `mailto:${user.email}`, preferred: user.contactMethod === 'email' })
  }
  return channels.sort((a, b) => Number(b.preferred) - Number(a.preferred))
}

const filterChips = computed(() => [
  { key: 'all', label: 'All', count: props.counts.total },
  { key: 'confirmed', label: 'Confirmed', count: props.counts.confirmed },
  { key: 'waitlist', label: 'Waitlist', count: props.counts.waitlist },
  { key: 'cancelled', label: 'Cancelled', count: props.counts.cancelled },
])

function statusTone(status: RsvpStatus) {
  if (status === 'confirmed') return 'success'
  if (status === 'waitlist') return 'warning'
  return 'danger'
}

function formatRsvpedAt(iso: string | null) {
  if (!iso) return '—'
  const d = new Date(iso)
  return d.toLocaleString('en-GB', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

/**
 * Members choose their names, so a cell must never run as a spreadsheet formula. Always quoted,
 * since some spreadsheets split on semicolons.
 */
function csvCell(cell: string) {
  const value = /^[=+\-@\t\r]/.test(cell) ? `'${cell}` : cell
  return `"${value.replace(/"/g, '""')}"`
}

function exportCsv() {
  const rows = [
    ['Name', 'Email', 'Phone', 'Reach by', 'Meal', 'GitHub', 'Status', 'RSVP’ed at', 'Notes'],
    ...props.attendees.map((a) => [
      a.user?.name ?? '',
      a.user?.email ?? '',
      a.user?.phone ?? '',
      a.user?.contactMethod ?? '',
      mealLabel(a.meal) ?? '',
      a.user?.githubUsername ?? '',
      a.status,
      a.rsvpedAt ?? '',
      (a.notes ?? '').replace(/\r?\n/g, ' '),
    ]),
  ]
  const csv = rows
    .map((row) => row.map(csvCell).join(','))
    .join('\n')
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `attendees-${props.event.slug || props.event.id}.csv`
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
}
</script>

<template>
  <Head :title="`Attendees · ${event.title}`" />
  <AdminShell
    :title="event.title"
    description="Who has RSVP'd, when they signed up, and how to reach them."
    :breadcrumbs="[
      { label: 'Admin', href: '/admin' },
      { label: 'Events', href: '/admin/events' },
      { label: event.title, href: `/admin/events/${event.id}/edit` },
      { label: 'Attendees' },
    ]"
  >
    <template #meta>
      <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-verse-600 dark:text-verse-300">
        <span>{{ formatEventDate(event.date) }}</span>
        <span v-if="event.startTime">
          {{ event.startTime
          }}<span v-if="event.endTime"> – {{ event.endTime }}</span>
        </span>
        <span v-if="event.venue">{{ event.venue }}</span>
        <span v-if="event.seatsAvailable !== null" class="text-verse-500 dark:text-verse-300">
          Capacity {{ counts.confirmed }} / {{ event.seatsAvailable }}
        </span>
      </div>
    </template>
    <template #actions>
      <AdminButton :href="`/meetup/${event.slug || event.id}`" variant="secondary">
        View public
      </AdminButton>
      <AdminButton :href="`/admin/events/${event.id}/edit`" variant="secondary">
        Edit event
      </AdminButton>
      <AdminButton
        variant="primary"
        :disabled="!attendees.length"
        @click="exportCsv"
      >
        Export CSV
      </AdminButton>
    </template>

    <section class="mb-6">
      <AdminStatGrid :stats="stats" />
    </section>

    <AdminCard title="RSVP timeline" description="Sign-ups over time, plus event date and capacity." class="mb-6">
      <RsvpTimelineChart
        :rsvped-at-list="activeRsvpedAtList"
        :rsvp-open-at="timeline.rsvpOpenAt"
        :rsvp-close-at="timeline.rsvpCloseAt"
        :event-at="timeline.eventAt"
        :seats-available="event.seatsAvailable"
        bare
      />
    </AdminCard>

    <AdminCard
      title="Catering"
      description="Meal choices of confirmed attendees, to send to the hosts."
      class="mb-6"
    >
      <AdminStatGrid :stats="mealStats" />
    </AdminCard>

    <div class="flex flex-col gap-4 mb-4 lg:flex-row lg:items-center lg:justify-between">
      <AdminFilterChips
        v-model="statusFilter"
        :chips="filterChips"
        aria-label="Filter by RSVP status"
      />
      <div class="lg:w-72">
        <AdminSearchInput
          v-model="search"
          placeholder="Search name, email, phone or GitHub"
          label="Search attendees"
        />
      </div>
    </div>

    <AdminCard :padded="false">
      <AdminTable
        v-if="filtered.length"
        :columns="[
          { label: 'Attendee' },
          { label: 'Contact' },
          { label: 'GitHub' },
          { label: 'Status' },
          { label: 'Meal' },
          { label: 'RSVP’ed at' },
          { label: 'Notes' },
        ]"
      >
        <tr
          v-for="attendee in filtered"
          :key="attendee.rsvpId"
          class="hover:bg-verse-50/50 dark:hover:bg-verse-800/40 transition-colors"
        >
          <td class="px-5 py-3">
            <div class="flex items-center gap-3 min-w-0">
              <AdminAvatar
                :src="attendee.user?.avatarUrl"
                :name="attendee.user?.name ?? '?'"
                size="sm"
              />
              <span class="font-medium text-verse-900 dark:text-verse-50 truncate">
                {{ attendee.user?.name ?? 'Deleted user' }}
              </span>
            </div>
          </td>
          <td class="px-5 py-3 text-sm text-verse-700 dark:text-verse-300">
            <template v-if="attendee.user && (attendee.user.email || attendee.user.phone)">
              <div v-for="channel in contactChannels(attendee.user)" :key="channel.href" class="flex items-center gap-2">
                <a
                  :href="channel.href"
                  target="_blank"
                  rel="noopener noreferrer"
                  :class="channel.preferred ? 'font-medium' : 'text-verse-500 dark:text-verse-400'"
                  class="hover:underline decoration-coral-strong decoration-2 underline-offset-4"
                >{{ channel.label }}</a>
                <AdminBadge v-if="channel.preferred" tone="success">preferred</AdminBadge>
              </div>
            </template>
            <span v-else class="text-verse-400 dark:text-verse-500">—</span>
          </td>
          <td class="px-5 py-3 text-sm text-verse-700 dark:text-verse-300">
            <a
              v-if="attendee.user?.githubUsername"
              :href="`https://github.com/${attendee.user.githubUsername}`"
              target="_blank"
              rel="noopener noreferrer"
              class="hover:underline"
            >@{{ attendee.user.githubUsername }}</a>
            <span v-else class="text-verse-400 dark:text-verse-500">—</span>
          </td>
          <td class="px-5 py-3">
            <AdminBadge :tone="statusTone(attendee.status)" dot>{{ attendee.status }}</AdminBadge>
          </td>
          <td class="px-5 py-3 text-sm text-verse-700 dark:text-verse-300 whitespace-nowrap">
            <span v-if="attendee.meal">{{ mealLabel(attendee.meal) }}</span>
            <span v-else class="text-verse-400 dark:text-verse-500">—</span>
          </td>
          <td class="px-5 py-3 text-sm text-verse-600 dark:text-verse-300 whitespace-nowrap">
            {{ formatRsvpedAt(attendee.rsvpedAt) }}
          </td>
          <td class="px-5 py-3 text-sm text-verse-600 dark:text-verse-300 max-w-xs">
            <span v-if="attendee.notes" class="line-clamp-2">{{ attendee.notes }}</span>
            <span v-else class="text-verse-400 dark:text-verse-500">—</span>
          </td>
        </tr>
      </AdminTable>

      <AdminEmptyState
        v-else
        :title="
          !attendees.length ? 'No RSVPs yet' : 'No attendees match your filters'
        "
        :description="
          !attendees.length
            ? 'Once people RSVP, they will show up here.'
            : 'Try a different filter or clear your search.'
        "
        icon="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8z"
      >
        <template #actions>
          <AdminButton
            v-if="attendees.length && (search || statusFilter !== 'all')"
            variant="secondary"
            @click="
              () => {
                search = ''
                statusFilter = 'all'
              }
            "
          >
            Clear filters
          </AdminButton>
        </template>
      </AdminEmptyState>
    </AdminCard>
  </AdminShell>
</template>
