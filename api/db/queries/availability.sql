-- Half-open ranges: back-to-back bookings do not collide (BR-02).

-- name: ListSchedulesOverlapping :many
SELECT id, room_id, title, start_at, end_at
FROM room_schedules
WHERE room_id = ANY(sqlc.arg(room_ids)::uuid[])
  AND start_at < sqlc.arg(range_end)
  AND end_at > sqlc.arg(range_start)
ORDER BY start_at, id;

-- name: ListBookingsOverlapping :many
SELECT id, room_id, purpose, status, start_at, end_at
FROM bookings
WHERE room_id = ANY(sqlc.arg(room_ids)::uuid[])
  AND status::text = ANY(sqlc.arg(statuses)::text[])
  AND start_at < sqlc.arg(range_end)
  AND end_at > sqlc.arg(range_start)
ORDER BY start_at, id;

-- name: ListBookableRooms :many
SELECT id, org_unit_id, code, name, type, capacity, facilities, is_active, deleted_at, created_at, updated_at, open_time, close_time
FROM rooms
WHERE deleted_at IS NULL AND is_active
  AND (sqlc.narg(type)::room_type IS NULL OR type = sqlc.narg(type)::room_type)
  AND (sqlc.narg(capacity_min)::int IS NULL OR capacity >= sqlc.narg(capacity_min)::int)
ORDER BY code, id;
