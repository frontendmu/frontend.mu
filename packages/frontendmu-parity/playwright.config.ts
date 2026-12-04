import { defineConfig, devices } from '@playwright/test'
import { target, type TargetName } from './targets.ts'
import type { ParityOptions } from './tests/support.ts'

/**
 * PARITY_TARGET     backend the suite tests: `adonis` (default) or `go`. Playwright
 *                   starts it on a fresh copy of the seed database.
 * PARITY_BASE_URL   test an already running server instead (nothing is started).
 * PARITY_REFERENCE  `adonis` or `go`: also start that backend, and compare every
 *                   page's Inertia props and head tags against it.
 */
const targetName = (process.env.PARITY_TARGET ?? 'adonis') as TargetName
const referenceName = process.env.PARITY_REFERENCE as TargetName | undefined
const external = process.env.PARITY_BASE_URL

const subject = target(targetName)
const reference = referenceName ? target(referenceName) : undefined
const baseURL = external ?? subject.baseURL

const servers = [...(external ? [] : [subject]), ...(reference ? [reference] : [])]

export default defineConfig<ParityOptions>({
  testDir: './tests',
  // The flows share one database per run, so run them one at a time.
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [['list'], ['html', { open: 'never', outputFolder: 'playwright-report' }]],
  timeout: 30_000,
  use: {
    baseURL,
    referenceURL: reference?.baseURL,
    trace: 'retain-on-failure',
    ...devices['Desktop Chrome'],
  },
  projects: [
    // Read-only checks run first, while both databases still match the seed.
    { name: 'read-only', testMatch: /(public|props)\.spec\.ts/ },
    { name: 'flows', testIgnore: /(public|props)\.spec\.ts/, dependencies: ['read-only'] },
  ],
  webServer: servers.map((server) => ({
    command: server.command,
    cwd: server.cwd,
    env: server.env,
    url: `${server.baseURL}/login`,
    reuseExistingServer: false,
    timeout: 240_000,
    stdout: 'ignore',
    stderr: 'pipe',
  })),
})
