package reports

import (
	"context"
	"fmt"
	"time"

	"classlab/api/internal/httpx"
	"classlab/api/internal/notifications"
	"classlab/api/internal/platform/db/dbgen"
)

const excerptRunes = 80

func (s *Service) notifyCreated(ctx context.Context, q *dbgen.Queries, r Report, now time.Time) error {
	return s.notifier.ToApprovers(ctx, q, r.Room.Type, notifications.Message{
		Type:    notifications.TypeReportCreated,
		Title:   "Laporan kerusakan baru",
		Body:    fmt.Sprintf("%s melaporkan kerusakan di %s: %s", r.Reporter.Name, r.Room.Code, excerpt(r.Description)),
		RefType: notifications.RefReport, RefID: r.ID,
	}, r.ReporterID, now)
}

func (s *Service) notifyStatusChanged(ctx context.Context, q *dbgen.Queries, r Report, actor httpx.Principal, note string, now time.Time) error {
	if actor.UserID == r.ReporterID {
		return nil
	}
	body := fmt.Sprintf("Laporan kerusakan di %s kini berstatus %s.", r.Room.Code, r.Status)
	if note != "" {
		body += " Catatan: " + note
	}
	return s.notifier.ToUser(ctx, q, r.ReporterID, notifications.Message{
		Type: notifications.TypeReportStatusChanged, Title: "Status laporan diperbarui", Body: body,
		RefType: notifications.RefReport, RefID: r.ID,
	}, now)
}

func excerpt(s string) string {
	runes := []rune(s)
	if len(runes) <= excerptRunes {
		return s
	}
	return string(runes[:excerptRunes]) + "…"
}
