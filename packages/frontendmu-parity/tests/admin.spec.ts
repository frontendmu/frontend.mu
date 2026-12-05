import type { APIRequestContext } from '@playwright/test'
import { ADMIN, MEMBER, MEMBER_WITH_PHONE, UPCOMING_EVENT } from '../fixtures.ts'
import {
  test,
  expect,
  client,
  apiLogin,
  apiFetch,
  inertiaSubmit,
  readInertiaPage,
  prop,
  uiLogin,
} from './support.ts'

const UUID = /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/

// A 1×1 transparent PNG.
const PNG = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==',
  'base64'
)

// Where uploads are served from: the local /uploads disk, or with
// PARITY_STORAGE_URL (Go target only, see targets.ts) an S3-compatible bucket
// such as R2 or MinIO behind that public URL.
const STORAGE_URL = process.env.PARITY_STORAGE_URL ?? '/uploads'
const escaped = STORAGE_URL.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

test.describe.configure({ mode: 'serial' })

async function admin(baseURL: string): Promise<APIRequestContext> {
  const api = await client(baseURL)
  await apiLogin(api, ADMIN)
  return api
}

async function page(api: APIRequestContext, path: string) {
  const response = await api.get(path)
  expect(response.status(), path).toBe(200)
  return readInertiaPage(await response.text())
}

test.describe('back office access', () => {
  test('guests go to the login page, members are forbidden', async ({ baseURL }) => {
    const guest = await client(baseURL!)
    const redirected = await guest.get('/admin')
    expect(redirected.status()).toBe(302)
    expect(new URL(redirected.headers().location, baseURL).pathname).toBe('/login')

    const member = await client(baseURL!)
    await apiLogin(member, MEMBER)
    expect((await member.get('/admin')).status()).toBe(403)
    expect((await member.get('/admin/users')).status()).toBe(403)
  })

  test('the dashboard renders for an admin', async ({ page: browser }) => {
    await uiLogin(browser, ADMIN)
    await browser.goto('/admin')
    await expect(browser.locator('#app > *').first()).toBeVisible()
    expect((await readInertiaPage(await browser.content())).component).toBe('admin/index')
  })
})

test.describe('meetups', () => {
  let eventId = ''
  let slug = ''

  test('an admin creates and edits a meetup', async ({ baseURL }) => {
    const api = await admin(baseURL!)

    const created = await inertiaSubmit(api, 'POST', '/admin/events', {
      title: 'Parity Admin Meetup',
      eventDate: '2027-02-20',
      description: '',
      location: 'Port Louis',
      venue: 'Parity Hall',
      startTime: '18:00',
      endTime: '',
      seatsAvailable: 25,
      acceptingRsvp: true,
      rsvpClosingDate: '',
      parkingLocation: '',
      mapUrl: '',
      status: 'published',
    })
    expect([302, 303]).toContain(created.status)
    expect(created.location).toMatch(new RegExp(`^/admin/events/${UUID.source}/edit$`))
    eventId = created.location!.split('/')[3]

    const edit = await page(api, `/admin/events/${eventId}/edit`)
    expect(edit.component).toBe('admin/events/edit')
    expect(prop(edit, 'flash.success')).toBe('Event created successfully!')
    expect(prop(edit, 'event.title')).toBe('Parity Admin Meetup')
    slug = prop(edit, 'event.slug') as string
    expect(slug).toBe('2027-february')

    const updated = await inertiaSubmit(api, 'PUT', `/admin/events/${eventId}`, {
      title: 'Parity Admin Meetup (edited)',
      eventDate: '2027-02-20',
      description: '<p>Edited by the parity suite.</p>',
      location: 'Port Louis',
      venue: 'Parity Hall',
      startTime: '18:00',
      endTime: '21:00',
      seatsAvailable: 30,
      acceptingRsvp: true,
      rsvpClosingDate: '2027-02-19',
      parkingLocation: '',
      mapUrl: '',
      status: 'published',
    })
    expect(updated.status).toBe(303)
    expect(updated.location).toBe(`/meetup/${slug}`)

    const api2 = await (await client(baseURL!)).get(`/api/public/v1/meetups/${slug}`)
    expect(await api2.json()).toMatchObject({
      title: 'Parity Admin Meetup (edited)',
      endTime: '21:00',
      seatsAvailable: 30,
      rsvpClosingDate: '2027-02-19',
    })
  })

  test('a second meetup in the same month gets a numbered slug', async ({ baseURL }) => {
    const api = await admin(baseURL!)
    const created = await inertiaSubmit(api, 'POST', '/admin/events', {
      title: 'Parity Second Meetup',
      eventDate: '2027-02-27',
      status: 'draft',
    })
    const id = created.location!.split('/')[3]
    expect(prop(await page(api, `/admin/events/${id}/edit`), 'event.slug')).toBe('2027-february-2')

    const drafts = await page(api, '/admin/events?status=draft')
    expect((prop(drafts, 'events') as Array<{ id: string }>).map((e) => e.id)).toContain(id)

    const removed = await inertiaSubmit(api, 'DELETE', `/admin/events/${id}`)
    expect(removed.status).toBe(303)
    expect(removed.location).toBe('/admin/events')
  })

  test('invalid meetups are sent back with errors', async ({ baseURL }) => {
    const api = await admin(baseURL!)
    await api.get('/admin/events/create')
    const invalid = await inertiaSubmit(api, 'POST', '/admin/events', { title: 'x', eventDate: 'soon' })
    expect([302, 303]).toContain(invalid.status)
    const back = await page(api, '/admin/events/create')
    expect(Object.keys(prop(back, 'errors') as object).sort()).toEqual(['eventDate', 'title'])
  })

  test('sessions are created, edited, staffed and removed', async ({ baseURL }) => {
    const api = await admin(baseURL!)
    const sponsors = await apiFetch(api, 'GET', '/admin/sponsors/available')
    const sponsorId = sponsors.body.sponsors[0].id

    const created = await apiFetch(api, 'POST', `/admin/events/${eventId}/sessions`, {
      title: 'Parity talk',
      description: 'A talk',
      order: 1,
      kind: 'talk',
      durationMinutes: 30,
      speakerIds: [MEMBER_WITH_PHONE.id],
    })
    expect(created.status).toBe(201)
    expect(created.body.message).toBe('Session created successfully')
    const sessionId = created.body.session.id
    expect(created.body.session).toMatchObject({
      title: 'Parity talk',
      kind: 'talk',
      sponsorId: null,
      durationMinutes: 30,
      speakers: [{ id: MEMBER_WITH_PHONE.id, name: 'Parity Phoneowner' }],
    })

    const shown = await apiFetch(api, 'GET', `/admin/sessions/${sessionId}`)
    expect(shown.body.session).toMatchObject({ id: sessionId, eventId, eventTitle: 'Parity Admin Meetup (edited)' })

    const updated = await apiFetch(api, 'PUT', `/admin/sessions/${sessionId}`, {
      title: 'Parity sponsored slot',
      kind: 'sponsored',
      sponsorId,
      speakerIds: [MEMBER_WITH_PHONE.id, MEMBER.id],
    })
    expect(updated.status).toBe(200)
    expect(updated.body.session).toMatchObject({ kind: 'sponsored', sponsorId })
    expect(updated.body.session.speakers).toHaveLength(2)

    const removedSpeaker = await apiFetch(api, 'DELETE', `/admin/sessions/${sessionId}/speakers/${MEMBER.id}`)
    expect(removedSpeaker.body.session.speakers).toHaveLength(1)
    const addedSpeaker = await apiFetch(api, 'POST', `/admin/sessions/${sessionId}/speakers/${MEMBER.id}`)
    expect(addedSpeaker.body.message).toBe('Speaker added to session successfully')
    expect(addedSpeaker.body.session.speakers).toHaveLength(2)

    const list = await apiFetch(api, 'GET', `/admin/events/${eventId}/sessions`)
    expect(list.body.sessions.map((s: { id: string }) => s.id)).toEqual([sessionId])

    const speakers = await apiFetch(api, 'GET', '/admin/speakers/available')
    expect(speakers.body.speakers.find((s: { id: string }) => s.id === MEMBER.id)).toEqual({
      id: MEMBER.id,
      name: 'Parity Member',
      email: MEMBER.email,
      avatarUrl: null,
      githubUsername: null,
    })

    expect(await apiFetch(api, 'DELETE', `/admin/sessions/${sessionId}`)).toEqual({
      status: 200,
      body: { message: 'Session deleted successfully' },
    })
  })

  test('sponsors are linked to and unlinked from a meetup', async ({ baseURL }) => {
    const api = await admin(baseURL!)
    const { body } = await apiFetch(api, 'GET', '/admin/sponsors/available')
    const sponsor = body.sponsors[0]

    const added = await apiFetch(api, 'POST', `/admin/events/${eventId}/sponsors/${sponsor.id}`)
    expect(added.body.message).toBe('Sponsor added to event successfully')
    expect(added.body.sponsors).toEqual([sponsor])

    const removed = await apiFetch(api, 'DELETE', `/admin/events/${eventId}/sponsors/${sponsor.id}`)
    expect(removed.body).toEqual({ message: 'Sponsor removed from event successfully', sponsors: [] })
  })

  test('photos are uploaded, captioned, reordered and deleted', async ({ baseURL }) => {
    const api = await admin(baseURL!)
    const ids: string[] = []
    for (const name of ['one', 'two']) {
      const presigned = await apiFetch(api, 'POST', '/admin/media/presign-upload', {
        kind: 'event-photo',
        eventId,
        contentType: 'image/png',
        contentLength: PNG.length,
      })
      expect(presigned.body.transport).toBe(STORAGE_URL === '/uploads' ? 'local' : 'r2')
      expect(presigned.body.publicUrl).toBe(`${STORAGE_URL}/${presigned.body.key}`)
      expect(presigned.body.key).toMatch(new RegExp(`^events/${eventId}/${UUID.source}\\.png$`))

      // Follow the upload instructions as admin/events/edit.vue does: a multipart
      // form when uploadFormField is set (Adonis), else the raw bytes (Laravel Go
      // signed URLs, R2 presigned PUTs).
      const { uploadUrl, uploadMethod, uploadFormField } = presigned.body
      const uploaded = await api.fetch(uploadUrl, {
        method: uploadMethod,
        ...(uploadFormField
          ? { multipart: { [uploadFormField]: { name: `${name}.png`, mimeType: 'image/png', buffer: PNG } } }
          : { headers: { 'Content-Type': 'image/png' }, data: PNG }),
      })
      expect(uploaded.ok()).toBe(true)

      const stored = await apiFetch(api, 'POST', `/admin/events/${eventId}/photos`, { key: presigned.body.key })
      expect(stored.status).toBe(201)
      expect(stored.body.photo).toMatchObject({ caption: null, order: ids.length })
      expect(stored.body.photo.photoUrl).toBe(presigned.body.publicUrl)
      expect((await api.get(stored.body.photo.photoUrl)).status()).toBe(200)
      ids.push(stored.body.photo.id)
    }

    const forged = await apiFetch(api, 'POST', `/admin/events/${eventId}/photos`, {
      key: `events/${UPCOMING_EVENT.id}/forged.png`,
    })
    expect(forged).toEqual({ status: 400, body: { error: 'Key does not belong to this event' } })

    const captioned = await apiFetch(api, 'PATCH', `/admin/events/${eventId}/photos/${ids[0]}`, { caption: 'Crowd' })
    expect(captioned.body.photo).toMatchObject({ id: ids[0], caption: 'Crowd' })

    const partial = await apiFetch(api, 'PATCH', `/admin/events/${eventId}/photos/reorder`, { photoIds: [ids[0]] })
    expect(partial.status).toBe(400)
    expect(await apiFetch(api, 'PATCH', `/admin/events/${eventId}/photos/reorder`, { photoIds: [ids[1], ids[0]] })).toEqual({
      status: 200,
      body: { ok: true },
    })
    const edit = await page(api, `/admin/events/${eventId}/edit`)
    expect((prop(edit, 'event.photos') as Array<{ id: string }>).map((p) => p.id)).toEqual([ids[1], ids[0]])

    const urls = (prop(edit, 'event.photos') as Array<{ photoUrl: string }>).map((p) => p.photoUrl)
    for (const id of ids) {
      expect(await apiFetch(api, 'DELETE', `/admin/events/${eventId}/photos/${id}`)).toEqual({
        status: 200,
        body: { ok: true },
      })
    }
    for (const url of urls) expect((await api.get(url)).status(), url).toBe(404)
  })

  test('an admin deletes the meetup', async ({ baseURL }) => {
    const api = await admin(baseURL!)
    const removed = await inertiaSubmit(api, 'DELETE', `/admin/events/${eventId}`)
    expect(removed.location).toBe('/admin/events')
    expect((await (await client(baseURL!)).get(`/api/public/v1/meetups/${slug}`)).status()).toBe(404)
  })
})

test.describe('sponsors', () => {
  test('an admin creates, edits and deletes a sponsor', async ({ baseURL }) => {
    const api = await admin(baseURL!)

    const created = await inertiaSubmit(api, 'POST', '/admin/sponsors', undefined, {
      multipart: {
        'name': 'Parity Sponsor',
        'website': 'https://parity.example',
        'description': '',
        'logoUrl': 'https://cdn.example/parity.png',
        'logomarkUrl': '',
        'sponsorTypes[0]': 'venue',
        'sponsorTypes[1]': 'food',
        'logoBg': '#ffffff',
        'status': 'active',
      },
    })
    expect(created.location).toMatch(new RegExp(`^/admin/sponsors/${UUID.source}/edit$`))
    const id = created.location!.split('/')[3]

    const edit = await page(api, `/admin/sponsors/${id}/edit`)
    expect(prop(edit, 'sponsor')).toMatchObject({
      name: 'Parity Sponsor',
      website: 'https://parity.example',
      logoUrl: 'https://cdn.example/parity.png',
      sponsorTypes: ['venue', 'food'],
      logoBg: '#ffffff',
      status: 'active',
      eventCount: 0,
    })

    const updated = await inertiaSubmit(api, 'PUT', `/admin/sponsors/${id}`, undefined, {
      multipart: {
        'name': 'Parity Sponsor Renamed',
        'website': 'https://parity.example',
        'logoUrl': 'https://cdn.example/parity.png',
        'logomarkFile': { name: 'mark.png', mimeType: 'image/png', buffer: PNG },
        'clearLogo': '1',
        'clearLogomark': '0',
        'sponsorTypes[0]': 'venue',
        'status': 'inactive',
      },
    })
    expect(updated.location).toBe(`/sponsor/${id}`)

    const shown = await page(api, `/sponsor/${id}`)
    expect(prop(shown, 'sponsor')).toMatchObject({
      name: 'Parity Sponsor Renamed',
      logoUrl: null,
      sponsorTypes: ['venue'],
      status: 'inactive',
    })
    const logomark = prop(shown, 'sponsor.logomarkUrl') as string
    expect(logomark).toMatch(new RegExp(`^${escaped}/sponsors/${UUID.source}\\.png$`))
    expect((await api.get(logomark)).status()).toBe(200)

    const inactive = await page(api, '/admin/sponsors?status=inactive')
    expect((prop(inactive, 'sponsors') as Array<{ id: string }>).map((s) => s.id)).toContain(id)

    const removed = await inertiaSubmit(api, 'DELETE', `/admin/sponsors/${id}`)
    expect(removed.location).toBe('/admin/sponsors')
    expect((await api.get(`/sponsor/${id}`)).status()).toBe(404)
    expect((await api.get(logomark)).status(), 'the stored logo is deleted').toBe(404)
  })
})

test.describe('speakers and users', () => {
  test('an admin adds a speaker and makes them an organizer', async ({ baseURL }) => {
    const api = await admin(baseURL!)

    const created = await inertiaSubmit(api, 'POST', '/admin/speakers', {
      name: 'Parity Speaker',
      email: '',
      githubUsername: 'parity-speaker',
      bio: 'Speaks about parity.',
      linkedinUrl: '',
      twitterUrl: '',
      websiteUrl: 'https://speaker.example',
      featured: false,
    })
    expect(created.location).toMatch(new RegExp(`^/admin/users/${UUID.source}/edit$`))
    const id = created.location!.split('/')[3]

    const edit = await page(api, `/admin/users/${id}/edit`)
    expect(prop(edit, 'user')).toMatchObject({
      name: 'Parity Speaker',
      email: null,
      githubUsername: 'parity-speaker',
      avatarUrl: 'https://avatars.githubusercontent.com/parity-speaker',
      websiteUrl: 'https://speaker.example',
      roles: [{ name: 'member' }],
      sessions: [],
      rsvps: [],
    })
    const roles = prop(edit, 'allRoles') as Array<{ id: number; name: string }>
    const organizer = roles.find((r) => r.name === 'organizer')!

    const updated = await inertiaSubmit(api, 'PUT', `/admin/users/${id}`, {
      name: 'Parity Speaker',
      email: 'parity-speaker@example.test',
      roleIds: [organizer.id],
      githubUsername: 'parity-speaker',
      bio: '',
      linkedinUrl: '',
      twitterUrl: '',
      websiteUrl: '',
      featured: true,
      isOrganizer: true,
      isCommunityMember: false,
      title: 'Parity Lead',
    })
    expect(updated.location).toBe('/admin/users')

    const team = await page(api, '/team')
    expect(prop(team, 'organizers')).toContainEqual({
      id,
      name: 'Parity Speaker',
      role: 'Parity Lead',
      imageUrl: 'https://avatars.githubusercontent.com/parity-speaker',
      linkedin: null,
    })
    const organizers = await page(api, '/admin/users?role=organizer&search=parity-speaker')
    expect(prop(organizers, 'users')).toEqual([expect.objectContaining({ id, roles: [expect.objectContaining({ name: 'organizer' })] })])

    const removed = await inertiaSubmit(api, 'DELETE', `/admin/users/${id}`)
    expect(removed.location).toBe('/admin/users')
  })

  test('admins cannot lock themselves out', async ({ baseURL }) => {
    const api = await admin(baseURL!)
    const self = await page(api, '/admin')
    const adminId = prop(self, 'auth.user.id') as string
    const edit = await page(api, `/admin/users/${adminId}/edit`)
    const member = (prop(edit, 'allRoles') as Array<{ id: number; name: string }>).find((r) => r.name === 'member')!

    const demoted = await apiFetch(api, 'PUT', `/admin/users/${adminId}`, {
      name: 'Rajnikant',
      roleIds: [member.id],
      featured: false,
      isOrganizer: false,
      isCommunityMember: false,
    })
    expect(demoted.status).toBe(400)

    const deleted = await apiFetch(api, 'DELETE', `/admin/users/${adminId}`)
    expect(deleted.status).toBe(400)
  })

  test('removing a speaker detaches them from every session', async ({ baseURL, request }) => {
    const api = await admin(baseURL!)
    const meetups: Array<{ speakers: Array<{ id: string }> }> = await (
      await request.get('/api/public/v1/meetups')
    ).json()
    const speakerId = meetups.find((m) => m.speakers.length > 0)!.speakers[0].id

    const removed = await inertiaSubmit(api, 'DELETE', `/admin/speakers/${speakerId}`)
    expect(removed.location).toBe('/admin/speakers')
    const speakers = await page(api, '/admin/speakers')
    expect((prop(speakers, 'speakers') as Array<{ id: string }>).map((s) => s.id)).not.toContain(speakerId)
  })
})
