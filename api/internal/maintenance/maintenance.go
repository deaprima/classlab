// Package maintenance holds housekeeping that keeps tables from growing without bound.
package maintenance

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"classlab/api/internal/platform/clock"
	"classlab/api/internal/platform/db"
	"classlab/api/internal/platform/db/dbgen"
)

// tokenGrace keeps an expired token for a day, so a late replay is still recognised in the logs.
const tokenGrace = 24 * time.Hour

func PurgeExpiredRefreshTokens(ctx context.Context, pool *db.Pool, clk clock.Clock) (int64, error) {
	n, err := dbgen.New(pool).DeleteExpiredRefreshTokens(ctx, clk.Now().Add(-tokenGrace))
	if err != nil {
		return 0, fmt.Errorf("purging expired refresh tokens: %w", err)
	}
	return n, nil
}

func Run(ctx context.Context, pool *db.Pool, clk clock.Clock, log *slog.Logger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		n, err := PurgeExpiredRefreshTokens(ctx, pool, clk)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			log.ErrorContext(ctx, "housekeeping failed", slog.String("error", err.Error()))
		case n > 0:
			log.InfoContext(ctx, "purged expired refresh tokens", slog.Int64("count", n))
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
