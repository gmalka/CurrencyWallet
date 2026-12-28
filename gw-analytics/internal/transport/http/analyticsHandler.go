package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gmalka/currency-wallet/gw-analytics/models"
)

type AnalyticsHandler struct {
	service AnalyticsService
}

func NewAnalyticsHandler(service AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{service: service}
}

func (h *AnalyticsHandler) GetAnalytics(c *gin.Context) {
	var req models.AnalyticsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		_ = c.Error(err)
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": "Use RFC3339 dates with from before to. Set interval to 1m, 5m, 1h, 1d or 1w.",
		})
		return
	}

	periods, err := h.service.GetAnalytics(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to get analytics"})
		return
	}
	c.JSON(http.StatusOK, models.AnalyticsResponse{Periods: periods})
}
