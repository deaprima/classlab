// Package audit writes the append-only administrative log (BR-25), in the same transaction as the
// change it describes.
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"classlab/api/internal/httpx"
	"classlab/api/internal/platform/db/dbgen"
	"classlab/api/internal/platform/logger"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const Redacted = "[REDACTED]"

type Entry struct {
	Actor      *httpx.Principal // nil when the system acts
	Action     string
	EntityType string
	EntityID   uuid.UUID // uuid.Nil when the action has no single entity
	Before     any
	After      any
	At         time.Time
}

func Record(ctx context.Context, tx dbgen.DBTX, e Entry) error {
	before, err := redact(e.Before)
	if err != nil {
		return fmt.Errorf("preparing audit before-state: %w", err)
	}
	after, err := redact(e.After)
	if err != nil {
		return fmt.Errorf("preparing audit after-state: %w", err)
	}

	params := dbgen.InsertAuditLogParams{
		Action:     e.Action,
		EntityType: e.EntityType,
		Before:     before,
		After:      after,
		CreatedAt:  e.At,
	}
	if e.Actor != nil {
		params.ActorID = pgtype.UUID{Bytes: e.Actor.UserID, Valid: true}
		params.ActorRole = dbgen.NullUserRole{UserRole: dbgen.UserRole(e.Actor.Role), Valid: true}
	}
	if e.EntityID != uuid.Nil {
		params.EntityID = pgtype.UUID{Bytes: e.EntityID, Valid: true}
	}
	ci := httpx.ClientInfoFrom(ctx)
	if ip, err := netip.ParseAddr(ci.IP); err == nil {
		params.Ip = &ip
	}
	if ci.UserAgent != "" {
		params.UserAgent = pgtype.Text{String: ci.UserAgent, Valid: true}
	}
	if id := logger.RequestIDFromContext(ctx); id != "" {
		params.RequestID = pgtype.Text{String: id, Valid: true}
	}

	if err := dbgen.New(tx).InsertAuditLog(ctx, params); err != nil {
		return fmt.Errorf("writing audit log %s: %w", e.Action, err)
	}
	return nil
}

func redact(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshalling: %w", err)
	}
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return nil, fmt.Errorf("re-reading: %w", err)
	}
	out, err := json.Marshal(mask(tree))
	if err != nil {
		return nil, fmt.Errorf("marshalling redacted: %w", err)
	}
	return out, nil
}

// Matched against the lower-cased key, so password_hash, qr_token and the like are all caught.
var sensitiveFragments = []string{"password", "passwd", "secret", "token", "credential"}

func sensitive(key string) bool {
	k := strings.ToLower(key)
	for _, f := range sensitiveFragments {
		if strings.Contains(k, f) {
			return true
		}
	}
	return false
}

func mask(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if sensitive(k) {
				t[k] = Redacted
				continue
			}
			t[k] = mask(val)
		}
		return t
	case []any:
		for i, val := range t {
			t[i] = mask(val)
		}
		return t
	default:
		return v
	}
}
