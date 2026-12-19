// Package violations records the points a requester earns for not showing up, not checking out or
// cancelling late, and blocks new requests when too many are active (BR-14).
package violations

import (
	"context"
	"fmt"
	"time"

	"classlab/api/internal/notifications"
	"classlab/api/internal/platform/clock"
	"classlab/api/internal/platform/db/dbgen"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Settings struct {
	Window    time.Duration
	Threshold int
	BlockFor  time.Duration
}

func Record(ctx context.Context, q *dbgen.Queries, notifier *notifications.Notifier, s Settings, userID, bookingID uuid.UUID, kind dbgen.ViolationKind, points int, now time.Time) error {
	n, err := q.InsertViolation(ctx, dbgen.InsertViolationParams{
		UserID: userID, BookingID: bookingID, Kind: kind, Points: int32(points), CreatedAt: now,
	})
	if err != nil {
		return fmt.Errorf("recording violation: %w", err)
	}
	if n == 0 {
		return nil
	}

	total, err := q.SumActiveViolationPoints(ctx, dbgen.SumActiveViolationPointsParams{UserID: userID, CreatedAt: now.Add(-s.Window)})
	if err != nil {
		return fmt.Errorf("summing violation points: %w", err)
	}
	if int(total) < s.Threshold {
		return nil
	}

	until := now.Add(s.BlockFor)
	started, err := q.BlockUserUntil(ctx, dbgen.BlockUserUntilParams{ID: userID, Until: pgtype.Timestamptz{Time: until, Valid: true}, Now: now})
	if err != nil {
		return fmt.Errorf("blocking user: %w", err)
	}
	if started == 0 {
		return nil
	}
	return notifier.ToUser(ctx, q, userID, notifications.Message{
		Type: notifications.TypeBookingBlocked, Title: "Pengajuan booking diblokir sementara",
		Body: fmt.Sprintf("Poin pelanggaran Anda mencapai %d. Anda tidak dapat mengajukan booking baru sampai %s WIB; booking yang sudah disetujui tetap berlaku.",
			total, clock.ToWIB(until).Format("02/01/2006 15:04")),
		RefType: notifications.RefBooking, RefID: bookingID,
	}, now)
}

func ActivePoints(ctx context.Context, q *dbgen.Queries, s Settings, userID uuid.UUID, now time.Time) (int, error) {
	n, err := q.SumActiveViolationPoints(ctx, dbgen.SumActiveViolationPointsParams{UserID: userID, CreatedAt: now.Add(-s.Window)})
	if err != nil {
		return 0, fmt.Errorf("summing violation points: %w", err)
	}
	return int(n), nil
}
