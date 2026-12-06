/**
 * Shapes of the props the Go handlers send, mirroring the DTOs in transform/
 * (and a few handler-local ones). Keep them in step when a DTO changes.
 */
import type { SharedProps as AppSharedProps } from './index'
import type { ContactMethod, Meal } from '~/constants'

type Nullable<T> = T | null

export namespace Data {
  export type SharedProps = AppSharedProps

  export interface Role {
    id: number
    name: string
    description: Nullable<string>
  }
  export interface Permission {
    id: number
    name: string
    description: Nullable<string>
  }
  export namespace Role {
    export interface Variants {
      forAdminEdit: Role & { permissions: Permission[] }
    }
  }

  export interface SpeakerSummary {
    id: string
    name: string
    githubUsername: Nullable<string>
    avatarUrl: Nullable<string>
    featured: boolean
  }
  export interface Speaker extends SpeakerSummary {
    bio: Nullable<string>
    linkedinUrl: Nullable<string>
    twitterUrl: Nullable<string>
    websiteUrl: Nullable<string>
  }
  export namespace Speaker {
    export interface Variants {
      summary: SpeakerSummary
      forAdminIndex: Speaker & { email: Nullable<string>; sessionCount: number }
    }
  }

  export interface SponsorSummary {
    id: string
    name: string
    website: Nullable<string>
    logoUrl: Nullable<string>
    sponsorTypes: string[]
    logoBg: Nullable<string>
    status: string
  }
  export interface Sponsor extends SponsorSummary {
    description: Nullable<string>
    logomarkUrl: Nullable<string>
  }
  export namespace Sponsor {
    export interface Variants {
      summary: SponsorSummary
      forAdminEdit: Sponsor & { eventCount: number }
    }
  }

  export interface Session {
    id: string
    title: string
    description: Nullable<string>
    order: Nullable<number>
    kind: string
    sponsorId: Nullable<string>
    durationMinutes: Nullable<number>
    speakers: SpeakerSummary[]
    sponsor: Nullable<{
      id: string
      name: string
      logoUrl: Nullable<string>
      logomarkUrl: Nullable<string>
      logoBg: Nullable<string>
    }>
  }
  export namespace Session {
    export interface Variants {
      forSpeakerProfile: {
        id: string
        title: string
        eventId: Nullable<string>
        eventSlug: Nullable<string>
        eventTitle: Nullable<string>
        eventDate: Nullable<string>
      }
      forAdminDetail: Session & { eventId: Nullable<string>; eventTitle: Nullable<string>; eventDate: Nullable<string> }
    }
  }

  export interface Photo {
    id: string
    photoUrl: string
    thumbnailUrl: string
    caption: Nullable<string>
    order: Nullable<number>
  }

  export interface Event {
    id: string
    slug: string
    title: string
    description: Nullable<string>
    date: string
    startTime: Nullable<string>
    venue: Nullable<string>
    location: Nullable<string>
    attendeeCount: number
    acceptingRsvp: boolean
    status: string
    album: Nullable<string>
    coverThumbnailUrl: Nullable<string>
    updatedAt: Nullable<string>
    sessions: Session[]
    speakers: SpeakerSummary[]
    sponsors: SponsorSummary[]
  }
  export namespace Event {
    export interface Variants {
      forAdminIndex: Event
      detail: Event & {
        endTime: Nullable<string>
        seatsAvailable: Nullable<number>
        rsvpClosingDate: Nullable<string>
        rsvpLink: Nullable<string>
        coverImageUrl: Nullable<string>
        parkingLocation: Nullable<string>
        mapUrl: Nullable<string>
        photos: Photo[]
      }
    }
  }

  export interface Rsvp {
    id: string
    status: 'confirmed' | 'waitlist' | 'cancelled'
    notes: Nullable<string>
    meal: Nullable<Meal>
    createdAt: string
  }

  export interface PublicAttendee {
    id: string
    name: string
    avatarUrl: Nullable<string>
    githubUsername: Nullable<string>
  }

  export interface User {
    id: string
    name: string
    email: Nullable<string>
    githubUsername: Nullable<string>
    avatarUrl: Nullable<string>
    bio: Nullable<string>
    linkedinUrl: Nullable<string>
    twitterUrl: Nullable<string>
    websiteUrl: Nullable<string>
    roles: Array<{ id: number; name: string }>
    phone: Nullable<string>
    mealPreference: Nullable<Meal>
    contactMethod: Nullable<ContactMethod>
  }

  /** The signed-in member's saved answers, prefilling the RSVP dialog. */
  export interface RsvpDetails {
    meal: Nullable<Meal>
    contactMethod: Nullable<ContactMethod>
    phone: Nullable<string>
    email: Nullable<string>
  }

  export interface AdminUser {
    id: string
    name: string
    email: Nullable<string>
    githubUsername: Nullable<string>
    avatarUrl: Nullable<string>
    featured: boolean
    isOrganizer: boolean
    isCommunityMember: boolean
    createdAt: string
  }
  export namespace AdminUser {
    export interface Variants {
      forAdminIndex: AdminUser & { roles: Role[] }
      forAdminEdit: AdminUser & {
        bio: Nullable<string>
        linkedinUrl: Nullable<string>
        twitterUrl: Nullable<string>
        websiteUrl: Nullable<string>
        title: Nullable<string>
        roles: Role.Variants['forAdminEdit'][]
        permissions: string[]
        sessions: Session.Variants['forSpeakerProfile'][]
        rsvps: Array<{ id: string; eventId: string; eventTitle: string; eventDate: Nullable<string>; status: string }>
      }
    }
  }
}
