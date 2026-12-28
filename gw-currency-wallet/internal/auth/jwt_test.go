package auth

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/config"
	"github.com/golang-jwt/jwt/v5"
)

func TestJWTManager_GenerateAccessToken(t *testing.T) {
	cfg := config.AuthConfig{Secret: strings.Repeat("a", 32), AccessTTL: time.Minute, RefreshTTL: time.Hour}
	m, err := NewJWTManager(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.GenerateAccessToken(uuid.Nil()); err == nil {
		t.Error("GenerateAccessToken() accepted an empty user ID")
	}
}

func TestJWTManager_ValidateAccessToken(t *testing.T) {
	type args struct {
		raw string
	}
	cfg := config.AuthConfig{Secret: strings.Repeat("a", 32), AccessTTL: time.Minute, RefreshTTL: time.Hour}
	m, err := NewJWTManager(cfg)
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	const issuer = "gw-currency-wallet"
	audience := jwt.ClaimStrings{"gw-currency-wallet"}
	now := time.Now()
	expiresAt := now.Add(cfg.AccessTTL)
	token := func(iss string, aud jwt.ClaimStrings, exp time.Time, secret string) string {
		t.Helper()
		claims := jwt.RegisteredClaims{
			Issuer:    iss,
			Audience:  aud,
			Subject:   id.String(),
			ExpiresAt: jwt.NewNumericDate(exp),
		}
		raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	refresh, _ := m.GenerateRefreshToken()
	if refresh == "" {
		t.Fatal("GenerateRefreshToken() returned an empty token")
	}
	tests := []struct {
		name    string
		args    args
		want    uuid.UUID
		wantErr bool
	}{
		{name: "valid", args: args{raw: token(issuer, audience, expiresAt, cfg.Secret)}, want: id},
		{name: "expired token", args: args{raw: token(issuer, audience, now.Add(-time.Minute), cfg.Secret)}, wantErr: true},
		{name: "wrong signature", args: args{raw: token(issuer, audience, expiresAt, strings.Repeat("b", 32))}, wantErr: true},
		{name: "missing issuer", args: args{raw: token("", audience, expiresAt, cfg.Secret)}, wantErr: true},
		{name: "wrong issuer", args: args{raw: token("gw-exchanger", audience, expiresAt, cfg.Secret)}, wantErr: true},
		{name: "missing audience", args: args{raw: token(issuer, nil, expiresAt, cfg.Secret)}, wantErr: true},
		{name: "wrong audience", args: args{raw: token(issuer, jwt.ClaimStrings{"gw-exchanger"}, expiresAt, cfg.Secret)}, wantErr: true},
		{name: "refresh token", args: args{raw: refresh}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := m.ValidateAccessToken(tt.args.raw)
			if (err != nil) != tt.wantErr {
				t.Errorf("JWTManager.ValidateAccessToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("JWTManager.ValidateAccessToken() = %v, want %v", got, tt.want)
			}
		})
	}
}
