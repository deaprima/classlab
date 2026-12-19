-- When a refresh token was replaced by rotation, as opposed to revoked by logout, a password change or reuse
-- detection. A token rotated moments ago may be presented once more (the response carrying its successor
-- was lost on a bad connection) without being taken for a stolen one; see auth.Service.Refresh.
ALTER TABLE refresh_tokens ADD COLUMN rotated_at timestamptz;
