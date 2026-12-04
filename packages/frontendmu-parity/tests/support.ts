import { test as base, expect, request as playwrightRequest } from '@playwright/test'
import type { APIRequestContext, Page } from '@playwright/test'

export type ParityOptions = {
  /** Base URL of the reference backend; props/head parity tests compare against it. */
  referenceURL: string | undefined
}

export const test = base.extend<{}, ParityOptions>({
  referenceURL: [undefined, { option: true, scope: 'worker' }],
})

export { expect }

export type InertiaPage = {
  component: string
  url: string
  props: Record<string, unknown>
  [key: string]: unknown
}

/** Reads a nested prop by dotted path (`meetup.slug`); undefined when any step is missing. */
export function prop(page: InertiaPage, path: string): unknown {
  let value: unknown = page.props
  for (const key of path.split('.')) {
    if (value === null || typeof value !== 'object') return undefined
    value = (value as Record<string, unknown>)[key]
  }
  return value
}

/** The fields of /api/public/v1/meetups entries the specs read. */
export type PublicMeetup = {
  id: string
  slug: string
  speakers: Array<{ id: string; name: string }>
  sponsors: Array<{ id: string; name: string }>
  [key: string]: unknown
}

export type Credentials = { email: string; password: string }

/** The Inertia page object a full page load embeds in its HTML. */
export function readInertiaPage(html: string): InertiaPage {
  const script = html.match(/<script data-page="app" type="application\/json">([\s\S]*?)<\/script>/)
  if (script) return JSON.parse(script[1])

  const attribute = html.match(/<div id="app" data-page="([^"]*)"/)
  if (attribute) return JSON.parse(decodeHtml(attribute[1]))

  throw new Error('No Inertia page object found in the response')
}

/** Decodes the entities template engines emit (Edge writes &#x27;, Go writes &#39;). */
function decodeHtml(value: string): string {
  return value
    .replace(/&#x([0-9a-f]+);/gi, (_, hex: string) => String.fromCodePoint(parseInt(hex, 16)))
    .replace(/&#(\d+);/g, (_, dec: string) => String.fromCodePoint(Number(dec)))
    .replace(/&quot;/g, '"')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&amp;/g, '&')
}

/**
 * SEO tags the root view renders into <head>, keyed by tag. Laravel Go's head
 * package marks each tag with a data-inertia key; Adonis marks only <title>.
 */
export function readHead(html: string): Record<string, string> {
  const head = html.slice(0, html.indexOf('</head>'))
  const tags: Record<string, string> = {}
  const key = '(?:data-inertia="[^"]*"\\s+)?'

  const title = head.match(/<title[^>]*>([\s\S]*?)<\/title>/)
  if (title) tags.title = decodeHtml(title[1].trim())

  for (const [, attr, name, content] of head.matchAll(
    new RegExp(`<meta\\s+${key}(name|property)="([^"]+)"\\s+content="([^"]*)"\\s*/?>`, 'g')
  )) {
    if (name === 'viewport') continue
    tags[`${attr}:${name}`] = decodeHtml(content)
  }

  const canonical = head.match(new RegExp(`<link\\s+${key}rel="canonical" href="([^"]*)"`))
  if (canonical) tags.canonical = decodeHtml(canonical[1])

  return tags
}

/** The page object from the current document (valid after a full page load). */
export async function currentPage(page: Page): Promise<InertiaPage> {
  return readInertiaPage(await page.content())
}

/** An API client with its own cookie jar for one backend. */
export async function client(baseURL: string): Promise<APIRequestContext> {
  return playwrightRequest.newContext({ baseURL, maxRedirects: 0 })
}

/** Value for the X-XSRF-TOKEN header, read from the XSRF-TOKEN cookie the backend set. */
export async function xsrfToken(api: APIRequestContext): Promise<string> {
  const { cookies } = await api.storageState()
  const cookie = cookies.find((c) => c.name === 'XSRF-TOKEN')
  if (!cookie) throw new Error('The backend did not set an XSRF-TOKEN cookie')
  return decodeURIComponent(cookie.value)
}

/** Logs an API client in through POST /login, the way the login form does. */
export async function apiLogin(api: APIRequestContext, credentials: Credentials) {
  await api.get('/login')
  const response = await api.post('/login', {
    form: { email: credentials.email, password: credentials.password },
    headers: { 'X-XSRF-TOKEN': await xsrfToken(api) },
  })
  expect(response.status(), 'login redirects').toBe(302)
  expect(response.headers().location).not.toContain('/login')
}

/** Sends a JSON request the way inertia/composables/use_api.ts does. */
export async function apiFetch(
  api: APIRequestContext,
  method: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE',
  url: string,
  data?: unknown
) {
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (method !== 'GET') headers['X-XSRF-TOKEN'] = await xsrfToken(api)
  const response = await api.fetch(url, { method, data, headers })
  const body = response.headers()['content-type']?.includes('application/json')
    ? await response.json()
    : await response.text()
  return { status: response.status(), body }
}

/**
 * Submits a form the way Inertia's useForm does: JSON, or multipart when the
 * form holds files (forceFormData). Returns the status and the redirect
 * target, which is all an Inertia visit gets back.
 */
export async function inertiaSubmit(
  api: APIRequestContext,
  method: 'POST' | 'PUT' | 'DELETE',
  url: string,
  data?: Record<string, unknown>,
  options: { multipart?: Record<string, string | { name: string; mimeType: string; buffer: Buffer }> } = {}
) {
  // The headers @inertiajs/core sends on every visit.
  const headers = {
    Accept: 'text/html, application/xhtml+xml',
    'X-Inertia': 'true',
    'X-Inertia-Version': '1',
    'X-Requested-With': 'XMLHttpRequest',
    'X-XSRF-TOKEN': await xsrfToken(api),
  }
  const response = await api.fetch(url, {
    method,
    headers,
    ...(options.multipart ? { multipart: options.multipart } : { data }),
  })
  const location = response.headers().location
  return { status: response.status(), location: location ? new URL(location, 'http://x').pathname : undefined }
}

/** Logs the browser in through the login form. */
export async function uiLogin(page: Page, credentials: Credentials) {
  await page.goto('/login')
  await page.locator('input[name="email"]').fill(credentials.email)
  await page.locator('input[name="password"]').fill(credentials.password)
  await Promise.all([
    page.waitForURL((url) => url.pathname !== '/login'),
    page.locator('form[action="/login"] button[type="submit"]').click(),
  ])
}
