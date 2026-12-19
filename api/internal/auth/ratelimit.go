package auth

import (
	"time"

	"classlab/api/internal/platform/clock"
	"classlab/api/internal/platform/ratelimit"
)

type LoginLimiter = ratelimit.Limiter

func NewLoginLimiter(max int, window time.Duration, clk clock.Clock) *LoginLimiter {
	return ratelimit.New(max, window, clk)
}
