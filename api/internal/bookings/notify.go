package bookings

import (
	"context"
	"fmt"
	"time"

	"classlab/api/internal/notifications"
	"classlab/api/internal/platform/clock"
	"classlab/api/internal/platform/db/dbgen"

	"github.com/google/uuid"
)

func (s *Service) notifyCreated(ctx context.Context, q *dbgen.Queries, b Booking, dates int, now time.Time) error {
	return s.notifier.ToApprovers(ctx, q, b.Room.Type, notifications.Message{
		Type:    notifications.TypeBookingCreated,
		Title:   "Pengajuan booking baru",
		Body:    fmt.Sprintf("%s mengajukan %s %s.", b.Requester.Name, b.Room.Code, whenText(b, dates)),
		RefType: notifications.RefBooking, RefID: b.ID,
	}, uuid.Nil, now)
}

func (s *Service) notifyEdited(ctx context.Context, q *dbgen.Queries, b Booking, now time.Time) error {
	return s.notifier.ToApprovers(ctx, q, b.Room.Type, notifications.Message{
		Type:    notifications.TypeBookingEdited,
		Title:   "Pengajuan booking diubah",
		Body:    fmt.Sprintf("%s mengubah pengajuan %s pada %s dan menunggu persetujuan.", b.Requester.Name, b.Room.Code, slotText(b)),
		RefType: notifications.RefBooking, RefID: b.ID,
	}, uuid.Nil, now)
}

func (s *Service) notifyDecided(ctx context.Context, q *dbgen.Queries, b Booking, dates int, actorID uuid.UUID, reason string, now time.Time) error {
	if actorID == b.RequesterID {
		return nil
	}

	var typ, title, body string
	switch dbgen.BookingStatus(b.Status) {
	case dbgen.BookingStatusDISETUJUI:
		typ, title = notifications.TypeBookingApproved, "Booking disetujui"
		body = fmt.Sprintf("Pengajuan %s %s telah disetujui.", b.Room.Code, whenText(b, dates))
	case dbgen.BookingStatusDITOLAK:
		typ, title = notifications.TypeBookingRejected, "Booking ditolak"
		body = fmt.Sprintf("Pengajuan %s %s ditolak. Alasan: %s", b.Room.Code, whenText(b, dates), reason)
	case dbgen.BookingStatusDIBATALKAN:
		typ, title = notifications.TypeBookingCancelled, "Booking dibatalkan"
		body = fmt.Sprintf("Booking %s %s dibatalkan oleh pengelola. Alasan: %s", b.Room.Code, whenText(b, dates), reason)
	default:
		return fmt.Errorf("no notification for status %s", b.Status)
	}

	return s.notifier.ToUser(ctx, q, b.RequesterID, notifications.Message{
		Type: typ, Title: title, Body: body, RefType: notifications.RefBooking, RefID: b.ID,
	}, now)
}

func slotText(b Booking) string {
	return fmt.Sprintf("%s-%s WIB", clock.ToWIB(b.StartAt).Format("02/01/2006 15:04"), clock.ToWIB(b.EndAt).Format("15:04"))
}

func whenText(b Booking, dates int) string {
	if dates > 1 {
		return fmt.Sprintf("untuk %d tanggal mulai %s", dates, slotText(b))
	}
	return "pada " + slotText(b)
}
