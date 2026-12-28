package userservice

import (
	"context"
	"errors"
	"net/http"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo     UserRepository
	wallets  WalletRepository
	rates    ExchangeRateProvider
	sessions SessionRepository
	tokens   TokenManager
}

func NewUserService(ctx context.Context, repo UserRepository, wallets WalletRepository, rates ExchangeRateProvider, sessions SessionRepository, tokens TokenManager) Service {
	service := &UserService{repo: repo, wallets: wallets, rates: rates, sessions: sessions, tokens: tokens}
	service.startSessionCleanup(ctx)

	validation := &ValidationMiddleware{next: service}
	return &LoggingMiddleware{next: validation}
}

func (s *UserService) Register(ctx context.Context, username, email, password string) error {
	rates, err := s.rates.GetExchangeRates(ctx)
	if err != nil {
		return err
	}
	if len(rates) == 0 {
		return errorcustom.ErrExchangeUnavailable.WithCode(http.StatusServiceUnavailable)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errorcustom.ErrInternalServer.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	user := models.User{Username: username, Email: email, PasswordHash: string(hash)}
	userID, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return err
	}

	for currency := range rates {
		if err := s.wallets.CreateWallet(ctx, userID, currency); err != nil {
			log.Error().Err(err).Str("user_id", userID.String()).Str("currency", currency).Msg("Failed to create wallet")
		}
	}
	return nil
}

func (s *UserService) Login(ctx context.Context, username, password string) (models.TokenPair, error) {
	id, hash, err := s.repo.GetLoginCredentials(ctx, username)
	if err != nil {
		var custom errorcustom.CustomError
		if errors.As(err, &custom) && custom.Code() == http.StatusNotFound {
			return models.TokenPair{}, errorcustom.ErrInvalidCredentials.WithCode(http.StatusUnauthorized)
		}
		return models.TokenPair{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return models.TokenPair{}, errorcustom.ErrInvalidCredentials.WithCode(http.StatusUnauthorized)
	}

	access, err := s.tokens.GenerateAccessToken(id)
	if err != nil {
		return models.TokenPair{}, err
	}
	refresh, expiresAt := s.tokens.GenerateRefreshToken()
	tokenHash := s.tokens.HashRefreshToken(refresh)
	if err := s.sessions.CreateSession(ctx, id, tokenHash, expiresAt); err != nil {
		return models.TokenPair{}, err
	}
	return models.TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *UserService) Refresh(ctx context.Context, refreshToken string) (models.TokenPair, error) {
	refresh, _ := s.tokens.GenerateRefreshToken()
	oldHash := s.tokens.HashRefreshToken(refreshToken)
	newHash := s.tokens.HashRefreshToken(refresh)
	id, err := s.sessions.RotateSession(ctx, oldHash, newHash)
	if err != nil {
		return models.TokenPair{}, err
	}

	access, err := s.tokens.GenerateAccessToken(id)
	if err != nil {
		return models.TokenPair{}, err
	}
	return models.TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}
