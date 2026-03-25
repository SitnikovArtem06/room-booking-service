BEGIN;

TRUNCATE TABLE bookings, slots, schedules, rooms, users RESTART IDENTITY CASCADE;

INSERT INTO users (email, role)
VALUES
    ('admin@example.com', 'admin'),
    ('user@example.com', 'user');

INSERT INTO rooms (name, description, capacity)
VALUES
    ('Alpha', 'Main meeting room', 8),
    ('Beta', 'Secondary room', 4);

INSERT INTO schedules (room_id, days_of_week, start_time, end_time)
SELECT
    r.id,
    ARRAY[extract(isodow FROM (now() AT TIME ZONE 'utc' + interval '1 day'))::smallint],
    TIME '09:00',
    TIME '11:00'
FROM rooms r;

INSERT INTO slots (room_id, schedule_id, start_at, end_at)
SELECT
    s.room_id,
    s.id,
    (date_trunc('day', now() AT TIME ZONE 'utc') + interval '1 day' + time '09:00') AT TIME ZONE 'utc',
    (date_trunc('day', now() AT TIME ZONE 'utc') + interval '1 day' + time '09:30') AT TIME ZONE 'utc'
FROM schedules s;

INSERT INTO bookings (slot_id, user_id, status)
SELECT
    sl.id,
    u.id,
    'active'
FROM slots sl
JOIN users u ON u.email = 'user@example.com'
LIMIT 1;

COMMIT;
