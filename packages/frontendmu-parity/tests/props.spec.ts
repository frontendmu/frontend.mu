/**
 * Prop-level parity: every page's Inertia page object (component, url, props)
 * and SEO head tags must match the reference backend exactly. Runs only when
 * PARITY_REFERENCE names a reference backend.
 */
import type { APIRequestContext } from '@playwright/test'
import { ADMIN, MEMBER_WITH_PHONE, UPCOMING_EVENT } from '../fixtures.ts'
import { test, expect, client, apiLogin, readInertiaPage, readHead, prop } from './support.ts'
import type { Credentials, PublicMeetup } from './support.ts'

const GUEST_PAGES = [
  '/',
  '/meetups',
  '/speakers',
  '/sponsors',
  '/team',
  '/sponsor-us',
  '/about',
  '/community',
  '/branding',
  '/history',
  '/contribute',
  '/code-of-conduct',
  '/coding-guidelines',
  '/api-docs',
  '/privacy',
  '/terms',
  '/login',
  '/register',
  '/login?next=/profile',
  '/definitely-not-a-route',
  '/speaker/00000000-0000-4000-8000-00000000dead',
]

const SIGNED_IN_PAGES = ['/', '/meetups', `/meetup/${UPCOMING_EVENT.slug}`, '/profile']

const JSON_ENDPOINTS = [
  '/api/public/v1/meetups',
  '/api/public/v1/meetups/next',
  `/api/public/v1/meetups/${UPCOMING_EVENT.slug}`,
  `/api/events/${UPCOMING_EVENT.id}/rsvp/status`,
]

/** Rewrites values that legitimately differ between two runs or servers. */
function normalize(value: unknown, origin: string): unknown {
  const json = JSON.stringify(value).split(origin).join('<origin>')
  return JSON.parse(json, (key, v) => {
    if (key === 'csrfToken' && typeof v === 'string' && v.length > 0) return '<csrf>'
    // meetups/show falls back to "now" for the RSVP window when nobody has RSVPd yet.
    if (key === 'rsvpOpenAt' && typeof v === 'string') {
      const age = Math.abs(Date.now() - Date.parse(v))
      if (age < 5 * 60_000) return '<now>'
    }
    return v
  })
}

/**
 * Props where Laravel Go deliberately differs from Adonis because it fixes an
 * Adonis bug; both sides drop them before comparing.
 */
const INTENDED_DIFFERENCES: Array<[RegExp, string]> = [
  // Every page: users' roles come from the roles table; the legacy users.role
  // column is gone.
  [/^/, 'auth.user.role'],
  // Every page: whether the login page offers password resets (Adonis has none).
  [/^/, 'auth.providers.passwordReset'],
  // Every page: email verification and Turnstile, which Adonis lacks.
  [/^/, 'auth.user.mustVerifyEmail'],
  [/^/, 'turnstileSiteKey'],
  // RSVPing asks for a meal and a contact method, not just a phone number.
  [/^/, 'auth.user.hasPhone'],
  [/^\/meetup\//, 'rsvpDetails'],
  [/^\/meetup\//, 'canRsvp'],
  [/^\/profile$/, 'user.mealPreference'],
  [/^\/profile$/, 'user.contactMethod'],
  [/^\/admin\/events\/[^/]+\/attendees$/, 'mealCounts'],
  // Adonis adds up the role counts; Laravel Go counts the users.
  [/^\/admin\/users$/, 'counts.all'],
  // The public RSVP timeline opens on a whole day, so it doesn't reveal when
  // the first member RSVPed.
  [/^\/meetup\//, 'timeline.rsvpOpenAt'],
]

/**
 * Lists Adonis leaves in database order: two sessions of one meetup, or a
 * user's roles, in whatever order the rows come. Laravel Go orders sessions by
 * agenda and roles by id. Both sides sort these by id (`*` walks an array).
 */
const ANY_ORDER: Array<[RegExp, string]> = [
  [/^\/speaker\//, 'sessions'],
  [/^\/admin\/users\/[^/]+\/edit$/, 'user.sessions'],
  [/^\/admin\/users\/[^/]+\/edit$/, 'user.roles'],
  [/^\/admin\/users$/, 'users.*.roles'],
]

function sortById(value: unknown, keys: string[]): void {
  const [key, ...rest] = keys
  if (key === undefined) {
    if (Array.isArray(value)) value.sort((a, b) => String(a.id).localeCompare(String(b.id)))
  } else if (key === '*') {
    if (Array.isArray(value)) for (const item of value) sortById(item, rest)
  } else if (value !== null && typeof value === 'object') {
    sortById((value as Record<string, unknown>)[key], rest)
  }
}

type Side = { api: APIRequestContext; origin: string }

async function sides(
  baseURL: string,
  referenceURL: string,
  credentials?: Credentials
): Promise<[Side, Side]> {
  const subject = { api: await client(baseURL), origin: baseURL }
  const reference = { api: await client(referenceURL), origin: referenceURL }
  if (credentials) {
    await apiLogin(subject.api, credentials)
    await apiLogin(reference.api, credentials)
  }
  return [subject, reference]
}

async function comparePage(path: string, [subject, reference]: [Side, Side]) {
  const [actual, expected] = await Promise.all([subject.api.get(path), reference.api.get(path)])
  expect(actual.status(), `${path} status`).toBe(expected.status())

  const [actualHtml, expectedHtml] = [await actual.text(), await expected.text()]
  const pick = (html: string) => {
    // Laravel Go always adds a `head` prop (its server-rendered head tags); the
    // pages don't read it.
    const { component, url, props } = readInertiaPage(html)
    const { head: _head, ...rest } = props
    const pathname = new URL(path, 'http://x').pathname
    for (const [pattern, dotted] of INTENDED_DIFFERENCES) {
      if (!pattern.test(pathname)) continue
      const keys = dotted.split('.')
      const parent = keys
        .slice(0, -1)
        .reduce<Record<string, unknown> | undefined>((o, k) => o?.[k] as Record<string, unknown> | undefined, rest)
      if (parent) delete parent[keys.at(-1)!]
    }
    for (const [pattern, dotted] of ANY_ORDER) {
      if (pattern.test(pathname)) sortById(rest, dotted.split('.'))
    }
    return { component, url, props: rest }
  }
  expect(normalize(pick(actualHtml), subject.origin), `${path} page object`).toEqual(
    normalize(pick(expectedHtml), reference.origin)
  )
  expect(normalize(readHead(actualHtml), subject.origin), `${path} head`).toEqual(
    normalize(readHead(expectedHtml), reference.origin)
  )
}

async function compareJson(path: string, [subject, reference]: [Side, Side]) {
  const [actual, expected] = await Promise.all([
    subject.api.get(path, { headers: { Accept: 'application/json' } }),
    reference.api.get(path, { headers: { Accept: 'application/json' } }),
  ])
  expect(actual.status(), `${path} status`).toBe(expected.status())
  expect(normalize(await actual.json(), subject.origin), path).toEqual(
    normalize(await expected.json(), reference.origin)
  )
}

test.describe('Inertia props and head tags match the reference backend', () => {
  test.skip(({ referenceURL }) => !referenceURL, 'set PARITY_REFERENCE to compare backends')

  test('guest pages', async ({ baseURL, referenceURL }) => {
    const pair = await sides(baseURL!, referenceURL!)
    for (const path of GUEST_PAGES) await comparePage(path, pair)
  })

  test('every meetup, speaker and sponsor page', async ({ baseURL, referenceURL }) => {
    const pair = await sides(baseURL!, referenceURL!)
    const meetups: PublicMeetup[] = await (
      await pair[1].api.get('/api/public/v1/meetups')
    ).json()

    const speakers = new Set(meetups.flatMap((m) => m.speakers.map((s) => s.id)))
    const sponsors = new Set(meetups.flatMap((m) => m.sponsors.map((s) => s.id)))

    for (const meetup of meetups) await comparePage(`/meetup/${meetup.slug}`, pair)
    for (const id of speakers) await comparePage(`/speaker/${id}`, pair)
    for (const id of sponsors) await comparePage(`/sponsor/${id}`, pair)
  })

  test('pages for a signed-in member', async ({ baseURL, referenceURL }) => {
    const pair = await sides(baseURL!, referenceURL!, MEMBER_WITH_PHONE)
    for (const path of SIGNED_IN_PAGES) await comparePage(path, pair)
  })

  test('pages for an admin', async ({ baseURL, referenceURL }) => {
    const pair = await sides(baseURL!, referenceURL!, ADMIN)
    for (const path of SIGNED_IN_PAGES) await comparePage(path, pair)
  })

  test('back office pages and JSON', async ({ baseURL, referenceURL }) => {
    const pair = await sides(baseURL!, referenceURL!, ADMIN)
    const meetups: PublicMeetup[] = await (await pair[1].api.get('/api/public/v1/meetups')).json()
    const withSessions = meetups.find((m) => m.speakers.length > 0 && m.sponsors.length > 0)!
    const sponsorId = withSessions.sponsors[0].id
    const dashboard = readInertiaPage(await (await pair[1].api.get('/admin')).text())
    const adminId = prop(dashboard, 'auth.user.id') as string
    const sessions = await (await pair[1].api.get(`/admin/events/${withSessions.id}/sessions`)).json()

    for (const path of [
      '/admin',
      '/admin/events',
      '/admin/events?status=draft',
      '/admin/events?status=bogus',
      '/admin/events/create',
      `/admin/events/${UPCOMING_EVENT.id}/edit`,
      `/admin/events/${withSessions.id}/edit`,
      `/admin/events/${UPCOMING_EVENT.slug}/attendees`,
      `/admin/events/${withSessions.slug}/attendees`,
      '/admin/speakers',
      '/admin/speakers/create',
      '/admin/sponsors',
      '/admin/sponsors?status=inactive',
      '/admin/sponsors/create',
      `/admin/sponsors/${sponsorId}/edit`,
      '/admin/users',
      '/admin/users?role=superadmin',
      '/admin/users?search=parity',
      `/admin/users/${adminId}/edit`,
      `/admin/users/${MEMBER_WITH_PHONE.id}/edit`,
      `/admin/users/${withSessions.speakers[0].id}/edit`,
    ]) {
      await comparePage(path, pair)
    }

    for (const path of [
      '/admin/speakers/available',
      '/admin/sponsors/available',
      `/admin/events/${withSessions.id}/sessions`,
      `/admin/sessions/${sessions.sessions[0].id}`,
    ]) {
      await compareJson(path, pair)
    }
  })

  test('JSON endpoints', async ({ baseURL, referenceURL }) => {
    for (const credentials of [undefined, MEMBER_WITH_PHONE]) {
      const pair = await sides(baseURL!, referenceURL!, credentials)
      for (const path of JSON_ENDPOINTS) await compareJson(path, pair)
    }
  })

  test('sitemap.xml', async ({ baseURL, referenceURL }) => {
    const [subject, reference] = await sides(baseURL!, referenceURL!)
    const [actual, expected] = await Promise.all([
      subject.api.get('/sitemap.xml'),
      reference.api.get('/sitemap.xml'),
    ])
    expect((await actual.text()).split(baseURL!).join('<origin>')).toBe(
      (await expected.text()).split(referenceURL!).join('<origin>')
    )
  })
})
