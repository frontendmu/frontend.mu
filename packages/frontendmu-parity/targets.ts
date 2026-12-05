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
  const prepare = (file: string) => `node ${shellQuote(path.join(PARITY_DIR, 'scripts', 'prepare-db.ts'))} ${shellQuote(file)}`

  if (name === 'adonis') {
    return {
      name,
      port,
      baseURL,
      database,
      cwd: ADONIS_DIR,
      command: `${prepare(database)} && node ace serve --no-clear`,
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

  // Laravel Go has its own schema: prepare an Adonis copy as for the Adonis
  // target, then migrate a fresh Go database and import that copy into it,
  // as the switch-over does.
  const source = path.join(PARITY_DIR, 'tmp', 'parity-go-adonis.sqlite3')
  const fresh = `rm -f ${shellQuote(database)} ${shellQuote(database + '-wal')} ${shellQuote(database + '-shm')}`
  return {
    name,
    port,
    baseURL,
    database,
    cwd: GO_DIR,
    command: [
      prepare(source),
      fresh,
      'npm run build',
      'go build -o tmp/parity-server .',
      './tmp/parity-server migrate --force',
      './tmp/parity-server adonis:import',
      './tmp/parity-server',
    ].join(' && '),
    env: {
      TZ: 'UTC',
      APP_ENV: 'local',
      APP_DEBUG: 'false',
      APP_URL: baseURL,
      APP_KEY: 'base64:cGFyaXR5LXN1aXRlLWFwcC1rZXktMDEyMzQ1Njc4OWE=',
      SERVER_HOST: '127.0.0.1',
      SERVER_PORT: String(port),
      DATABASE_URL: `sqlite://${database}`,
      ADONIS_DATABASE_URL: `sqlite://${source}`,
      SESSION_DRIVER: 'database',
      CACHE_STORE: 'database',
      QUEUE_CONNECTION: 'sync',
      LOG_LEVEL: 'warn',
      FEATURE_RSVP_PAST_EVENTS: 'false',
      ...GOOGLE,
      ...bucket(),
    },
  }
}

/**
 * PARITY_STORAGE_URL switches the Go target's uploads to an S3-compatible bucket
 * (R2, or MinIO locally) that serves its files publicly from that URL. The
 * R2_ENDPOINT, R2_BUCKET, R2_ACCESS_KEY_ID and R2_SECRET_ACCESS_KEY variables
 * pass through.
 */
function bucket(): Record<string, string> {
  const url = process.env.PARITY_STORAGE_URL
  if (!url) return {}
  const names = ['R2_ENDPOINT', 'R2_BUCKET', 'R2_ACCESS_KEY_ID', 'R2_SECRET_ACCESS_KEY'] as const
  return { DRIVE_DISK: 'r2', CDN_BASE_URL: url, ...Object.fromEntries(names.map((n) => [n, process.env[n] ?? ''])) }
}

/** Quotes a value as one POSIX shell word, so paths with spaces survive. */
function shellQuote(value: string): string {
  return `'${value.replaceAll("'", `'\\''`)}'`
}
