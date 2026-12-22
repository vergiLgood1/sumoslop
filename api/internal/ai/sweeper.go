package ai

import (
	"context"
	"log/slog"
	"time"
)

// SweepExpired deletes expired attachments and closes every pending hold older than five minutes.
func (s *Service) SweepExpired(ctx context.Context) (int64, error) {
	if _, err := s.pool.Exec(ctx, `DELETE FROM ai_attachments WHERE expires_at <= now()`); err != nil {
		return 0, err
	}
	tag, err := s.pool.Exec(ctx, `UPDATE ai_usage
		SET status = 'failed', failure_code = 'hold_expired', completed_at = now()
		WHERE status = 'pending' AND created_at <= now() - interval '5 minutes'`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// StartSweeper periodically closes expired holds until ctx is done.
func (s *Service) StartSweeper(ctx context.Context, logger *slog.Logger, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	sweep := func() {
		n, err := s.SweepExpired(ctx)
		if err != nil {
			if ctx.Err() == nil && logger != nil {
				logger.Error("ai hold sweep failed", "err", err)
			}
			return
		}
		if n > 0 && logger != nil {
			logger.Info("expired AI holds", "count", n)
		}
	}
	sweep()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweep()
		}
	}
}
