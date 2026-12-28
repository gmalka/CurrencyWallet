package userservice

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/config"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/auth"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"
)

func TestUserService_Register(t *testing.T) {
	const username, email, password = "alice", "alice@example.com", "secret"
	userID := uuid.New()
	currencies := map[string]float64{"USD": 1, "EUR": 0.85}
	walletErr := errors.New("wallet unavailable")
	registeredUser := gomock.Cond(func(user models.User) bool {
		return user.Username == username && user.Email == email && bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) == nil
	})

	type mocks struct {
		repo    *MockUserRepository
		wallets *MockWalletRepository
		rates   *MockExchangeRateProvider
	}
	tests := []struct {
		name    string
		setup   func(context.Context, mocks)
		wantErr bool
	}{
		{
			name: "success",
			setup: func(ctx context.Context, m mocks) {
				m.rates.EXPECT().GetExchangeRates(ctx).Return(currencies, nil)
				m.repo.EXPECT().CreateUser(ctx, registeredUser).Return(userID, nil)
				m.wallets.EXPECT().CreateWallet(ctx, userID, "USD").Return(nil)
				m.wallets.EXPECT().CreateWallet(ctx, userID, "EUR").Return(nil)
			},
		},
		{
			name: "wallet failure does not interrupt registration",
			setup: func(ctx context.Context, m mocks) {
				m.rates.EXPECT().GetExchangeRates(ctx).Return(currencies, nil)
				m.repo.EXPECT().CreateUser(ctx, registeredUser).Return(userID, nil)
				m.wallets.EXPECT().CreateWallet(ctx, userID, "USD").Return(walletErr)
				m.wallets.EXPECT().CreateWallet(ctx, userID, "EUR").Return(walletErr)
			},
		},
		{
			name: "empty rates",
			setup: func(ctx context.Context, m mocks) {
				m.rates.EXPECT().GetExchangeRates(ctx).Return(map[string]float64{}, nil)
			},
			wantErr: true,
		},
		{
			name: "rates unavailable",
			setup: func(ctx context.Context, m mocks) {
				m.rates.EXPECT().GetExchangeRates(ctx).Return(nil, errors.New("offline"))
			},
			wantErr: true,
		},
		{
			name: "create failed",
			setup: func(ctx context.Context, m mocks) {
				m.rates.EXPECT().GetExchangeRates(ctx).Return(currencies, nil)
				m.repo.EXPECT().CreateUser(ctx, registeredUser).Return(userID, errors.New("duplicate"))
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := mocks{
				repo:    NewMockUserRepository(ctrl),
				wallets: NewMockWalletRepository(ctrl),
				rates:   NewMockExchangeRateProvider(ctrl),
			}
			ctx := t.Context()
			tt.setup(ctx, m)
			s := NewUserService(ctx, m.repo, m.wallets, m.rates, NewMockSessionRepository(ctrl), nil)

			err := s.Register(ctx, username, email, password)
			if (err != nil) != tt.wantErr {
				t.Errorf("UserService.Register() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestUserService_Login(t *testing.T) {
	manager, err := auth.NewJWTManager(config.AuthConfig{Secret: strings.Repeat("a", 32), AccessTTL: time.Minute, RefreshTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	userID := uuid.New()
	type mocks struct {
		repo       *MockUserRepository
		sessions   *MockSessionRepository
		storedHash []byte
	}
	type args struct {
		username string
		password string
	}
	tests := []struct {
		name    string
		args    args
		setup   func(context.Context, *mocks)
		wantErr bool
	}{
		{
			name: "unknown user",
			args: args{username: "unknown", password: "secret"},
			setup: func(ctx context.Context, m *mocks) {
				m.repo.EXPECT().GetLoginCredentials(ctx, "unknown").
					Return(uuid.Nil(), "", errorcustom.ErrUserNotFound.WithCode(http.StatusNotFound))
			},
			wantErr: true,
		},
		{
			name: "wrong password",
			args: args{username: "alice", password: "wrong"},
			setup: func(ctx context.Context, m *mocks) {
				m.repo.EXPECT().GetLoginCredentials(ctx, "alice").Return(userID, string(hash), nil)
			},
			wantErr: true,
		},
		{
			name: "success",
			args: args{username: "alice", password: "secret"},
			setup: func(ctx context.Context, m *mocks) {
				m.repo.EXPECT().GetLoginCredentials(ctx, "alice").Return(userID, string(hash), nil)
				m.sessions.EXPECT().CreateSession(ctx, userID, gomock.Any(), gomock.Any()).DoAndReturn(
					func(_ context.Context, _ uuid.UUID, hash []byte, _ time.Time) error {
						m.storedHash = hash
						return nil
					})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := &mocks{repo: NewMockUserRepository(ctrl), sessions: NewMockSessionRepository(ctrl)}
			ctx := t.Context()
			tt.setup(ctx, m)
			s := NewUserService(ctx, m.repo, nil, nil, m.sessions, manager)

			got, err := s.Login(ctx, tt.args.username, tt.args.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("UserService.Login() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if got != (models.TokenPair{}) {
					t.Error("unexpected tokens")
				}
				return
			}
			if got.RefreshToken == "" || !bytes.Equal(m.storedHash, manager.HashRefreshToken(got.RefreshToken)) {
				t.Fatal("wrong session hash")
			}
			id, err := manager.ValidateAccessToken(got.AccessToken)
			if err != nil || id != userID {
				t.Fatal("invalid access token")
			}
		})
	}
}

func TestUserService_Refresh(t *testing.T) {
	manager, err := auth.NewJWTManager(config.AuthConfig{Secret: strings.Repeat("a", 32), AccessTTL: time.Minute, RefreshTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	userID := uuid.New()
	token, _ := manager.GenerateRefreshToken()
	oldHash := manager.HashRefreshToken(token)

	type mocks struct {
		sessions    *MockSessionRepository
		rotatedHash []byte
	}
	tests := []struct {
		name         string
		refreshToken string
		setup        func(context.Context, *mocks)
		wantErr      bool
	}{
		{
			name:         "success",
			refreshToken: token,
			setup: func(ctx context.Context, m *mocks) {
				m.sessions.EXPECT().RotateSession(ctx, oldHash, gomock.Any()).DoAndReturn(
					func(_ context.Context, _, newHash []byte) (uuid.UUID, error) {
						m.rotatedHash = newHash
						return userID, nil
					})
				m.sessions.EXPECT().RotateSession(ctx, oldHash, gomock.Any()).Return(uuid.Nil(), errorcustom.ErrUnauthorized)
			},
		},
		{
			name:         "expired session",
			refreshToken: token,
			setup: func(ctx context.Context, m *mocks) {
				m.sessions.EXPECT().RotateSession(ctx, oldHash, gomock.Any()).Return(uuid.Nil(), errorcustom.ErrUnauthorized)
			},
			wantErr: true,
		},
		{
			name:    "empty token",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mocks{sessions: NewMockSessionRepository(gomock.NewController(t))}
			ctx := t.Context()
			if tt.setup != nil {
				tt.setup(ctx, m)
			}
			s := NewUserService(ctx, nil, nil, nil, m.sessions, manager)

			got, err := s.Refresh(ctx, tt.refreshToken)
			if (err != nil) != tt.wantErr {
				t.Errorf("UserService.Refresh() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if got != (models.TokenPair{}) {
					t.Error("unexpected tokens")
				}
				return
			}
			if got.RefreshToken == "" || got.RefreshToken == tt.refreshToken || !bytes.Equal(m.rotatedHash, manager.HashRefreshToken(got.RefreshToken)) {
				t.Fatal("failed to rotate refresh token")
			}
			id, err := manager.ValidateAccessToken(got.AccessToken)
			if err != nil || id != userID {
				t.Fatal("invalid access token")
			}
			if _, err := s.Refresh(ctx, tt.refreshToken); err == nil {
				t.Error("reused refresh token accepted")
			}
		})
	}
}
