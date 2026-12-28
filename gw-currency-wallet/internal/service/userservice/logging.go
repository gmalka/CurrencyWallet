package userservice

import (
	"context"
	"time"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
	"github.com/rs/zerolog/log"
)

type LoggingMiddleware struct {
	next Service
}

func (m *LoggingMiddleware) Register(ctx context.Context, username, email, password string) (err error) {
	start := time.Now()
	defer func() {
		request := map[string]string{"username": username}
		logger := log.Logger.With().
			Str("service", "UserService").
			Str("method", "user.register").
			Interface("request", request).
			Str("took", time.Since(start).String()).
			Logger()
		if err != nil {
			logger.Error().Err(err).Interface("response", nil).Msg("call user.register")
			return
		}
		logger.Info().Interface("response", nil).Msg("call user.register")
	}()
	return m.next.Register(ctx, username, email, password)
}

func (m *LoggingMiddleware) Login(ctx context.Context, username, password string) (tokens models.TokenPair, err error) {
	start := time.Now()
	defer func() {
		request := map[string]string{"username": username}
		logger := log.Logger.With().
			Str("service", "UserService").
			Str("method", "user.login").
			Interface("request", request).
			Str("took", time.Since(start).String()).
			Logger()
		if err != nil {
			logger.Error().Err(err).Interface("response", nil).Msg("call user.login")
			return
		}
		logger.Info().Interface("response", nil).Msg("call user.login")
	}()
	return m.next.Login(ctx, username, password)
}

func (m *LoggingMiddleware) Refresh(ctx context.Context, refreshToken string) (tokens models.TokenPair, err error) {
	start := time.Now()
	defer func() {
		logger := log.Logger.With().
			Str("service", "UserService").
			Str("method", "user.refresh").
			Interface("request", nil).
			Str("took", time.Since(start).String()).
			Logger()
		if err != nil {
			logger.Error().Err(err).Interface("response", nil).Msg("call user.refresh")
			return
		}
		logger.Info().Interface("response", nil).Msg("call user.refresh")
	}()
	return m.next.Refresh(ctx, refreshToken)
}
