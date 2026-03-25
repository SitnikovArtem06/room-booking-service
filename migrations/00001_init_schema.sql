-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE,
    role TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    description TEXT,
    capacity INTEGER,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID NOT NULL UNIQUE REFERENCES rooms(id) ON DELETE CASCADE,
    days_of_week SMALLINT[] NOT NULL,
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE slots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    schedule_id UUID NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (room_id, start_at, end_at)
);

CREATE TABLE bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slot_id UUID NOT NULL REFERENCES slots(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status TEXT NOT NULL,
    conference_link TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cancelled_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX bookings_active_slot_uidx
    ON bookings (slot_id)
    WHERE status = 'active';

CREATE INDEX rooms_created_at_idx
    ON rooms (created_at DESC);

CREATE INDEX slots_room_start_at_idx
    ON slots (room_id, start_at);

CREATE INDEX slots_schedule_id_idx
    ON slots (schedule_id);

CREATE INDEX bookings_user_created_at_idx
    ON bookings (user_id, created_at DESC);

CREATE INDEX bookings_slot_status_idx
    ON bookings (slot_id, status);

-- +goose Down
DROP INDEX IF EXISTS bookings_slot_status_idx;
DROP INDEX IF EXISTS bookings_user_created_at_idx;
DROP INDEX IF EXISTS slots_schedule_id_idx;
DROP INDEX IF EXISTS slots_room_start_at_idx;
DROP INDEX IF EXISTS rooms_created_at_idx;
DROP INDEX IF EXISTS bookings_active_slot_uidx;

DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS slots;
DROP TABLE IF EXISTS schedules;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS users;

DROP EXTENSION IF EXISTS pgcrypto;
