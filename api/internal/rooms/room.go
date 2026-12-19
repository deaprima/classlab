// Package rooms manages room master data.
package rooms

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"classlab/api/internal/platform/db/dbgen"
	"classlab/api/internal/roomtypes"
)

type Room struct {
	ID         uuid.UUID `json:"id"`
	OrgUnitID  uuid.UUID `json:"org_unit_id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	Capacity   int       `json:"capacity"`
	Facilities []string  `json:"facilities"`
	IsActive   bool      `json:"is_active"`
	OpenTime   *string   `json:"open_time"`
	CloseTime  *string   `json:"close_time"`
}

// Row is the columns every room query returns. qr_token is deliberately missing: it leaves the
// database only through the QR endpoints.
type Row struct {
	ID         uuid.UUID
	OrgUnitID  uuid.UUID
	Code       string
	Name       string
	Type       dbgen.RoomType
	Capacity   int32
	Facilities []string
	IsActive   bool
	DeletedAt  pgtype.Timestamptz
	CreatedAt  time.Time
	UpdatedAt  time.Time
	OpenTime   pgtype.Time
	CloseTime  pgtype.Time
}

func FromRow(r Row) Room {
	facilities := r.Facilities
	if facilities == nil {
		facilities = []string{}
	}
	return Room{
		ID:         r.ID,
		OrgUnitID:  r.OrgUnitID,
		Code:       r.Code,
		Name:       r.Name,
		Type:       string(r.Type),
		Capacity:   int(r.Capacity),
		Facilities: facilities,
		IsActive:   r.IsActive,
		OpenTime:   clockText(r.OpenTime),
		CloseTime:  clockText(r.CloseTime),
	}
}

func NewQRToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating QR token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func clockText(t pgtype.Time) *string {
	m, ok := roomtypes.MinutesOf(t)
	if !ok {
		return nil
	}
	s := roomtypes.FormatClock(m)
	return &s
}
