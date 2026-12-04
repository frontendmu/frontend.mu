import { UPCOMING_EVENT } from '../fixtures.ts'
import { test, expect, readHead, readInertiaPage, client, prop } from './support.ts'
import type { PublicMeetup } from './support.ts'

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

const STATIC_PAGES: Array<[path: string, component: string, title: string]> = [
  ['/', 'home', 'Front-End Coders Mauritius · coders.mu'],
  ['/meetups', 'meetups/index', 'All Meetups · coders.mu'],
  ['/speakers', 'speakers/index', 'Speakers · coders.mu'],
  ['/sponsors', 'sponsors', 'Sponsors · coders.mu'],
  ['/team', 'team', 'Team · coders.mu'],
  ['/sponsor-us', 'sponsor-us', 'Sponsor us · coders.mu'],
  ['/about', 'about', 'About · coders.mu'],
  ['/community', 'community', 'Community · coders.mu'],
  ['/branding', 'branding', 'Branding · coders.mu'],
  ['/history', 'history', 'History · coders.mu'],
  ['/contribute', 'contribute', 'Contribute · coders.mu'],
  ['/code-of-conduct', 'code-of-conduct', 'Code of Conduct · coders.mu'],
  ['/coding-guidelines', 'coding-guidelines', 'Coding guidelines · coders.mu'],
  ['/api-docs', 'api-docs', 'Public API · coders.mu'],
  ['/privacy', 'privacy', 'Privacy · coders.mu'],
  ['/terms', 'terms', 'Terms · coders.mu'],
  ['/login', 'auth/login', 'coders.mu'],
  ['/register', 'auth/register', 'coders.mu'],
]

test.describe('public pages render through the shared Inertia views', () => {
  for (const [path, component, title] of STATIC_PAGES) {
    test(`GET ${path}`, async ({ page }) => {
      const response = await page.goto(path)
      expect(response?.status()).toBe(200)
      const html = await response!.text()
      expect(readInertiaPage(html).component).toBe(component)
      // The server renders the <title> for crawlers; the page's <Head> replaces it once hydrated.
      expect(readHead(html).title).toBe(title)
      await expect(page.locator('#app > *').first()).toBeVisible()
      // /api-docs still says "frontend.mu" in its <Head>; both backends share that view.
      await expect(page).toHaveTitle(/(coders|frontend)\.mu/)
    })
  }

  test('a meetup page renders by slug and by id', async ({ page, request }) => {
    const bySlug = await page.goto(`/meetup/${UPCOMING_EVENT.slug}`)
    expect(bySlug?.status()).toBe(200)
    await expect(page.getByRole('heading', { name: UPCOMING_EVENT.title }).first()).toBeVisible()

    const byId = await request.get(`/meetup/${UPCOMING_EVENT.id}`)
    expect(byId.status()).toBe(200)
    expect(prop(readInertiaPage(await byId.text()), 'meetup.slug')).toBe(UPCOMING_EVENT.slug)
  })

  test('a speaker page and a sponsor page render', async ({ page, request }) => {
    const meetups: PublicMeetup[] = await (await request.get('/api/public/v1/meetups')).json()
    const withSpeaker = meetups.find((m) => m.speakers.length > 0)!
    const withSponsor = meetups.find((m) => m.sponsors.length > 0)!

    const speaker = await page.goto(`/speaker/${withSpeaker.speakers[0].id}`)
    expect(speaker?.status()).toBe(200)
    await expect(page.getByText(withSpeaker.speakers[0].name).first()).toBeVisible()

    const sponsor = await page.goto(`/sponsor/${withSponsor.sponsors[0].id}`)
    expect(sponsor?.status()).toBe(200)
    await expect(page.getByText(withSponsor.sponsors[0].name).first()).toBeVisible()
  })
})

test.describe('SEO head tags', () => {
  test('a public page has canonical and Open Graph tags', async ({ request, baseURL }) => {
    const head = readHead(await (await request.get('/about')).text())
    expect(head.title).toBe('About · coders.mu')
    expect(head.canonical).toBe(`${baseURL}/about`)
    expect(head['property:og:url']).toBe(`${baseURL}/about`)
    expect(head['name:description']).toMatch(/^About Front-End Coders Mauritius/)
    expect(head['name:robots']).toBeUndefined()
  })

  test('private pages are noindex without a canonical link', async ({ request }) => {
    const head = readHead(await (await request.get('/login')).text())
    expect(head['name:robots']).toBe('noindex,follow')
    expect(head.canonical).toBeUndefined()
  })

  test('a meetup page is an article with its own canonical', async ({ request, baseURL }) => {
    const head = readHead(await (await request.get(`/meetup/${UPCOMING_EVENT.id}`)).text())
    expect(head.title).toBe(`${UPCOMING_EVENT.title} · coders.mu`)
    expect(head.canonical).toBe(`${baseURL}/meetup/${UPCOMING_EVENT.slug}`)
    expect(head['property:og:type']).toBe('article')
    expect(head['name:description']).toBe('A meetup the parity suite RSVPs to.')
  })

  // Inertia's head manager drops server tags marked data-inertia once the app
  // mounts, unless app.ts asks it to keep the server's (serverHead).
  test('the tags survive hydration', async ({ page, baseURL }) => {
    await page.goto('/about')
    await expect(page.locator('h1').first()).toBeVisible()
    await page.waitForTimeout(100)
    await expect(page.locator('link[rel="canonical"]')).toHaveAttribute('href', `${baseURL}/about`)
    await expect(page.locator('meta[property="og:title"]')).toHaveAttribute('content', 'About · coders.mu')
    await expect(page).toHaveTitle('About · coders.mu')

    await page.goto('/meetups')
    await page.locator(`a[href$="/meetup/${UPCOMING_EVENT.slug}"]`).first().click()
    await expect(page).toHaveURL(new RegExp(`/meetup/${UPCOMING_EVENT.slug}$`))
    await expect(page).toHaveTitle(`${UPCOMING_EVENT.title} · coders.mu`)
  })
})

test.describe('redirects and gone pages', () => {
  test('legacy snake_case slugs redirect permanently', async ({ baseURL }) => {
    const api = await client(baseURL!)
    for (const [from, to] of [
      ['/code_of_conduct', '/code-of-conduct'],
      ['/coding_guidelines', '/coding-guidelines'],
    ]) {
      const response = await api.get(from)
      expect(response.status()).toBe(301)
      expect(new URL(response.headers().location, baseURL).pathname).toBe(to)
    }
  })

  test('legacy numeric meetup ids are gone', async ({ request }) => {
    const response = await request.get('/meetup/17')
    expect(response.status()).toBe(410)
  })

  test('trailing slashes and tracking parameters redirect to the canonical URL', async ({
    baseURL,
  }) => {
    const api = await client(baseURL!)

    const slash = await api.get('/about/')
    expect(slash.status()).toBe(301)
    expect(slash.headers().location).toBe('/about')

    const tracked = await api.get('/meetups?utm_source=x&page=2&fbclid=y')
    expect(tracked.status()).toBe(301)
    expect(tracked.headers().location).toBe('/meetups?page=2')

    const clean = await api.get('/meetups?page=2')
    expect(clean.status()).toBe(200)
  })

  test('an unknown speaker is gone, an unknown sponsor is not found', async ({ request }) => {
    const speaker = await request.get('/speaker/00000000-0000-4000-8000-00000000dead')
    expect(speaker.status()).toBe(410)
    expect(readInertiaPage(await speaker.text()).component).toBe('errors/not_found')

    const sponsor = await request.get('/sponsor/00000000-0000-4000-8000-00000000dead')
    expect(sponsor.status()).toBe(404)
  })

  test('unknown pages render the not-found page', async ({ page }) => {
    const response = await page.goto('/definitely-not-a-route')
    expect(response?.status()).toBe(404)
    expect(readInertiaPage(await response!.text()).component).toBe('errors/not_found')
    expect(readHead(await response!.text())['name:robots']).toBe('noindex,follow')
  })

  test('unknown API routes answer JSON', async ({ request }) => {
    const response = await request.get('/api/nope')
    expect(response.status()).toBe(404)
    expect(await response.json()).toEqual({
      error: 'not_found',
      message: 'Route not found: GET /api/nope',
    })
  })

  test('guests are sent to the login page from /profile', async ({ baseURL }) => {
    const api = await client(baseURL!)
    const response = await api.get('/profile')
    expect(response.status()).toBe(302)
    expect(new URL(response.headers().location, baseURL).pathname).toBe('/login')
  })
})

test.describe('sitemap and public API', () => {
  test('sitemap.xml lists pages, meetups and speakers', async ({ request, baseURL }) => {
    const response = await request.get('/sitemap.xml')
    expect(response.status()).toBe(200)
    expect(response.headers()['content-type']).toContain('application/xml')
    const xml = await response.text()
    expect(xml).toContain('<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">')
    expect(xml).toContain(`<loc>${baseURL}/</loc>`)
    expect(xml).toContain(`<loc>${baseURL}/meetup/${UPCOMING_EVENT.slug}</loc>`)
    expect(xml).toMatch(/<loc>[^<]+\/speaker\/[0-9a-f-]{36}<\/loc>/)
  })

  test('GET /api/public/v1/meetups lists published meetups', async ({ request }) => {
    const response = await request.get('/api/public/v1/meetups')
    expect(response.status()).toBe(200)
    expect(response.headers()['cache-control']).toBe(
      'public, max-age=60, stale-while-revalidate=300'
    )
    expect(response.headers()['access-control-allow-origin']).toBeUndefined()
    const meetups: PublicMeetup[] = await response.json()
    expect(meetups.length).toBeGreaterThan(10)
    expect(meetups[0].id).toMatch(UUID)
    expect(Object.keys(meetups[0]).sort()).toEqual(
      [
        'id',
        'slug',
        'title',
        'description',
        'date',
        'startTime',
        'venue',
        'location',
        'attendeeCount',
        'acceptingRsvp',
        'status',
        'album',
        'coverThumbnailUrl',
        'updatedAt',
        'sessions',
        'speakers',
        'sponsors',
      ].sort()
    )
  })

  test('the public API allows any origin', async ({ request }) => {
    const response = await request.get('/api/public/v1/meetups/next', {
      headers: { Origin: 'https://example.com' },
    })
    expect(response.status()).toBe(200)
    // Adonis echoes the origin (with credentials allowed); Laravel Go answers "*",
    // which is enough for a read-only API that never reads cookies.
    expect(['https://example.com', '*']).toContain(
      response.headers()['access-control-allow-origin']
    )
  })

  test('GET /api/public/v1/meetups/next returns the next meetup', async ({ request }) => {
    const next = await (await request.get('/api/public/v1/meetups/next')).json()
    expect(next.slug).toBe(UPCOMING_EVENT.slug)
    expect(next.photos).toEqual([])
    expect(next.seatsAvailable).toBe(UPCOMING_EVENT.seats)
  })

  test('GET /api/public/v1/meetups/:idOrSlug finds by slug and id', async ({ request }) => {
    const bySlug = await (await request.get(`/api/public/v1/meetups/${UPCOMING_EVENT.slug}`)).json()
    const byId = await (await request.get(`/api/public/v1/meetups/${UPCOMING_EVENT.id}`)).json()
    expect(byId).toEqual(bySlug)

    const missing = await request.get('/api/public/v1/meetups/not-a-meetup')
    expect(missing.status()).toBe(404)
  })
})
