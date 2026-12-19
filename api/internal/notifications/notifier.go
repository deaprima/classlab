package notifications

import (
	"context"
	"fmt"
	"time"

	"classlab/api/internal/platform/db/dbgen"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Message struct {
	Type    string
	Title   string
	Body    string
	RefType string
	RefID   uuid.UUID
}

// Both methods run inside the caller's transaction, so a medium that reaches outside the database
// must not send here: the transaction can still roll back.
type Medium interface {
	ToUser(ctx context.Context, q *dbgen.Queries, userID uuid.UUID, m Message, at time.Time) error
	ToApprovers(ctx context.Context, q *dbgen.Queries, roomType string, m Message, exclude uuid.UUID, at time.Time) error
}

type Notifier struct {
	media []Medium
}

func NewNotifier(media ...Medium) *Notifier {
	return &Notifier{media: media}
}

func (n *Notifier) ToUser(ctx context.Context, q *dbgen.Queries, userID uuid.UUID, m Message, at time.Time) error {
	for _, c := range n.media {
		if err := c.ToUser(ctx, q, userID, m, at); err != nil {
			return fmt.Errorf("notifying user: %w", err)
		}
	}
	return nil
}

func (n *Notifier) ToApprovers(ctx context.Context, q *dbgen.Queries, roomType string, m Message, exclude uuid.UUID, at time.Time) error {
	for _, c := range n.media {
		if err := c.ToApprovers(ctx, q, roomType, m, exclude, at); err != nil {
			return fmt.Errorf("notifying approvers: %w", err)
		}
	}
	return nil
}

type InApp struct{}

func (InApp) ToUser(ctx context.Context, q *dbgen.Queries, userID uuid.UUID, m Message, at time.Time) error {
	return q.CreateNotification(ctx, dbgen.CreateNotificationParams{
		UserID: userID, Type: m.Type, Title: m.Title, Body: m.Body,
		RefType:   pgtype.Text{String: m.RefType, Valid: m.RefType != ""},
		RefID:     pgtype.UUID{Bytes: m.RefID, Valid: m.RefID != uuid.Nil},
		CreatedAt: at,
	})
}

func (InApp) ToApprovers(ctx context.Context, q *dbgen.Queries, roomType string, m Message, exclude uuid.UUID, at time.Time) error {
	return q.CreateNotificationForApprovers(ctx, dbgen.CreateNotificationForApproversParams{
		RoomType: dbgen.RoomType(roomType), Type: m.Type, Title: m.Title, Body: m.Body,
		RefType:       pgtype.Text{String: m.RefType, Valid: m.RefType != ""},
		RefID:         pgtype.UUID{Bytes: m.RefID, Valid: m.RefID != uuid.Nil},
		CreatedAt:     at,
		ExcludeUserID: pgtype.UUID{Bytes: exclude, Valid: exclude != uuid.Nil},
	})
}
