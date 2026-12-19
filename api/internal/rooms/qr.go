package rooms

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"time"

	"classlab/api/internal/audit"
	"classlab/api/internal/httpx"
	"classlab/api/internal/platform/clock"
	"classlab/api/internal/platform/db/dbgen"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type QR struct {
	URL       string    `json:"url"`
	QRToken   string    `json:"qr_token"`
	RotatedAt time.Time `json:"rotated_at"`
}

const qrTokenBytes = 32

func newQRToken() (string, error) {
	b := make([]byte, qrTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating qr token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func (s *Service) checkinURL(code, token string) string {
	q := url.Values{"room": {code}, "t": {token}}
	return s.publicBaseURL + "/check-in?" + q.Encode()
}

func (s *Service) QR(ctx context.Context, actor httpx.Principal, id uuid.UUID) (QR, error) {
	row, err := s.q.GetRoomQR(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return QR{}, httpx.ErrNotFound
	}
	if err != nil {
		return QR{}, fmt.Errorf("reading room qr: %w", err)
	}
	if err := s.types.RequireRoomManager(ctx, actor, string(row.Type)); err != nil {
		return QR{}, err
	}
	return QR{URL: s.checkinURL(row.Code, row.QrToken), QRToken: row.QrToken, RotatedAt: clock.ToWIB(row.QrRotatedAt)}, nil
}

func (s *Service) RotateQR(ctx context.Context, actor httpx.Principal, id uuid.UUID) (QR, error) {
	token, err := newQRToken()
	if err != nil {
		return QR{}, err
	}

	var out QR
	err = s.pool.WithTx(ctx, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		now := s.clock.Now()

		// Check-in reads under the same lock, so a rotation cannot slip between a token check and
		// its commit.
		locked, err := q.LockRoomQR(ctx, id)
		if err != nil {
			return err
		}
		if err := s.types.RequireRoomManager(ctx, actor, string(locked.Type)); err != nil {
			return err
		}
		row, err := q.RotateRoomQR(ctx, dbgen.RotateRoomQRParams{ID: id, QrToken: token, Now: now})
		if err != nil {
			return fmt.Errorf("rotating room qr: %w", err)
		}
		out = QR{URL: s.checkinURL(row.Code, row.QrToken), QRToken: row.QrToken, RotatedAt: clock.ToWIB(row.QrRotatedAt)}
		return audit.Record(ctx, tx, audit.Entry{
			Actor: &actor, Action: audit.ActionRoomQRRotated, EntityType: audit.EntityRoom, EntityID: id,
			After: map[string]any{"code": row.Code, "qr_rotated_at": row.QrRotatedAt}, At: now,
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return QR{}, httpx.ErrNotFound
	}
	if err != nil {
		if errors.Is(err, httpx.ErrForbidden) {
			return QR{}, err
		}
		return QR{}, fmt.Errorf("rotating qr: %w", err)
	}
	return out, nil
}
