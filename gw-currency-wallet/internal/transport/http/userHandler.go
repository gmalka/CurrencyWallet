package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
)

type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := readJSON(c, &req); err != nil {
		writeError(c, err)
		return
	}
	if err := h.service.Register(c.Request.Context(), req.Username, req.Email, req.Password); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, models.MessageResponse{Message: "User registered successfully"})
}

func (h *UserHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := readJSON(c, &req); err != nil {
		writeError(c, err)
		return
	}
	tokens, err := h.service.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, tokens)
}

func (h *UserHandler) Refresh(c *gin.Context) {
	var req models.RefreshRequest
	if err := readJSON(c, &req); err != nil {
		writeError(c, err)
		return
	}
	tokens, err := h.service.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, tokens)
}
