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
const MEMBER_PHONE = '+230 5765 4321'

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

  test('an RSVP needs a meal and a way to reach the member', async ({ baseURL }) => {
    const member = await client(baseURL!)
    await apiLogin(member, MEMBER)

    const empty = await apiFetch(member, 'POST', RSVP, {})
    expect(empty.status).toBe(422)
    expect(Object.keys(empty.body.errors).sort()).toEqual(['contactMethod', 'meal'])

    // The member has no phone on their profile, so reaching them by phone needs one.
    const noPhone = await apiFetch(member, 'POST', RSVP, { meal: 'veg', contactMethod: 'phone' })
    expect(noPhone.status).toBe(422)
    expect(Object.keys(noPhone.body.errors)).toEqual(['phone'])

    const invalid = await apiFetch(member, 'POST', RSVP, { meal: 'veg', contactMethod: 'phone', phone: 'call me' })
    expect(invalid.status).toBe(422)
    expect(Object.keys(invalid.body.errors)).toEqual(['phone'])
  })

  test('first RSVP takes the only seat, the next one is waitlisted', async ({ baseURL }) => {
    const owner = await client(baseURL!)
    await apiLogin(owner, MEMBER_WITH_PHONE)

    // The owner's phone is on their profile, so the request may leave it out.
    const details = { meal: 'veg', contactMethod: 'phone' }
    const confirmed = await apiFetch(owner, 'POST', RSVP, details)
    expect(confirmed.status).toBe(201)
    expect(confirmed.body).toMatchObject({
      message: 'You have successfully RSVPd to this event!',
      rsvp: { id: expect.stringMatching(/^[0-9a-f-]{36}$/), status: 'confirmed', meal: 'veg' },
    })
    expect(Date.parse(confirmed.body.rsvp.createdAt)).not.toBeNaN()

    const duplicate = await apiFetch(owner, 'POST', RSVP, details)
    expect(duplicate.status).toBe(409)
    expect(duplicate.body.message).toBe('You have already RSVPd to this event.')

    const member = await client(baseURL!)
    await apiLogin(member, MEMBER)
    const waitlisted = await apiFetch(member, 'POST', RSVP, {
      meal: 'non_veg',
      contactMethod: 'phone',
      phone: MEMBER_PHONE,
    })
    expect(waitlisted.status).toBe(201)
    expect(waitlisted.body).toMatchObject({
      message: 'The event is full. You have been added to the waitlist.',
      rsvp: { status: 'waitlist', meal: 'non_veg' },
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

    // The meetup is full again (the member took the seat), so the reactivated RSVP waits.
    const reactivated = await apiFetch(owner, 'POST', RSVP, { meal: 'veg', contactMethod: 'phone' })
    expect(reactivated.status).toBe(200)
    expect(reactivated.body).toMatchObject({
      message: 'The event is full. You have been added to the waitlist.',
      rsvp: { status: 'waitlist' },
    })
  })

  test('a member changes their RSVP details', async ({ baseURL }) => {
    const member = await client(baseURL!)
    await apiLogin(member, MEMBER)

    const changed = await apiFetch(member, 'PATCH', RSVP, { meal: 'no_food', contactMethod: 'email' })
    expect(changed.status).toBe(200)
    expect(changed.body).toMatchObject({
      message: 'Your RSVP details have been updated.',
      rsvp: { status: 'confirmed', meal: 'no_food' },
    })

    const back = await apiFetch(member, 'PATCH', RSVP, { meal: 'non_veg', contactMethod: 'phone' })
    expect(back.body.rsvp.meal).toBe('non_veg')
  })

  test('cancelling twice or a past meetup is refused', async ({ baseURL, request }) => {
    const member = await client(baseURL!)
    await apiLogin(member, MEMBER)

    const meetups: Array<{ id: string; date: string }> = await (
      await request.get('/api/public/v1/meetups')
    ).json()
    const past = meetups.find((m) => m.date < new Date().toISOString().slice(0, 10))!
    const closed = await apiFetch(member, 'POST', `/api/events/${past.id}/rsvp`, {
      meal: 'veg',
      contactMethod: 'email',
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
  test('members see real attendee names and their saved details', async ({ page }) => {
    await page.goto(`/meetup/${UPCOMING_EVENT.slug}`)
    const guestView = await currentPage(page)
    expect(prop(guestView, 'rsvpCount')).toBe(1)
    expect(prop(guestView, 'attendees')).toEqual([
      { id: 'anon-0', name: initialled(MEMBER.name), avatarUrl: null, githubUsername: null },
    ])
    expect(prop(guestView, 'rsvpDetails')).toBeNull()

    await uiLogin(page, MEMBER)
    await page.goto(`/meetup/${UPCOMING_EVENT.slug}`)
    const memberView = await currentPage(page)
    expect(prop(memberView, 'userRsvp.status')).toBe('confirmed')
    expect(prop(memberView, 'attendees')).toEqual([
      { id: MEMBER.id, name: initialled(MEMBER.name), avatarUrl: null, githubUsername: null },
    ])
    expect(prop(memberView, 'rsvpDetails')).toEqual({
      meal: 'non_veg',
      contactMethod: 'phone',
      phone: MEMBER_PHONE,
      email: MEMBER.email,
    })
    await expect(page.getByText("✓ You're in — tap to cancel").first()).toBeVisible()
    await expect(page.getByText(`Non-veg · WhatsApp ${MEMBER_PHONE}`).first()).toBeVisible()
  })

  test('a member cancels and RSVPs again through the details dialog', async ({ page }) => {
    await uiLogin(page, MEMBER)
    await page.goto(`/meetup/${UPCOMING_EVENT.slug}`)

    await page.getByText("✓ You're in — tap to cancel").first().click()
    await expect(page.getByText('Your RSVP has been cancelled.').first()).toBeVisible()

    // The phone owner was promoted from the waitlist, so the page offers the waitlist.
    await page.getByRole('button', { name: 'Join waitlist' }).first().click()
    const dialog = page.getByRole('dialog', { name: 'Before you RSVP' })
    await expect(dialog.getByRole('radio', { name: 'Non-veg' })).toBeChecked()
    await expect(dialog.getByRole('radio', { name: /Phone/ })).toBeChecked()
    await expect(dialog.getByLabel('Phone number')).toHaveValue(MEMBER_PHONE)

    // Escape closes it and gives focus back; it opens again with the same answers.
    await page.keyboard.press('Escape')
    await expect(dialog).toBeHidden()
    const opener = page.getByRole('button', { name: 'Join waitlist' }).first()
    await expect(opener).toBeFocused()

    // Every answer and the button stay reachable on a phone held sideways.
    await page.setViewportSize({ width: 667, height: 331 })
    await opener.click()
    await dialog.getByText('Veg', { exact: true }).click()
    await dialog.getByRole('button', { name: 'Join waitlist' }).click()
    await expect(page.getByText('The event is full. You have been added to the waitlist.').first()).toBeVisible()
  })
})

test.describe('RSVPs in the back office', () => {
  test('the attendee roster lists every RSVP with meals and contact details', async ({ baseURL }) => {
    const admin = await client(baseURL!)
    await apiLogin(admin, ADMIN)
    const response = await admin.get(`/admin/events/${UPCOMING_EVENT.slug}/attendees`)
    const roster = readInertiaPage(await response.text())
    expect(roster.component).toBe('admin/events/attendees')
    // The phone owner got the seat back when the member cancelled, and the member waits.
    expect(prop(roster, 'counts')).toEqual({ total: 2, confirmed: 1, waitlist: 1, cancelled: 0 })
    expect(prop(roster, 'mealCounts')).toEqual({ veg: 1, non_veg: 0, no_food: 0, unanswered: 0 })
    // Both RSVPs land in the same second, so their order is a tie.
    const attendees = prop(roster, 'attendees') as Array<{
      status: string
      meal: string
      user: { email: string; phone: string; contactMethod: string }
    }>
    expect(attendees.map((a) => `${a.status} ${a.meal} ${a.user.email} ${a.user.contactMethod} ${a.user.phone}`).sort()).toEqual(
      [
        `confirmed veg ${MEMBER_WITH_PHONE.email} phone ${MEMBER_WITH_PHONE.phone}`,
        `waitlist veg ${MEMBER.email} phone ${MEMBER_PHONE}`,
      ].sort()
    )
  })
})
