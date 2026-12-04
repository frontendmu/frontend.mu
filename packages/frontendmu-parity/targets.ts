import path from 'node:path'
import { fileURLToPath } from 'node:url'

export const PARITY_DIR = path.dirname(fileURLToPath(import.meta.url))
export const PACKAGES_DIR = path.resolve(PARITY_DIR, '..')
export const ADONIS_DIR = path.join(PACKAGES_DIR, 'frontendmu-adonis')
export const GO_DIR = path.join(PACKAGES_DIR, 'frontendmu-laravel-go')

export type TargetName = 'adonis' | 'go'

export type Target = {
  name: TargetName
  port: number
  baseURL: string
  /** Fresh copy of the seed database this target's server runs against. */
  database: string
  /** Shell command that prepares the database and starts the server. */
  command: string
  cwd: string
  env: Record<string, string>
}

const GOOGLE = {
  GOOGLE_CLIENT_ID: 'parity-google-client-id',
  GOOGLE_CLIENT_SECRET: 'parity-google-client-secret',
}

export function target(name: TargetName): Target {
  const port = name === 'adonis' ? 34301 : 34302
  const baseURL = `http://127.0.0.1:${port}`
  const database = path.join(PARITY_DIR, 'tmp', `parity-${name}.sqlite3`)
  const prepare = `node ${path.join(PARITY_DIR, 'scripts', 'prepare-db.ts')} ${database}`

  if (name === 'adonis') {
    return {
      name,
      port,
      baseURL,
      database,
      cwd: ADONIS_DIR,
      command: `${prepare} && node ace serve --no-clear`,
      env: {
        TZ: 'UTC',
        NODE_ENV: 'development',
        HOST: '127.0.0.1',
        PORT: String(port),
        APP_URL: baseURL,
        APP_KEY: 'parity-suite-app-key-0123456789abcdef',
        LOG_LEVEL: 'warn',
        SESSION_DRIVER: 'cookie',
        // Lucid joins DB_DATABASE onto the app root, so it must be relative.
        DB_DATABASE: path.relative(ADONIS_DIR, database),
        DRIVE_DISK: 'fs',
        DEBUGBAR_ENABLED: 'false',
        FEATURE_RSVP_PAST_EVENTS: 'false',
        ...GOOGLE,
      },
    }
  }

  return {
    name,
    port,
    baseURL,
    database,
    cwd: GO_DIR,
    command: `${prepare} && npm run build && go build -o tmp/parity-server . && ./tmp/parity-server`,
    env: {
      TZ: 'UTC',
      APP_ENV: 'local',
      APP_DEBUG: 'false',
      APP_URL: baseURL,
      APP_KEY: 'base64:cGFyaXR5LXN1aXRlLWFwcC1rZXktMDEyMzQ1Njc4OWE=',
      SERVER_HOST: '127.0.0.1',
      SERVER_PORT: String(port),
      DATABASE_URL: `sqlite://${database}`,
      SESSION_DRIVER: 'cookie',
      CACHE_STORE: 'memory',
      QUEUE_CONNECTION: 'sync',
      LOG_LEVEL: 'warn',
      FEATURE_RSVP_PAST_EVENTS: 'false',
      ...GOOGLE,
    },
  }
}
