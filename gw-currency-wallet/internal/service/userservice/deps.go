package userservice

import (
	"context"
	"time"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
)

//go:generate go tool mockgen -source=deps.go -destination=mocks_test.go -package=userservice -typed

type Service interface {
	Register(ctx context.Context, username, email, password string) error
	Login(ctx context.Context, username, password string) (models.TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (models.TokenPair, error)
}

type TokenManager interface {
	GenerateAccessToken(userID uuid.UUID) (string, error)
	GenerateRefreshToken() (string, time.Time)
	HashRefreshToken(token string) []byte
}

type UserRepository interface {
	CreateUser(ctx context.Context, user models.User) (uuid.UUID, error)
	GetLoginCredentials(ctx context.Context, username string) (uuid.UUID, string, error)
}

type WalletRepository interface {
	CreateWallet(ctx context.Context, userID uuid.UUID, currency string) error
}

type SessionRepository interface {
	CreateSession(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error
	RotateSession(ctx context.Context, oldHash, newHash []byte) (uuid.UUID, error)
	DeleteExpiredSessions(ctx context.Context, limit int) (int64, error)
}

type ExchangeRateProvider interface {
	GetExchangeRates(ctx context.Context) (map[string]float64, error)
}
