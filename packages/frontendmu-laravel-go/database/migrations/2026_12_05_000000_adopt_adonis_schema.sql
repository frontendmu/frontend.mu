-- The coders.mu schema as the Adonis app's 28 Lucid migrations left it, through
-- 1777600000000_add_storage_key_to_event_photos. Every statement is IF NOT
-- EXISTS so the baseline migration can run on the live Adonis database.

CREATE TABLE IF NOT EXISTS `session_speakers`(
  `session_id` char(36) not null,
  `speaker_id` char(36) not null,
  `created_at` datetime not null,
  foreign key(`session_id`) references `sessions`(`id`) on delete CASCADE,
  foreign key(`speaker_id`) references `users`(`id`) on delete CASCADE,
  primary key(`session_id`, `speaker_id`)
);
CREATE TABLE IF NOT EXISTS `event_sponsors`(
  `event_id` char(36) not null,
  `sponsor_id` char(36) not null,
  `created_at` datetime not null,
  foreign key(`event_id`) references `events`(`id`) on delete CASCADE,
  foreign key(`sponsor_id`) references `sponsors`(`id`) on delete CASCADE,
  primary key(`event_id`, `sponsor_id`)
);
CREATE TABLE IF NOT EXISTS `event_photos`(
  `id` char(36) not null,
  `event_id` char(36) not null,
  `photo_url` varchar(255) not null,
  `caption` text null,
  `order` integer null,
  `created_at` datetime not null,
  `storage_key` varchar(255) null,
  foreign key(`event_id`) references `events`(`id`) on delete CASCADE,
  primary key(`id`)
);
CREATE INDEX IF NOT EXISTS `event_photos_event_id_index` on `event_photos`(`event_id`);
CREATE TABLE IF NOT EXISTS `pages`(
  `id` char(36) not null,
  `slug` varchar(255) not null,
  `title` varchar(255) not null,
  `content` text null,
  `meta_description` text null,
  `status` text check(`status` in('published', 'draft')) not null default 'draft',
  `created_at` datetime not null,
  `updated_at` datetime null,
  primary key(`id`)
);
CREATE UNIQUE INDEX IF NOT EXISTS `pages_slug_unique` on `pages`(`slug`);
CREATE INDEX IF NOT EXISTS `pages_slug_index` on `pages`(`slug`);
CREATE INDEX IF NOT EXISTS `pages_status_index` on `pages`(`status`);
CREATE TABLE IF NOT EXISTS "users"(
  `id` char(36) NOT NULL,
  `name` varchar(255) NOT NULL,
  `email` varchar(254) NULL,
  `github_username` varchar(255) NULL,
  `avatar_url` varchar(255) NULL,
  `bio` text NULL,
  `linkedin_url` varchar(255) NULL,
  `twitter_url` varchar(255) NULL,
  `website_url` varchar(255) NULL,
  `featured` boolean NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL,
  `updated_at` datetime NULL,
  `password` varchar(255) NULL,
  `is_organizer` boolean NOT NULL DEFAULT '0',
  `is_community_member` boolean NOT NULL DEFAULT '0',
  "role" text NOT NULL CHECK("role" in('viewer' , 'member' , 'organizer' , 'superadmin')) DEFAULT 'viewer',
  `google_id` varchar(255) null,
  `title` varchar(255) null,
  `phone` varchar(255) null,
  PRIMARY KEY(`id`)
);
CREATE UNIQUE INDEX IF NOT EXISTS `users_email_unique` on `users`(`email`);
CREATE UNIQUE INDEX IF NOT EXISTS `users_github_username_unique` on `users`(
  `github_username`
);
CREATE TABLE IF NOT EXISTS `rsvps`(
  `id` char(36),
  `user_id` char(36) not null,
  `event_id` char(36) not null,
  `status` text check(`status` in('confirmed', 'waitlist', 'cancelled')) default 'confirmed',
  `notes` text null,
  `created_at` datetime default CURRENT_TIMESTAMP,
  `updated_at` datetime default CURRENT_TIMESTAMP,
  foreign key(`user_id`) references `users`(`id`) on delete CASCADE,
  foreign key(`event_id`) references `events`(`id`) on delete CASCADE,
  primary key(`id`)
);
CREATE UNIQUE INDEX IF NOT EXISTS `rsvps_user_id_event_id_unique` on `rsvps`(
  `user_id`,
  `event_id`
);
CREATE UNIQUE INDEX IF NOT EXISTS `users_google_id_unique` on `users`(`google_id`);
CREATE TABLE IF NOT EXISTS `permissions`(
  `id` integer not null primary key autoincrement,
  `name` varchar(255) not null,
  `description` varchar(255) null,
  `created_at` datetime not null,
  `updated_at` datetime null
);
CREATE UNIQUE INDEX IF NOT EXISTS `permissions_name_unique` on `permissions`(`name`);
CREATE TABLE IF NOT EXISTS `roles`(
  `id` integer not null primary key autoincrement,
  `name` varchar(255) not null,
  `description` varchar(255) null,
  `created_at` datetime not null,
  `updated_at` datetime null
);
CREATE UNIQUE INDEX IF NOT EXISTS `roles_name_unique` on `roles`(`name`);
CREATE TABLE IF NOT EXISTS `role_permissions`(
  `id` integer not null primary key autoincrement,
  `role_id` integer not null,
  `permission_id` integer not null,
  `created_at` datetime not null,
  foreign key(`role_id`) references `roles`(`id`) on delete CASCADE,
  foreign key(`permission_id`) references `permissions`(`id`) on delete CASCADE
);
CREATE UNIQUE INDEX IF NOT EXISTS `role_permissions_role_id_permission_id_unique` on `role_permissions`(
  `role_id`,
  `permission_id`
);
CREATE TABLE IF NOT EXISTS `user_roles`(
  `id` integer not null primary key autoincrement,
  `user_id` char(36) not null,
  `role_id` integer not null,
  `created_at` datetime not null,
  foreign key(`user_id`) references `users`(`id`) on delete CASCADE,
  foreign key(`role_id`) references `roles`(`id`) on delete CASCADE
);
CREATE UNIQUE INDEX IF NOT EXISTS `user_roles_user_id_role_id_unique` on `user_roles`(
  `user_id`,
  `role_id`
);
CREATE TABLE IF NOT EXISTS "sponsors"(
  `id` char(36) NOT NULL,
  `name` varchar(255) NOT NULL,
  `website` varchar(255) NULL,
  `description` text NULL,
  `logo_url` varchar(255) NULL,
  `logomark_url` varchar(255) NULL,
  `sponsor_types` json NOT NULL,
  `status` text NOT NULL CHECK(`status` in('active' , 'inactive')) DEFAULT 'active',
  `created_at` datetime NOT NULL,
  `updated_at` datetime NULL,
  `logo_bg` varchar(255) NULL DEFAULT null,
  PRIMARY KEY(`id`)
);
CREATE INDEX IF NOT EXISTS `sponsors_name_index` on `sponsors`(`name`);
CREATE INDEX IF NOT EXISTS `sponsors_status_index` on `sponsors`(`status`);
CREATE TABLE IF NOT EXISTS "events"(
  `id` char(36) NOT NULL,
  `title` varchar(255) NOT NULL,
  `description` text NULL,
  `location` varchar(255) NULL,
  `venue` varchar(255) NULL,
  `event_date` datetime NOT NULL,
  `start_time` time NULL,
  `end_time` time NULL,
  `attendee_count` integer NOT NULL DEFAULT '0',
  `seats_available` integer NULL,
  `accepting_rsvp` boolean NOT NULL DEFAULT '0',
  `rsvp_closing_date` datetime NULL,
  `rsvp_link` varchar(255) NULL,
  `album_name` varchar(255) NULL,
  `cover_image_url` varchar(255) NULL,
  `parking_location` varchar(255) NULL,
  `map_url` varchar(255) NULL,
  `status` text NOT NULL CHECK(`status` in('published' , 'draft' , 'cancelled')) DEFAULT 'published',
  `created_at` datetime NOT NULL,
  `updated_at` datetime NULL,
  `slug` varchar(255) NOT NULL,
  PRIMARY KEY(`id`)
);
CREATE INDEX IF NOT EXISTS `events_event_date_index` on `events`(`event_date`);
CREATE INDEX IF NOT EXISTS `events_status_index` on `events`(`status`);
CREATE INDEX IF NOT EXISTS `events_title_index` on `events`(`title`);
CREATE UNIQUE INDEX IF NOT EXISTS `events_slug_unique` on `events`(`slug`);
CREATE TABLE IF NOT EXISTS "sessions"(
  `id` char(36) NOT NULL,
  `event_id` char(36) NOT NULL,
  `title` varchar(255) NOT NULL,
  `description` text NULL,
  `order` integer NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NULL,
  `kind` varchar(255) NOT NULL CHECK(`kind` in('talk' , 'intro' , 'sponsored' , 'break' , 'photo' , 'quiz' , 'other')) DEFAULT 'talk',
  `sponsor_id` char(36) NULL,
  `duration_minutes` integer NULL,
  FOREIGN KEY(`event_id`) REFERENCES `events`(`id`) ON DELETE CASCADE,
  PRIMARY KEY(`id`),
  FOREIGN KEY(`sponsor_id`) REFERENCES `sponsors`(`id`) ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS `sessions_event_id_index` on `sessions`(`event_id`);

