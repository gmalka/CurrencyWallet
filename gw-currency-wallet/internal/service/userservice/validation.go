package userservice

import (
	"context"
	"net/http"
	"net/mail"
	"strings"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
)

type ValidationMiddleware struct {
	next Service
}

func (m *ValidationMiddleware) Register(ctx context.Context, username, email, password string) error {
	if err := validateCredentials(username, password); err != nil {
		return err
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return errorcustom.ErrInvalidEmail.WithCode(http.StatusBadRequest)
	}
	return m.next.Register(ctx, username, email, password)
}

func (m *ValidationMiddleware) Login(ctx context.Context, username, password string) (models.TokenPair, error) {
	if err := validateCredentials(username, password); err != nil {
		return models.TokenPair{}, err
	}
	return m.next.Login(ctx, username, password)
}

func (m *ValidationMiddleware) Refresh(ctx context.Context, refreshToken string) (models.TokenPair, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return models.TokenPair{}, errorcustom.ErrUnauthorized.WithCode(http.StatusUnauthorized)
	}
	return m.next.Refresh(ctx, refreshToken)
}

func validateCredentials(username, password string) error {
	if strings.TrimSpace(username) == "" {
		return errorcustom.ErrInvalidUsername.WithCode(http.StatusBadRequest)
	}
	if len(password) == 0 || len(password) > 72 {
		return errorcustom.ErrInvalidPassword.WithCode(http.StatusBadRequest)
	}
	return nil
}
