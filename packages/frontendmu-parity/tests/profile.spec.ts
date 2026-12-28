import { PROFILE_MEMBER } from '../fixtures.ts'
import { test, expect, currentPage, prop, uiLogin } from './support.ts'

test.describe('profile', () => {
  test('shows the signed-in user and their RSVPs', async ({ page }) => {
    await uiLogin(page, PROFILE_MEMBER)
    await page.goto('/profile')
    const profile = await currentPage(page)
    expect(profile.component).toBe('profile')
    expect(prop(profile, 'user')).toEqual({
      id: PROFILE_MEMBER.id,
      name: PROFILE_MEMBER.name,
      email: PROFILE_MEMBER.email,
      githubUsername: null,
      avatarUrl: null,
      bio: null,
      linkedinUrl: null,
      twitterUrl: null,
      websiteUrl: null,
      roles: [{ id: expect.any(Number), name: 'member' }],
      phone: null,
      mealPreference: null,
      contactMethod: null,
    })
    expect(prop(profile, 'rsvpMeetups')).toEqual([])
  })

  test('updates the profile', async ({ page }) => {
    await uiLogin(page, PROFILE_MEMBER)
    await page.goto('/profile')

    await page.locator('#name').fill('Parity Renamed')
    await page.locator('#githubUsername').fill('parity-gh')
    await page.locator('#phone').fill('+230 5000 1111')
    await page.locator('#contactMethod').selectOption('phone')
    await page.locator('#mealPreference').selectOption('veg')
    await page.getByRole('button', { name: 'Update Profile' }).click()
    await expect(page.getByText('Profile updated successfully!')).toBeVisible()

    await page.reload()
    const profile = await currentPage(page)
    expect(prop(profile, 'user.name')).toBe('Parity Renamed')
    expect(prop(profile, 'user.githubUsername')).toBe('parity-gh')
    expect(prop(profile, 'user.avatarUrl')).toBe('https://avatars.githubusercontent.com/parity-gh')
    expect(prop(profile, 'user.phone')).toBe('+230 5000 1111')
    expect(prop(profile, 'user.contactMethod')).toBe('phone')
    expect(prop(profile, 'user.mealPreference')).toBe('veg')
  })

  test('a form opened before another change keeps that change', async ({ page }) => {
    await uiLogin(page, PROFILE_MEMBER)
    await page.goto('/profile')
    const other = await page.context().newPage()
    await other.goto('/profile')
    await other.locator('#phone').fill('+230 5000 2222')
    await other.getByRole('button', { name: 'Update Profile' }).click()
    await expect(other.getByText('Profile updated successfully!')).toBeVisible()

    await page.locator('#bio').fill('Written in the first tab')
    await page.getByRole('button', { name: 'Update Profile' }).click()
    await expect(page.getByText('Profile updated successfully!')).toBeVisible()
    await expect(page.locator('#phone')).toHaveValue('+230 5000 2222')

    await page.reload()
    const profile = await currentPage(page)
    expect(prop(profile, 'user.phone')).toBe('+230 5000 2222')
    expect(prop(profile, 'user.bio')).toBe('Written in the first tab')
  })

  test('rejects an invalid phone number', async ({ page }) => {
    await uiLogin(page, PROFILE_MEMBER)
    await page.goto('/profile')
    const before = prop(await currentPage(page), 'user.phone')

    await page.locator('#phone').fill('call me')
    await page.getByRole('button', { name: 'Update Profile' }).click()
    await expect(page.locator('#phone + p.text-red-500')).toBeVisible()

    await page.reload()
    expect(prop(await currentPage(page), 'user.phone')).toBe(before)
  })
})
