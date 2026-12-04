import { ADMIN, MEMBER, MEMBER_WITH_PHONE, UPCOMING_EVENT } from '../fixtures.ts'
import {
  test,
  expect,
  client,
  apiLogin,
  apiFetch,
  currentPage,
  prop,
  readInertiaPage,
  uiLogin,
} from './support.ts'

const RSVP = `/api/events/${UPCOMING_EVENT.id}/rsvp`
const STATUS = `${RSVP}/status`

test.describe.configure({ mode: 'serial' })

test.describe('RSVP API', () => {
  test('guests have no RSVP and cannot RSVP', async ({ baseURL }) => {
    const guest = await client(baseURL!)
    expect(await apiFetch(guest, 'GET', STATUS)).toEqual({
      status: 200,
      body: { hasRsvp: false, rsvp: null },
    })

    await guest.get('/login')
    const post = await apiFetch(guest, 'POST', RSVP)
    expect(post.status).toBe(401)
  })

  test('a member without a phone must add one', async ({ baseURL }) => {
    const member = await client(baseURL!)
    await apiLogin(member, MEMBER)

    const missing = await apiFetch(member, 'POST', RSVP)
    expect(missing).toEqual({
      status: 422,
      body: {
        code: 'PHONE_REQUIRED',
        message: 'Please add a phone number before RSVPing so we know you’re a real human.',
        errors: { phone: 'A phone number is required to RSVP.' },
      },
    })

    const invalid = await apiFetch(member, 'POST', RSVP, { phone: 'call me' })
    expect(invalid.status).toBe(422)
  })

  test('first RSVP takes the only seat, the next one is waitlisted', async ({ baseURL }) => {
    const owner = await client(baseURL!)
    await apiLogin(owner, MEMBER_WITH_PHONE)

    const confirmed = await apiFetch(owner, 'POST', RSVP)
    expect(confirmed.status).toBe(201)
    // Adonis leaves `notes` out of a freshly created RSVP (undefined, not null); the
    // frontend never reads it, so the contract here is id, status and createdAt.
    expect(confirmed.body).toMatchObject({
      message: 'You have successfully RSVPd to this event!',
      rsvp: { id: expect.stringMatching(/^[0-9a-f-]{36}$/), status: 'confirmed' },
    })
    expect(Date.parse(confirmed.body.rsvp.createdAt)).not.toBeNaN()

    const duplicate = await apiFetch(owner, 'POST', RSVP)
    expect(duplicate.status).toBe(409)
    expect(duplicate.body.message).toBe('You have already RSVPd to this event.')

    const member = await client(baseURL!)
    await apiLogin(member, MEMBER)
    const waitlisted = await apiFetch(member, 'POST', RSVP, { phone: '+230 5765 4321' })
    expect(waitlisted.status).toBe(201)
    expect(waitlisted.body).toMatchObject({
      message: 'The event is full. You have been added to the waitlist.',
      rsvp: { status: 'waitlist' },
    })

    const status = await apiFetch(member, 'GET', STATUS)
    expect(status.body).toMatchObject({ hasRsvp: true, rsvp: { status: 'waitlist' } })
  })

  test('cancelling frees the seat for the waitlist', async ({ baseURL }) => {
    const owner = await client(baseURL!)
    await apiLogin(owner, MEMBER_WITH_PHONE)
    expect(await apiFetch(owner, 'DELETE', RSVP)).toEqual({
      status: 200,
      body: { message: 'Your RSVP has been cancelled.' },
    })
    expect((await apiFetch(owner, 'GET', STATUS)).body).toEqual({ hasRsvp: false, rsvp: null })

    const member = await client(baseURL!)
    await apiLogin(member, MEMBER)
    expect((await apiFetch(member, 'GET', STATUS)).body).toMatchObject({
      hasRsvp: true,
      rsvp: { status: 'confirmed' },
    })

    const reactivated = await apiFetch(owner, 'POST', RSVP)
    expect(reactivated.status).toBe(200)
    expect(reactivated.body).toMatchObject({
      message: 'Your RSVP has been reactivated.',
      rsvp: { status: 'confirmed' },
    })
  })

  test('cancelling twice or a past meetup is refused', async ({ baseURL, request }) => {
    const member = await client(baseURL!)
    await apiLogin(member, MEMBER)

    const meetups: Array<{ id: string; date: string }> = await (
      await request.get('/api/public/v1/meetups')
    ).json()
    const past = meetups.find((m) => m.date < new Date().toISOString().slice(0, 10))!
    const closed = await apiFetch(member, 'POST', `/api/events/${past.id}/rsvp`, {
      phone: '+230 5765 4321',
    })
    expect(closed).toEqual({
      status: 403,
      body: { message: 'This event is not accepting RSVPs at this time.' },
    })

    const none = await apiFetch(member, 'DELETE', `/api/events/${past.id}/rsvp`)
    expect(none).toEqual({ status: 404, body: { message: 'RSVP not found.' } })
  })
})

test.describe('RSVP on the meetup page', () => {
  test('members see real attendee names, guests see anonymised ones', async ({ page }) => {
    await page.goto(`/meetup/${UPCOMING_EVENT.slug}`)
    const guestView = await currentPage(page)
    expect(prop(guestView, 'rsvpCount')).toBe(2)
    // Ordered by RSVP creation; reactivating keeps the phone owner's original RSVP first.
    expect(prop(guestView, 'attendees')).toEqual([
      { id: 'anon-0', name: 'Parity P.', avatarUrl: null, githubUsername: null },
      { id: 'anon-1', name: 'Parity M.', avatarUrl: null, githubUsername: null },
    ])

    await uiLogin(page, MEMBER)
    await page.goto(`/meetup/${UPCOMING_EVENT.slug}`)
    const memberView = await currentPage(page)
    expect(prop(memberView, 'userRsvp.status')).toBe('confirmed')
    expect(prop(memberView, 'attendees')).toEqual([
      { id: MEMBER_WITH_PHONE.id, name: 'Parity P.', avatarUrl: null, githubUsername: null },
      { id: MEMBER.id, name: 'Parity M.', avatarUrl: null, githubUsername: null },
    ])
    expect(prop(memberView, 'auth.user.hasPhone')).toBe(true)
    await expect(page.getByText("✓ You're in — tap to cancel").first()).toBeVisible()
  })

  test('a member cancels and RSVPs again from the page', async ({ page }) => {
    await uiLogin(page, MEMBER)
    await page.goto(`/meetup/${UPCOMING_EVENT.slug}`)

    await page.getByText("✓ You're in — tap to cancel").first().click()
    await expect(page.getByText('Your RSVP has been cancelled.').first()).toBeVisible()

    // The page offers the waitlist because the seat is taken, but the API reactivates the
    // cancelled RSVP as confirmed without checking seats (current Adonis behaviour).
    await page.getByRole('button', { name: 'Join waitlist' }).first().click()
    await expect(page.getByText('Your RSVP has been reactivated.').first()).toBeVisible()
  })
})

test.describe('RSVPs in the back office', () => {
  test('the attendee roster lists every RSVP with real names', async ({ baseURL }) => {
    const admin = await client(baseURL!)
    await apiLogin(admin, ADMIN)
    const response = await admin.get(`/admin/events/${UPCOMING_EVENT.slug}/attendees`)
    const roster = readInertiaPage(await response.text())
    expect(roster.component).toBe('admin/events/attendees')
    expect(prop(roster, 'counts')).toEqual({ total: 2, confirmed: 2, waitlist: 0, cancelled: 0 })
    // Both RSVPs land in the same second, so their order is a tie.
    const attendees = prop(roster, 'attendees') as Array<{ status: string; user: { email: string } }>
    expect(attendees.map((a) => `${a.status} ${a.user.email}`).sort()).toEqual([
      `confirmed ${MEMBER.email}`,
      `confirmed ${MEMBER_WITH_PHONE.email}`,
    ])
  })
})
