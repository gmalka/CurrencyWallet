package userservice

import (
	"context"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog/log"
)

const sessionCleanupBatchSize = 1000

func (s *UserService) startSessionCleanup(ctx context.Context) {
	scheduler := cron.New(
		cron.WithLocation(time.UTC),
		cron.WithChain(cron.SkipIfStillRunning(cron.DefaultLogger)),
	)
	_, err := scheduler.AddFunc("0 0 * * *", func() {
		var total int64
		for {
			deleted, err := s.sessions.DeleteExpiredSessions(ctx, sessionCleanupBatchSize)
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				log.Error().Err(err).Int64("deleted", total).Msg("Failed to delete expired sessions")
				return
			}
			total += deleted
			if deleted < sessionCleanupBatchSize {
				log.Info().Int64("deleted", total).Msg("Deleted expired sessions")
				return
			}
		}
	})
	if err != nil {
		log.Error().Err(err).Msg("Failed to schedule session cleanup")
		return
	}

	scheduler.Start()
	context.AfterFunc(ctx, func() { scheduler.Stop() })
}
