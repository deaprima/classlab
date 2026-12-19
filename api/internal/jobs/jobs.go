// Package jobs runs the scheduled work of the booking lifecycle (BR-13).
package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"classlab/api/internal/attachments"
	"classlab/api/internal/notifications"
	"classlab/api/internal/platform/clock"
	"classlab/api/internal/platform/db"
	"classlab/api/internal/platform/db/dbgen"
	"classlab/api/internal/violations"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	batchSize = 200

	purgeEvery = 24 * time.Hour
)

type Settings struct {
	CheckinEarly        time.Duration // BR-11
	CheckinLate         time.Duration // BR-11, BR-13 a
	CheckoutGrace       time.Duration // BR-13 b
	ReminderCheckinLast time.Duration // BR-28
	ReminderCheckout    time.Duration // BR-28
	PointsNoShow        int           // BR-14
	PointsNoCheckout    int           // BR-14
	Violations          violations.Settings
	Purge               attachments.PurgePolicy
}

type Result struct {
	NoShows         int
	MissedCheckouts int
	Expired         int
	Reminders       int
	PurgedFiles     int
}

type Runner struct {
	pool     *db.Pool
	q        *dbgen.Queries
	clock    clock.Clock
	notifier *notifications.Notifier
	files    *attachments.Service
	settings Settings
	log      *slog.Logger

	mu        sync.Mutex
	lastPurge time.Time
}

func New(pool *db.Pool, clk clock.Clock, notifier *notifications.Notifier, files *attachments.Service, settings Settings, log *slog.Logger) *Runner {
	return &Runner{pool: pool, q: dbgen.New(pool), clock: clk, notifier: notifier, files: files, settings: settings, log: log}
}

// Status changes come before reminders, so a booking that just ended is not reminded about.
func (r *Runner) RunOnce(ctx context.Context, now time.Time) (Result, error) {
	var res Result
	var err error

	if res.NoShows, err = r.markNoShows(ctx, now); err != nil {
		return res, err
	}
	if res.MissedCheckouts, err = r.markMissedCheckouts(ctx, now); err != nil {
		return res, err
	}
	if res.Expired, err = r.expireRequests(ctx, now); err != nil {
		return res, err
	}
	if res.Reminders, err = r.sendReminders(ctx, now); err != nil {
		return res, err
	}
	if res.PurgedFiles, err = r.purgeIfDue(ctx, now); err != nil {
		return res, err
	}
	return res, nil
}

func (r *Runner) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		res, err := r.RunOnce(ctx, r.clock.Now())
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			r.log.ErrorContext(ctx, "scheduled jobs failed", slog.String("error", err.Error()))
		case res != Result{}:
			r.log.InfoContext(ctx, "scheduled jobs ran",
				slog.Int("no_shows", res.NoShows), slog.Int("missed_checkouts", res.MissedCheckouts),
				slog.Int("expired", res.Expired), slog.Int("reminders", res.Reminders), slog.Int("purged_files", res.PurgedFiles))
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

type due = dbgen.LockNoShowsRow

// batches handles locked rows in one transaction per batch until fetch returns nothing. handle must
// move its rows out of the selection, or the loop never ends.
func (r *Runner) batches(ctx context.Context, fetch func(q *dbgen.Queries) ([]due, error), handle func(q *dbgen.Queries, rows []due) error) (int, error) {
	total := 0
	for {
		n := 0
		err := r.pool.WithTx(ctx, func(tx pgx.Tx) error {
			q := r.q.WithTx(tx)
			rows, err := fetch(q)
			if err != nil {
				return err
			}
			rows = wholeGroups(rows)
			n = len(rows)
			if n == 0 {
				return nil
			}
			return handle(q, rows)
		})
		if err != nil {
			return total, err
		}
		total += n
		if n == 0 {
			return total, nil
		}
	}
}

// wholeGroups leaves a multi-date request cut by the batch limit for the next batch, so its owner
// gets one notification (BR-27).
func wholeGroups(rows []due) []due {
	if len(rows) < batchSize || !rows[len(rows)-1].GroupID.Valid {
		return rows
	}
	last := rows[len(rows)-1].GroupID
	keep := len(rows)
	for keep > 0 && rows[keep-1].GroupID == last {
		keep--
	}
	return rows[:keep]
}

func systemEvent(ctx context.Context, q *dbgen.Queries, id uuid.UUID, from, to dbgen.BookingStatus, reason string, now time.Time) error {
	if err := q.SystemSetBookingStatus(ctx, dbgen.SystemSetBookingStatusParams{ID: id, Status: to, Now: now}); err != nil {
		return fmt.Errorf("updating booking status: %w", err)
	}
	if err := q.CreateBookingEvent(ctx, dbgen.CreateBookingEventParams{
		BookingID: id, FromStatus: dbgen.NullBookingStatus{BookingStatus: from, Valid: true}, ToStatus: to,
		Reason: pgtype.Text{String: reason, Valid: reason != ""}, Kind: "STATUS", CreatedAt: now,
	}); err != nil {
		return fmt.Errorf("recording booking event: %w", err)
	}
	return nil
}

func slotText(start, end time.Time) string {
	return fmt.Sprintf("%s-%s WIB", clock.ToWIB(start).Format("02/01/2006 15:04"), clock.ToWIB(end).Format("15:04"))
}

func (r *Runner) markNoShows(ctx context.Context, now time.Time) (int, error) {
	return r.batches(ctx,
		func(q *dbgen.Queries) ([]due, error) {
			rows, err := q.LockNoShows(ctx, dbgen.LockNoShowsParams{Cutoff: now.Add(-r.settings.CheckinLate), Batch: batchSize})
			if err != nil {
				return nil, fmt.Errorf("selecting no-shows: %w", err)
			}
			return rows, nil
		},
		func(q *dbgen.Queries, rows []due) error {
			for _, b := range rows {
				if err := systemEvent(ctx, q, b.ID, dbgen.BookingStatusDISETUJUI, dbgen.BookingStatusTIDAKHADIR, "NO_SHOW", now); err != nil {
					return err
				}
				if err := violations.Record(ctx, q, r.notifier, r.settings.Violations, b.RequesterID, b.ID,
					dbgen.ViolationKindTIDAKHADIR, r.settings.PointsNoShow, now); err != nil {
					return err
				}
				if err := r.notifier.ToUser(ctx, q, b.RequesterID, notifications.Message{
					Type: notifications.TypeBookingNoShow, Title: "Booking tidak dipakai",
					Body: fmt.Sprintf("Anda tidak check-in di %s pada %s, sehingga booking dilepas dan Anda mendapat %d poin pelanggaran.",
						b.RoomCode, slotText(b.StartAt, b.EndAt), r.settings.PointsNoShow),
					RefType: notifications.RefBooking, RefID: b.ID,
				}, now); err != nil {
					return err
				}
			}
			return nil
		})
}

func (r *Runner) markMissedCheckouts(ctx context.Context, now time.Time) (int, error) {
	return r.batches(ctx,
		func(q *dbgen.Queries) ([]due, error) {
			rows, err := q.LockMissedCheckouts(ctx, dbgen.LockMissedCheckoutsParams{Cutoff: now.Add(-r.settings.CheckoutGrace), Batch: batchSize})
			if err != nil {
				return nil, fmt.Errorf("selecting missed check-outs: %w", err)
			}
			out := make([]due, len(rows))
			for i, row := range rows {
				out[i] = due(row)
			}
			return out, nil
		},
		func(q *dbgen.Queries, rows []due) error {
			for _, b := range rows {
				if err := systemEvent(ctx, q, b.ID, dbgen.BookingStatusBERLANGSUNG, dbgen.BookingStatusTANPACHECKOUT, "NO_CHECKOUT", now); err != nil {
					return err
				}
				if err := violations.Record(ctx, q, r.notifier, r.settings.Violations, b.RequesterID, b.ID,
					dbgen.ViolationKindTANPACHECKOUT, r.settings.PointsNoCheckout, now); err != nil {
					return err
				}
				if err := r.notifier.ToUser(ctx, q, b.RequesterID, notifications.Message{
					Type: notifications.TypeBookingAutoClosed, Title: "Booking ditutup otomatis",
					Body: fmt.Sprintf("Anda tidak check-out dari %s (%s), sehingga booking ditutup otomatis dan Anda mendapat %d poin pelanggaran.",
						b.RoomCode, slotText(b.StartAt, b.EndAt), r.settings.PointsNoCheckout),
					RefType: notifications.RefBooking, RefID: b.ID,
				}, now); err != nil {
					return err
				}
			}
			return nil
		})
}

func (r *Runner) expireRequests(ctx context.Context, now time.Time) (int, error) {
	return r.batches(ctx,
		func(q *dbgen.Queries) ([]due, error) {
			rows, err := q.LockExpiredRequests(ctx, dbgen.LockExpiredRequestsParams{Now: pgtype.Timestamptz{Time: now, Valid: true}, Batch: batchSize})
			if err != nil {
				return nil, fmt.Errorf("selecting expired requests: %w", err)
			}
			out := make([]due, len(rows))
			for i, row := range rows {
				out[i] = due(row)
			}
			return out, nil
		},
		func(q *dbgen.Queries, rows []due) error {
			for _, b := range rows {
				if err := systemEvent(ctx, q, b.ID, dbgen.BookingStatusMENUNGGU, dbgen.BookingStatusKEDALUWARSA, "EXPIRED", now); err != nil {
					return err
				}
			}
			notified := map[uuid.UUID]bool{}
			for i, b := range rows {
				if b.GroupID.Valid {
					g := uuid.UUID(b.GroupID.Bytes)
					if notified[g] {
						continue
					}
					notified[g] = true
				}
				dates := 1
				if b.GroupID.Valid {
					for _, o := range rows[i:] {
						if o.GroupID == b.GroupID && o.ID != b.ID {
							dates++
						}
					}
				}
				when := "pada " + slotText(b.StartAt, b.EndAt)
				if dates > 1 {
					when = fmt.Sprintf("untuk %d tanggal mulai %s", dates, slotText(b.StartAt, b.EndAt))
				}
				if err := r.notifier.ToUser(ctx, q, b.RequesterID, notifications.Message{
					Type: notifications.TypeBookingExpired, Title: "Pengajuan kedaluwarsa",
					Body:    fmt.Sprintf("Pengajuan %s %s tidak diputuskan tepat waktu dan kedaluwarsa. Anda dapat mengajukan ulang.", b.RoomCode, when),
					RefType: notifications.RefBooking, RefID: b.ID,
				}, now); err != nil {
					return err
				}
			}
			return nil
		})
}

func (r *Runner) sendReminders(ctx context.Context, now time.Time) (int, error) {
	s := r.settings
	total := 0

	n, err := r.remindCheckin(ctx, now, notifications.TypeReminderCheckin, now.Add(-s.CheckinLate), now.Add(s.CheckinEarly),
		"Check-in sudah dibuka", func(code string, start time.Time) string {
			return fmt.Sprintf("Anda dapat check-in di %s untuk booking pukul %s WIB dengan memindai QR di pintu.", code, clock.ToWIB(start).Format("15:04"))
		})
	total += n
	if err != nil {
		return total, err
	}

	n, err = r.remindCheckin(ctx, now, notifications.TypeReminderCheckinLast, now.Add(-s.CheckinLate), now.Add(-s.CheckinLate+s.ReminderCheckinLast),
		"Check-in hampir ditutup", func(code string, start time.Time) string {
			return fmt.Sprintf("Check-in untuk %s ditutup pukul %s WIB. Setelah itu booking dilepas dan dihitung sebagai tidak hadir.",
				code, clock.ToWIB(start.Add(s.CheckinLate)).Format("15:04"))
		})
	total += n
	if err != nil {
		return total, err
	}

	for {
		count := 0
		err := r.pool.WithTx(ctx, func(tx pgx.Tx) error {
			q := r.q.WithTx(tx)
			rows, err := q.LockCheckoutReminderCandidates(ctx, dbgen.LockCheckoutReminderCandidatesParams{
				EndFrom: now.Add(-s.CheckoutGrace), EndTo: now.Add(s.ReminderCheckout),
				ReminderType: notifications.TypeReminderCheckout, Batch: batchSize,
			})
			if err != nil {
				return fmt.Errorf("selecting check-out reminders: %w", err)
			}
			for _, b := range rows {
				if err := r.notifier.ToUser(ctx, q, b.RequesterID, notifications.Message{
					Type: notifications.TypeReminderCheckout, Title: "Saatnya check-out",
					Body: fmt.Sprintf("Booking %s berakhir pukul %s WIB. Foto kondisi ruangan lalu check-out agar tidak dihitung sebagai pelanggaran.",
						b.RoomCode, clock.ToWIB(b.EndAt).Format("15:04")),
					RefType: notifications.RefBooking, RefID: b.ID,
				}, now); err != nil {
					return err
				}
			}
			count = len(rows)
			return nil
		})
		if err != nil {
			return total, err
		}
		total += count
		if count == 0 {
			return total, nil
		}
	}
}

func (r *Runner) remindCheckin(ctx context.Context, now time.Time, typ string, from, to time.Time, title string, body func(code string, start time.Time) string) (int, error) {
	total := 0
	for {
		count := 0
		err := r.pool.WithTx(ctx, func(tx pgx.Tx) error {
			q := r.q.WithTx(tx)
			rows, err := q.LockCheckinReminderCandidates(ctx, dbgen.LockCheckinReminderCandidatesParams{
				StartFrom: from, StartTo: to, ReminderType: typ, Batch: batchSize,
			})
			if err != nil {
				return fmt.Errorf("selecting %s candidates: %w", typ, err)
			}
			for _, b := range rows {
				if err := r.notifier.ToUser(ctx, q, b.RequesterID, notifications.Message{
					Type: typ, Title: title, Body: body(b.RoomCode, b.StartAt),
					RefType: notifications.RefBooking, RefID: b.ID,
				}, now); err != nil {
					return err
				}
			}
			count = len(rows)
			return nil
		})
		if err != nil {
			return total, err
		}
		total += count
		if count == 0 {
			return total, nil
		}
	}
}

func (r *Runner) purgeIfDue(ctx context.Context, now time.Time) (int, error) {
	r.mu.Lock()
	needed := r.lastPurge.IsZero() || now.Sub(r.lastPurge) >= purgeEvery
	r.mu.Unlock()
	if !needed {
		return 0, nil
	}
	n, err := r.PurgeFiles(ctx, now)
	if err != nil {
		return n, err
	}
	r.mu.Lock()
	r.lastPurge = now
	r.mu.Unlock()
	return n, nil
}

func (r *Runner) PurgeFiles(ctx context.Context, now time.Time) (int, error) {
	n, err := r.files.PurgeExpired(ctx, now, r.settings.Purge, batchSize)
	if err != nil {
		return n, fmt.Errorf("purging attachments: %w", err)
	}
	return n, nil
}
