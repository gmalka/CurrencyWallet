package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/config"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/golang-jwt/jwt/v5"
)

const (
	accessIssuer   = "gw-currency-wallet"
	accessAudience = "gw-currency-wallet"
)

type JWTManager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	parser     *jwt.Parser
}

func NewJWTManager(cfg config.AuthConfig) (*JWTManager, error) {
	if len(strings.TrimSpace(cfg.Secret)) < 32 {
		return nil, errors.New("JWT_SECRET must be at least 32 bytes")
	}
	if cfg.AccessTTL < time.Second || cfg.RefreshTTL <= cfg.AccessTTL {
		return nil, errors.New("JWT_ACCESS_TTL must be at least one second and shorter than JWT_REFRESH_TTL")
	}
	return &JWTManager{
		secret:     []byte(cfg.Secret),
		accessTTL:  cfg.AccessTTL,
		refreshTTL: cfg.RefreshTTL,
		parser: jwt.NewParser(
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(accessIssuer),
			jwt.WithAudience(accessAudience),
			jwt.WithExpirationRequired(),
		),
	}, nil
}

func (m *JWTManager) GenerateAccessToken(userID uuid.UUID) (string, error) {
	if userID == uuid.Nil() {
		return "", errorcustom.ErrInvalidUserID.WithCode(http.StatusBadRequest)
	}
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    accessIssuer,
		Audience:  jwt.ClaimStrings{accessAudience},
		Subject:   userID.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)),
	})
	raw, err := token.SignedString(m.secret)
	if err != nil {
		return "", errorcustom.ErrInternalServer.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return raw, nil
}

func (m *JWTManager) ValidateAccessToken(raw string) (uuid.UUID, error) {
	var claims jwt.RegisteredClaims
	token, err := m.parser.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) {
		return m.secret, nil
	})
	if err != nil || !token.Valid {
		return uuid.Nil(), errorcustom.ErrUnauthorized.WithCode(http.StatusUnauthorized)
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil || id == uuid.Nil() {
		return uuid.Nil(), errorcustom.ErrUnauthorized.WithCode(http.StatusUnauthorized)
	}
	return id, nil
}

func (m *JWTManager) GenerateRefreshToken() (string, time.Time) {
	var raw [32]byte
	rand.Read(raw[:])

	token := base64.RawURLEncoding.EncodeToString(raw[:])
	now := time.Now().UTC()
	expiresAt := now.Add(m.refreshTTL)

	return token, expiresAt
}

func (m *JWTManager) HashRefreshToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
