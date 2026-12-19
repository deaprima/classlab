package ratelimit

import (
	"sync"
	"time"

	"classlab/api/internal/platform/clock"
)

type Limiter struct {
	mu        sync.Mutex
	max       int
	window    time.Duration
	clock     clock.Clock
	attempts  map[string][]time.Time
	lastSweep time.Time
}

func New(max int, window time.Duration, clk clock.Clock) *Limiter {
	return &Limiter{max: max, window: window, clock: clk, attempts: make(map[string][]time.Time), lastSweep: clk.Now()}
}

func (l *Limiter) Allow(key string) (retryAfter time.Duration, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.clock.Now()
	l.sweep(now)

	recent := l.prune(key, now)
	if len(recent) >= l.max {
		return recent[0].Add(l.window).Sub(now), false
	}
	l.attempts[key] = append(recent, now)
	return 0, true
}

func (l *Limiter) Release(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	list := l.attempts[key]
	switch len(list) {
	case 0:
	case 1:
		delete(l.attempts, key)
	default:
		l.attempts[key] = list[:len(list)-1]
	}
}

func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

func (l *Limiter) prune(key string, now time.Time) []time.Time {
	cutoff := now.Add(-l.window)
	list := l.attempts[key]
	i := 0
	for i < len(list) && !list[i].After(cutoff) {
		i++
	}
	list = list[i:]
	if len(list) == 0 {
		delete(l.attempts, key)
	}
	return list
}

func (l *Limiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < l.window {
		return
	}
	l.lastSweep = now
	for key := range l.attempts {
		l.prune(key, now)
	}
}
