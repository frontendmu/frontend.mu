import { MEMBER } from '../fixtures.ts'
import { test, expect, client, currentPage, prop, uiLogin, xsrfToken } from './support.ts'

const GO = process.env.PARITY_TARGET === 'go'

test.describe('session login', () => {
  test('wrong credentials show an error on the login page', async ({ page }) => {
    await page.goto('/login')
    await page.locator('input[name="email"]').fill(MEMBER.email)
    await page.locator('input[name="password"]').fill('not-the-password')
    await page.locator('form[action="/login"] button[type="submit"]').click()

    await expect(page).toHaveURL(/\/login$/)
    await expect(page.getByText('Invalid credentials')).toBeVisible()
    if (GO) await expect(page.locator('input[name="email"]')).toHaveValue(MEMBER.email)
  })

  test('a member logs in and out', async ({ page }) => {
    await uiLogin(page, MEMBER)
    await expect(page).toHaveURL(/\/$/)
    // The page login leads to knows the member, before any reload.
    await expect(page.getByRole('button', { name: 'Logout' }).first()).toBeVisible()
    await page.reload()
    const home = await currentPage(page)
    expect(prop(home, 'auth.isAuthenticated')).toBe(true)
    expect(prop(home, 'auth.user.email')).toBe(MEMBER.email)
    expect(prop(home, 'auth.user.roles')).toEqual([{ id: expect.any(Number), name: 'member' }])

    await page.getByRole('button', { name: 'Logout' }).first().click()
    await expect(page.getByText('You have been logged out.')).toBeVisible()
    await page.reload()
    expect(prop(await currentPage(page), 'auth.isAuthenticated')).toBe(false)
  })

  test('login returns to a safe next path only', async ({ page, baseURL }) => {
    await page.goto('/login?next=/profile')
    await page.locator('input[name="email"]').fill(MEMBER.email)
    await page.locator('input[name="password"]').fill(MEMBER.password)
    await page.locator('form[action="/login"] button[type="submit"]').click()
    await expect(page).toHaveURL(/\/profile$/)

    await page.getByRole('button', { name: 'Logout' }).first().click()
    await expect(page.getByText('You have been logged out.')).toBeVisible()

    await page.goto('/login?next=//evil.example.com')
    await page.locator('input[name="email"]').fill(MEMBER.email)
    await page.locator('input[name="password"]').fill(MEMBER.password)
    await page.locator('form[action="/login"] button[type="submit"]').click()
    await expect(page).toHaveURL(new URL('/', baseURL).href)
  })

  test('a guest sent to /login from /profile lands where the backend sends them', async ({ page, baseURL }) => {
    // Adonis's auth middleware doesn't remember the intended URL, so login goes
    // home; Laravel Go returns to /profile (and to a verification link).
    await page.goto('/profile')
    await expect(page).toHaveURL(/\/login$/)
    await page.locator('input[name="email"]').fill(MEMBER.email)
    await page.locator('input[name="password"]').fill(MEMBER.password)
    await page.locator('form[action="/login"] button[type="submit"]').click()
    await expect(page).toHaveURL(new URL(GO ? '/profile' : '/', baseURL).href)
  })
})

test.describe('registration', () => {
  test('a visitor registers and becomes a signed-in member', async ({ page, baseURL }) => {
    const email = `parity-new-${Date.now()}@example.test`
    await page.goto('/register')
    await page.locator('input[name="name"]').fill('Parity Newcomer')
    await page.locator('input[name="email"]').fill(email)
    await page.locator('input[name="password"]').fill('newcomer-pass-1234')
    await page.locator('input[name="confirm_password"]').fill('newcomer-pass-1234')
    await page.locator('form[action="/register"] button[type="submit"]').click()

    await expect(page).toHaveURL(new URL('/', baseURL).href)
    await expect(page.getByText('Account created successfully!')).toBeVisible()
    await page.reload()
    const home = await currentPage(page)
    expect(prop(home, 'auth.user.email')).toBe(email)
    expect(prop(home, 'auth.user.roles')).toEqual([{ id: expect.any(Number), name: 'member' }])

    // The new password works for the next login.
    await page.getByRole('button', { name: 'Logout' }).first().click()
    await expect(page.getByText('You have been logged out.')).toBeVisible()
    await uiLogin(page, { email, password: 'newcomer-pass-1234' })
    await page.reload()
    expect(prop(await currentPage(page), 'auth.user.email')).toBe(email)
  })

  test('an email that already has an account is refused', async ({ page }) => {
    await page.goto('/register')
    await page.locator('input[name="name"]').fill('Someone Else')
    await page.locator('input[name="email"]').fill(MEMBER.email)
    await page.locator('input[name="password"]').fill('someone-pass-1234')
    await page.locator('input[name="confirm_password"]').fill('someone-pass-1234')
    await page.locator('form[action="/register"] button[type="submit"]').click()

    await expect(page).toHaveURL(/\/register$/)
    // Adonis flashes "Unable to create account…" with flashErrors, which its Inertia
    // middleware never shares, so the page shows no message. Only assert the refusal.
    // Laravel Go says why, and keeps what the visitor typed.
    if (GO) {
      await expect(page.getByRole('alert')).toContainText('Unable to create account')
      await expect(page.locator('input[name="name"]')).toHaveValue('Someone Else')
      await expect(page.locator('input[name="email"]')).toHaveValue(MEMBER.email)
    }
    await page.reload()
    expect(prop(await currentPage(page), 'auth.isAuthenticated')).toBe(false)
  })

  test('mismatched passwords are refused', async ({ baseURL }) => {
    const api = await client(baseURL!)
    await api.get('/register')
    const response = await api.post('/register', {
      form: {
        name: 'Mismatch',
        email: `parity-mismatch-${Date.now()}@example.test`,
        password: 'mismatch-pass-1234',
        confirm_password: 'something-else-1234',
      },
      headers: { 'X-XSRF-TOKEN': await xsrfToken(api), 'Referer': `${baseURL}/register` },
    })
    expect(response.status()).toBe(302)
    expect(new URL(response.headers().location, baseURL).pathname).toBe('/register')
  })
})

test.describe('Google sign-in', () => {
  test('redirects to Google with the configured client and callback', async ({ baseURL }) => {
    const api = await client(baseURL!)
    const response = await api.get('/auth/google')
    expect(response.status()).toBe(302)
    const location = new URL(response.headers().location)
    expect(location.origin).toBe('https://accounts.google.com')
    expect(location.searchParams.get('client_id')).toBe('parity-google-client-id')
    expect(location.searchParams.get('redirect_uri')).toBe(`${baseURL}/auth/google/callback`)
    expect(location.searchParams.get('state')).toBeTruthy()
  })

  test('a cancelled Google login goes back to the login page', async ({ page }) => {
    await page.goto('/auth/google/callback?error=access_denied')
    await expect(page).toHaveURL(/\/login$/)
    await expect(page.getByText('You cancelled the Google login')).toBeVisible()
  })

  test('a callback that this session did not start is refused', async ({ page }) => {
    await page.goto('/auth/google/callback?code=forged&state=forged')
    await expect(page).toHaveURL(/\/login$/)
    await expect(page.getByText('Request expired. Please try again.')).toBeVisible()
  })
})
