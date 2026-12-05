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

// Laravel Go fixed Adonis's reactivation bug (a cancelled RSVP came back as
// confirmed even when the meetup was full), so these flows diverge there.
const GO = (process.env.PARITY_TARGET ?? 'adonis') === 'go'

/** "Parity Phoneowner" → "Parity P.", as meetup pages show attendees. */
const initialled = (name: string) => {
  const [first, last] = name.split(' ')
  return `${first} ${last[0]}.`
}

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

    // The meetup is full again (the member took the seat). Laravel Go waitlists
    // the reactivated RSVP; Adonis confirms it without checking seats.
    const reactivated = await apiFetch(owner, 'POST', RSVP)
    expect(reactivated.status).toBe(200)
    expect(reactivated.body).toMatchObject(
      GO
        ? { message: 'The event is full. You have been added to the waitlist.', rsvp: { status: 'waitlist' } }
        : { message: 'Your RSVP has been reactivated.', rsvp: { status: 'confirmed' } }
    )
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
    // Confirmed RSVPs in creation order: the waitlisted phone owner only on Adonis.
    const confirmed = GO ? [MEMBER] : [MEMBER_WITH_PHONE, MEMBER]
    await page.goto(`/meetup/${UPCOMING_EVENT.slug}`)
    const guestView = await currentPage(page)
    expect(prop(guestView, 'rsvpCount')).toBe(confirmed.length)
    expect(prop(guestView, 'attendees')).toEqual(
      confirmed.map((user, i) => ({ id: `anon-${i}`, name: initialled(user.name), avatarUrl: null, githubUsername: null }))
    )

    await uiLogin(page, MEMBER)
    await page.goto(`/meetup/${UPCOMING_EVENT.slug}`)
    const memberView = await currentPage(page)
    expect(prop(memberView, 'userRsvp.status')).toBe('confirmed')
    expect(prop(memberView, 'attendees')).toEqual(
      confirmed.map((user) => ({ id: user.id, name: initialled(user.name), avatarUrl: null, githubUsername: null }))
    )
    expect(prop(memberView, 'auth.user.hasPhone')).toBe(true)
    await expect(page.getByText("✓ You're in — tap to cancel").first()).toBeVisible()
  })

  test('a member cancels and RSVPs again from the page', async ({ page }) => {
    await uiLogin(page, MEMBER)
    await page.goto(`/meetup/${UPCOMING_EVENT.slug}`)

    await page.getByText("✓ You're in — tap to cancel").first().click()
    await expect(page.getByText('Your RSVP has been cancelled.').first()).toBeVisible()

    // The seat is taken again (on Laravel Go the phone owner was promoted from
    // the waitlist), so the page offers the waitlist. Adonis reactivates the
    // cancelled RSVP as confirmed anyway.
    await page.getByRole('button', { name: 'Join waitlist' }).first().click()
    await expect(
      page.getByText(GO ? 'The event is full. You have been added to the waitlist.' : 'Your RSVP has been reactivated.').first()
    ).toBeVisible()
  })
})

test.describe('RSVPs in the back office', () => {
  test('the attendee roster lists every RSVP with real names', async ({ baseURL }) => {
    const admin = await client(baseURL!)
    await apiLogin(admin, ADMIN)
    const response = await admin.get(`/admin/events/${UPCOMING_EVENT.slug}/attendees`)
    const roster = readInertiaPage(await response.text())
    expect(roster.component).toBe('admin/events/attendees')
    // Laravel Go: the phone owner got the seat back when the member cancelled,
    // and the member waits. Adonis confirms both.
    const expected = GO
      ? [`confirmed ${MEMBER_WITH_PHONE.email}`, `waitlist ${MEMBER.email}`]
      : [`confirmed ${MEMBER.email}`, `confirmed ${MEMBER_WITH_PHONE.email}`]
    expect(prop(roster, 'counts')).toEqual({ total: 2, confirmed: GO ? 1 : 2, waitlist: GO ? 1 : 0, cancelled: 0 })
    // Both RSVPs land in the same second, so their order is a tie.
    const attendees = prop(roster, 'attendees') as Array<{ status: string; user: { email: string } }>
    expect(attendees.map((a) => `${a.status} ${a.user.email}`).sort()).toEqual(expected.sort())
  })
})
