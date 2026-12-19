package notifications

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const Channel = "classlab_notifications"

const (
	subscriberBuffer = 32
	reconnectDelay   = 2 * time.Second
)

var Resync = uuid.Nil

// Postgres delivers a NOTIFY only on commit, so a stream never hears about a rolled-back
// notification.
type Hub struct {
	ctx        context.Context
	connString string
	log        *slog.Logger

	startOnce sync.Once
	readyOnce sync.Once
	ready     chan struct{}

	mu   sync.Mutex
	subs map[uuid.UUID]map[*Subscription]struct{}
}

type Subscription struct {
	C <-chan uuid.UUID

	c    chan uuid.UUID
	user uuid.UUID
	hub  *Hub
}

func NewHub(ctx context.Context, connString string, log *slog.Logger) *Hub {
	return &Hub{
		ctx: ctx, connString: connString, log: log,
		ready: make(chan struct{}),
		subs:  make(map[uuid.UUID]map[*Subscription]struct{}),
	}
}

func (h *Hub) Subscribe(user uuid.UUID, limit int) (sub *Subscription, ok bool) {
	h.startOnce.Do(func() { go h.run() })

	c := make(chan uuid.UUID, subscriberBuffer)
	s := &Subscription{C: c, c: c, user: user, hub: h}
	h.mu.Lock()
	if limit > 0 && len(h.subs[user]) >= limit {
		h.mu.Unlock()
		return nil, false
	}
	if h.subs[user] == nil {
		h.subs[user] = make(map[*Subscription]struct{})
	}
	h.subs[user][s] = struct{}{}
	h.mu.Unlock()
	return s, true
}

func (h *Hub) Ready() <-chan struct{} { return h.ready }

func (s *Subscription) Close() {
	s.hub.mu.Lock()
	defer s.hub.mu.Unlock()
	s.hub.removeLocked(s)
}

func (h *Hub) removeLocked(s *Subscription) {
	set := h.subs[s.user]
	if _, ok := set[s]; !ok {
		return
	}
	delete(set, s)
	close(s.c)
	if len(set) == 0 {
		delete(h.subs, s.user)
	}
}

func (h *Hub) run() {
	listened := false
	for h.ctx.Err() == nil {
		err := h.listen(&listened)
		if h.ctx.Err() != nil {
			return
		}
		h.log.Warn("notification listener lost its connection; retrying", slog.String("error", err.Error()))
		select {
		case <-h.ctx.Done():
			return
		case <-time.After(reconnectDelay):
		}
	}
}

func (h *Hub) listen(listened *bool) error {
	conn, err := pgx.Connect(h.ctx, h.connString)
	if err != nil {
		return err
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(h.ctx), 2*time.Second)
		defer cancel()
		if err := conn.Close(closeCtx); err != nil {
			h.log.Debug("closing notification listener connection", slog.String("error", err.Error()))
		}
	}()

	if _, err := conn.Exec(h.ctx, "LISTEN "+Channel); err != nil {
		return err
	}
	h.readyOnce.Do(func() { close(h.ready) })
	if *listened {
		h.broadcast(Resync)
	}
	*listened = true

	for {
		n, err := conn.WaitForNotification(h.ctx)
		if err != nil {
			return err
		}
		user, id, ok := parsePayload(n.Payload)
		if !ok {
			h.log.Warn("ignoring malformed notification payload")
			continue
		}
		h.deliver(user, id)
	}
}

func parsePayload(p string) (user, id uuid.UUID, ok bool) {
	u, n, found := strings.Cut(p, ":")
	if !found {
		return uuid.Nil, uuid.Nil, false
	}
	user, errU := uuid.Parse(u)
	id, errN := uuid.Parse(n)
	return user, id, errU == nil && errN == nil
}

func (h *Hub) deliver(user, id uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subs[user] {
		h.sendLocked(s, id)
	}
}

func (h *Hub) broadcast(id uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, set := range h.subs {
		for s := range set {
			h.sendLocked(s, id)
		}
	}
}

// sendLocked never blocks: a subscriber whose buffer is full is dropped, and its client reconnects
// and refetches.
func (h *Hub) sendLocked(s *Subscription, id uuid.UUID) {
	select {
	case s.c <- id:
	default:
		h.removeLocked(s)
	}
}

func (h *Hub) Done() <-chan struct{} { return h.ctx.Done() }
