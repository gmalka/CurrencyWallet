package http

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"uuid"

	"github.com/gin-gonic/gin"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
)

type AuthMiddleware struct {
	validator TokenValidator
}

type userIDKey struct{}

func NewAuthMiddleware(validator TokenValidator) *AuthMiddleware {
	return &AuthMiddleware{validator: validator}
}

func (m *AuthMiddleware) Handle(c *gin.Context) {
	unauthorized := errorcustom.ErrUnauthorized.WithCode(http.StatusUnauthorized)
	headers := c.Request.Header.Values("Authorization")
	if len(headers) != 1 {
		_ = c.Error(errors.New("expected one Authorization header"))
		c.Header("WWW-Authenticate", "Bearer")
		writeError(c, unauthorized)
		return
	}

	scheme, token, ok := strings.Cut(headers[0], " ")
	token = strings.TrimLeft(token, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
		_ = c.Error(errors.New("invalid Authorization header format"))
		c.Header("WWW-Authenticate", "Bearer")
		writeError(c, unauthorized)
		return
	}

	userID, err := m.validator.ValidateAccessToken(token)
	if err != nil {
		_ = c.Error(err)
		c.Header("WWW-Authenticate", "Bearer")
		writeError(c, unauthorized)
		return
	}

	ctx := context.WithValue(c.Request.Context(), userIDKey{}, userID)
	c.Request = c.Request.WithContext(ctx)
	c.Next()
}

func userIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey{}).(uuid.UUID)
	return id, ok
}
