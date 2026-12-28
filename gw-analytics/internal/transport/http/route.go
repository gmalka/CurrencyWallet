package http

import (
	"net/http"

	"github.com/gin-contrib/logger"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func NewRouter(service AnalyticsService) http.Handler {
	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.Use(
		logger.SetLogger(
			logger.WithLogger(func(*gin.Context, zerolog.Logger) zerolog.Logger {
				return log.Logger
			}),
			logger.WithMessage("HTTP request"),
		),
		gin.Recovery(),
	)

	api := router.Group("/api/v1")
	NewAnalyticsHandler(service).RegisterRoutes(api)
	return router
}

func (h *AnalyticsHandler) RegisterRoutes(api *gin.RouterGroup) {
	api.GET("/analytics", h.GetAnalytics)
}
