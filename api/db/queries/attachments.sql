-- name: InsertAttachment :one
INSERT INTO attachments (uploaded_by, kind, original_name, storage_path, content_type, size_bytes, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, uploaded_by, kind, original_name, storage_path, content_type, size_bytes, purged_at, created_at;

-- Access follows what the file is attached to (BR-16, BR-19), so its references come along.
-- name: GetAttachmentAccess :one
SELECT a.id, a.uploaded_by, a.kind, a.original_name, a.storage_path, a.content_type, a.size_bytes, a.purged_at, a.created_at,
  COALESCE((
    SELECT array_agg(DISTINCT r.type::text)
    FROM bookings b JOIN rooms r ON r.id = b.room_id
    WHERE b.letter_attachment_id = a.id OR b.checkout_attachment_id = a.id
  ), '{}')::text[] AS booking_room_types,
  COALESCE((
    SELECT array_agg(DISTINCT r.type::text)
    FROM damage_reports d JOIN rooms r ON r.id = d.room_id
    WHERE d.attachment_id = a.id
  ), '{}')::text[] AS report_room_types
FROM attachments a
WHERE a.id = $1;

-- The check-out shown at check-in (LatestCheckoutOfRoom), for as long as that booking runs (BR-11).
-- name: IsPreviousCheckoutPhoto :one
SELECT EXISTS (
  SELECT 1 FROM bookings mine
  WHERE mine.requester_id = sqlc.arg(requester_id) AND mine.status = 'BERLANGSUNG'
    AND sqlc.arg(attachment_id)::uuid = (
      SELECT prev.checkout_attachment_id FROM bookings prev
      WHERE prev.room_id = mine.room_id AND prev.id <> mine.id
        AND prev.checked_out_at <= mine.checked_in_at AND prev.checkout_attachment_id IS NOT NULL
      ORDER BY prev.checked_out_at DESC, prev.id
      LIMIT 1
    )
);

-- name: ListAttachmentsByUploader :many
SELECT id, kind, original_name, content_type, size_bytes, created_at
FROM attachments
WHERE uploaded_by = $1 AND kind = sqlc.arg(kind)::attachment_kind AND purged_at IS NULL
ORDER BY created_at DESC, id
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountAttachmentsByUploader :one
SELECT count(*) FROM attachments
WHERE uploaded_by = $1 AND kind = sqlc.arg(kind)::attachment_kind AND purged_at IS NULL;

-- name: GetLetterForRequester :one
SELECT id, uploaded_by, kind, purged_at FROM attachments WHERE id = $1;

-- Due: orphans, photos no open report shows, letters no live booking needs (BR-13, BR-16, BR-19).
-- name: LockPurgeableAttachments :many
SELECT a.id, a.storage_path
FROM attachments a
WHERE a.purged_at IS NULL
  AND (
    (a.created_at < sqlc.arg(orphan_before)
      AND NOT EXISTS (SELECT 1 FROM bookings b WHERE b.letter_attachment_id = a.id OR b.checkout_attachment_id = a.id)
      AND NOT EXISTS (SELECT 1 FROM damage_reports d WHERE d.attachment_id = a.id))
    OR (a.kind = 'PHOTO' AND a.created_at < sqlc.arg(photo_before)
      AND NOT EXISTS (SELECT 1 FROM damage_reports d WHERE d.attachment_id = a.id AND d.status <> 'SELESAI'))
    OR (a.kind = 'LETTER' AND a.created_at < sqlc.arg(letter_before)
      AND NOT EXISTS (SELECT 1 FROM bookings b WHERE b.letter_attachment_id = a.id AND b.status IN ('MENUNGGU', 'DISETUJUI', 'BERLANGSUNG')))
  )
ORDER BY a.created_at, a.id
LIMIT sqlc.arg(batch)
FOR UPDATE OF a SKIP LOCKED;

-- name: MarkAttachmentsPurged :exec
UPDATE attachments SET purged_at = sqlc.arg(now) WHERE id = ANY(sqlc.arg(ids)::uuid[]);
