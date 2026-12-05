/**
 * Data the parity suite seeds into each backend's database copy, shared by
 * scripts/serve.ts (which writes it) and the specs (which use it).
 */

export const ADMIN = {
  // Seeded superadmin in packages/frontendmu-adonis/database/db.local.sqlite3;
  // scripts/prepare-db.ts adds it, with this id, to seeds that lack it.
  id: '0f9a3b1e-7c2d-4e5f-9a8b-1c2d3e4f5a6b',
  email: 'rajnikant@super.com',
  password: 'password1234',
}

export const MEMBER = {
  id: '00000000-0000-4000-8000-000000000001',
  name: 'Parity Member',
  email: 'parity-member@example.test',
  password: 'parity-pass-1234',
}

export const MEMBER_WITH_PHONE = {
  id: '00000000-0000-4000-8000-000000000002',
  name: 'Parity Phoneowner',
  email: 'parity-phone@example.test',
  password: 'parity-pass-1234',
  phone: '+230 5123 4567',
}

/** Users the profile spec edits, so the RSVP spec's users stay untouched. */
export const PROFILE_MEMBER = {
  id: '00000000-0000-4000-8000-000000000003',
  name: 'Parity Profile',
  email: 'parity-profile@example.test',
  password: 'parity-pass-1234',
}

/** A future meetup that accepts RSVPs and has a single seat. */
export const UPCOMING_EVENT = {
  id: '00000000-0000-4000-8000-0000000000e1',
  slug: 'parity-upcoming',
  title: 'Parity Upcoming Meetup',
  seats: 1,
  daysAhead: 30,
}

export const FIXTURE_USERS = [MEMBER, MEMBER_WITH_PHONE, PROFILE_MEMBER]
