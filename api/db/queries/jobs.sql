-- SKIP LOCKED leaves a busy row for the next tick, so two instances never act on one booking.

-- name: LockNoShows :many
SELECT b.*, r.code AS room_code
FROM bookings b JOIN rooms r ON r.id = b.room_id
WHERE b.status = 'DISETUJUI' AND b.start_at < sqlc.arg(cutoff)
ORDER BY b.start_at, b.id
LIMIT sqlc.arg(batch)
FOR UPDATE OF b SKIP LOCKED;

-- name: LockMissedCheckouts :many
SELECT b.*, r.code AS room_code
FROM bookings b JOIN rooms r ON r.id = b.room_id
WHERE b.status = 'BERLANGSUNG' AND b.end_at < sqlc.arg(cutoff)
ORDER BY b.end_at, b.id
LIMIT sqlc.arg(batch)
FOR UPDATE OF b SKIP LOCKED;

-- name: LockExpiredRequests :many
SELECT b.*, r.code AS room_code
FROM bookings b JOIN rooms r ON r.id = b.room_id
WHERE b.status = 'MENUNGGU' AND b.expires_at IS NOT NULL AND b.expires_at < sqlc.arg(now)
ORDER BY b.expires_at, b.group_id NULLS FIRST, b.occurrence_no, b.id
LIMIT sqlc.arg(batch)
FOR UPDATE OF b SKIP LOCKED;

-- name: SystemSetBookingStatus :exec
UPDATE bookings SET status = sqlc.arg(status)::booking_status, updated_at = sqlc.arg(now) WHERE id = sqlc.arg(id);

-- name: LockCheckinReminderCandidates :many
SELECT b.*, r.code AS room_code
FROM bookings b JOIN rooms r ON r.id = b.room_id
WHERE b.status = 'DISETUJUI' AND b.start_at >= sqlc.arg(start_from) AND b.start_at <= sqlc.arg(start_to)
  AND NOT EXISTS (SELECT 1 FROM notifications n WHERE n.user_id = b.requester_id AND n.type = sqlc.arg(reminder_type)::text AND n.ref_id = b.id)
ORDER BY b.start_at, b.id
LIMIT sqlc.arg(batch)
FOR UPDATE OF b SKIP LOCKED;

-- name: LockCheckoutReminderCandidates :many
SELECT b.*, r.code AS room_code
FROM bookings b JOIN rooms r ON r.id = b.room_id
WHERE b.status = 'BERLANGSUNG' AND b.end_at >= sqlc.arg(end_from) AND b.end_at <= sqlc.arg(end_to)
  AND NOT EXISTS (SELECT 1 FROM notifications n WHERE n.user_id = b.requester_id AND n.type = sqlc.arg(reminder_type)::text AND n.ref_id = b.id)
ORDER BY b.end_at, b.id
LIMIT sqlc.arg(batch)
FOR UPDATE OF b SKIP LOCKED;
