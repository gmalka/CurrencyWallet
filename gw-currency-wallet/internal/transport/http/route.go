package http

import (
	"net/http"

	"github.com/gin-contrib/logger"
	"github.com/gin-gonic/gin"
	_ "github.com/gmalka/currency-wallet/gw-currency-wallet/docs"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(users UserService, wallets WalletService, validator TokenValidator) http.Handler {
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

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	protected := api.Group("", NewAuthMiddleware(validator).Handle)

	NewUserHandler(users).RegisterRoutes(api)
	NewWalletHandler(wallets).RegisterRoutes(protected)

	router.GET("/ready", Ready)
	router.HEAD("/ready", Ready)
	return router
}

func Ready(c *gin.Context) {
	c.JSON(http.StatusOK, nil)
}

func (h *UserHandler) RegisterRoutes(api *gin.RouterGroup) {
	api.POST("/register", h.Register)
	api.POST("/login", h.Login)
	api.POST("/refresh", h.Refresh)
}

func (h *WalletHandler) RegisterRoutes(api *gin.RouterGroup) {
	api.GET("/balance", h.GetBalance)
	api.HEAD("/balance", h.GetBalance)
	api.POST("/wallet/deposit", h.Deposit)
	api.POST("/wallet/withdraw", h.Withdraw)
	api.GET("/exchange/rates", h.GetExchangeRates)
	api.HEAD("/exchange/rates", h.GetExchangeRates)
	api.POST("/exchange", h.Exchange)
}
