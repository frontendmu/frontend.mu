/**
 * Builds a fresh Adonis database for one parity run:
 *   1. copy the committed seed (packages/frontendmu-adonis/database/db.local.sqlite3),
 *      or the database PARITY_SEED names, such as a copy of production,
 *   2. apply pending Lucid migrations (the Go target then imports the result into
 *      its own schema with adonis:import, as the switch-over does),
 *   3. insert the fixtures from ../fixtures.ts.
 *
 * Usage: node scripts/prepare-db.ts <absolute path of the database to create>
 */
import { execFileSync } from 'node:child_process'
import { randomBytes, scryptSync } from 'node:crypto'
import { copyFileSync, mkdirSync, rmSync } from 'node:fs'
import path from 'node:path'
import { DatabaseSync } from 'node:sqlite'
import { ADMIN, FIXTURE_USERS, MEMBER_WITH_PHONE, UPCOMING_EVENT } from '../fixtures.ts'
import { ADONIS_DIR } from '../targets.ts'

const database = process.argv[2]
if (!database || !path.isAbsolute(database)) {
  throw new Error('Usage: node scripts/prepare-db.ts <absolute database path>')
}

mkdirSync(path.dirname(database), { recursive: true })
for (const suffix of ['', '-wal', '-shm']) rmSync(database + suffix, { force: true })
copyFileSync(process.env.PARITY_SEED ?? path.join(ADONIS_DIR, 'database', 'db.local.sqlite3'), database)

execFileSync('node', ['ace', 'migration:run'], {
  cwd: ADONIS_DIR,
  stdio: ['ignore', 'ignore', 'inherit'],
  env: {
    ...process.env,
    TZ: 'UTC',
    NODE_ENV: 'development',
    HOST: '127.0.0.1',
    PORT: '0',
    APP_KEY: 'parity-suite-app-key-0123456789abcdef',
    LOG_LEVEL: 'warn',
    SESSION_DRIVER: 'cookie',
    DRIVE_DISK: 'fs',
    DB_DATABASE: path.relative(ADONIS_DIR, database),
  },
})

/** Same PHC string the Adonis scrypt driver writes (config/hash.ts). */
function scryptHash(password: string): string {
  const salt = randomBytes(16)
  const key = scryptSync(password, salt, 64, { N: 16384, r: 8, p: 1, maxmem: 33554432 })
  const b64 = (buf: Buffer) => buf.toString('base64').replace(/=+$/, '')
  return `$scrypt$n=16384,r=8,p=1$${b64(salt)}$${b64(key)}`
}

// Fixed, so both backends' copies serve identical created/updated timestamps.
const now = '2026-12-01 12:00:00'
const db = new DatabaseSync(database)

const insertUser = db.prepare(`
  INSERT INTO users (id, name, email, featured, created_at, updated_at, password,
                     is_organizer, is_community_member, role, phone)
  VALUES (?, ?, ?, 0, ?, ?, ?, 0, 0, 'member', ?)
`)
const attachRole = db.prepare(`
  INSERT INTO user_roles (user_id, role_id, created_at)
  SELECT ?, id, ? FROM roles WHERE name = ?
`)
for (const user of FIXTURE_USERS) {
  const phone = user === MEMBER_WITH_PHONE ? MEMBER_WITH_PHONE.phone : null
  insertUser.run(user.id, user.name, user.email, now, now, scryptHash(user.password), phone)
  attachRole.run(user.id, now, 'member')
}

// The committed seed has the ADMIN superadmin; another seed (PARITY_SEED) gets one.
if (!db.prepare('SELECT 1 FROM users WHERE email = ?').get(ADMIN.email)) {
  insertUser.run(ADMIN.id, 'Parity Admin', ADMIN.email, now, now, scryptHash(ADMIN.password), null)
  attachRole.run(ADMIN.id, now, 'superadmin')
}

const eventDate = new Date()
eventDate.setUTCHours(0, 0, 0, 0)
eventDate.setUTCDate(eventDate.getUTCDate() + UPCOMING_EVENT.daysAhead)

db.prepare(
  `
  INSERT INTO events (id, slug, title, description, location, venue, event_date, start_time,
                      end_time, attendee_count, seats_available, accepting_rsvp, status,
                      created_at, updated_at)
  VALUES (?, ?, ?, ?, 'Ebene', 'Parity Hall', ?, '10:00', '13:00', 0, ?, 1, 'published', ?, ?)
`
).run(
  UPCOMING_EVENT.id,
  UPCOMING_EVENT.slug,
  UPCOMING_EVENT.title,
  '<p>A meetup the parity suite RSVPs to.</p>',
  eventDate.toISOString().slice(0, 19).replace('T', ' '),
  UPCOMING_EVENT.seats,
  now,
  now
)

db.close()
