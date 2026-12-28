package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/config"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/auth"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/clients/exchange"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/clients/grpc"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/clients/kafka"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/clients/redis"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/repository/postgres"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/service/userservice"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/service/walletservice"
	httptransport "github.com/gmalka/currency-wallet/gw-currency-wallet/internal/transport/http"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"
)

func main() {
	decimal.MarshalJSONWithoutQuotes = true
	gin.SetMode(gin.ReleaseMode)

	configPath := flag.String("c", "", "path to a local environment file")
	flag.Parse()

	log.Logger = log.With().Str("app", "gw-currency-wallet").Logger()
	if err := run(*configPath); err != nil {
		log.Fatal().Err(err).Msg("wallet failed")
	}
}

func run(configPath string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if configPath != "" {
		if err := godotenv.Load(configPath); err != nil {
			return fmt.Errorf("load config file: %w", err)
		}
	}

	appCfg, err := config.App()
	if err != nil {
		return err
	}
	log.Logger = log.Level(appCfg.LogLevel)

	authCfg, err := config.Auth()
	if err != nil {
		return err
	}
	tokens, err := auth.NewJWTManager(authCfg)
	if err != nil {
		return err
	}

	dbCfg, err := config.Postgres()
	if err != nil {
		return err
	}
	db, err := postgres.NewPostgresConnection(ctx, dbCfg)
	if err != nil {
		return err
	}
	defer db.Close()
	log.Info().Msg("connected to PostgreSQL")

	grpcCfg, err := config.GRPC()
	if err != nil {
		return err
	}
	exchanger, err := grpc.NewExchangeClient(grpcCfg)
	if err != nil {
		return err
	}
	defer exchanger.Close()

	redisCfg, err := config.Redis()
	if err != nil {
		return err
	}
	cache := redis.NewClient(redisCfg)
	defer cache.Close()

	kafkaCfg, err := config.Kafka()
	if err != nil {
		return err
	}
	publisher, err := kafka.NewClient(kafkaCfg)
	if err != nil {
		return err
	}
	defer publisher.Close()

	walletRepo := postgres.NewWalletRepository(db)
	userRepo := postgres.NewUserRepository(db)
	sessionRepo := postgres.NewSessionRepository(db)
	rates := exchange.NewCachedExchangeClient(exchanger, cache)
	wallets := walletservice.NewWalletService(walletRepo, rates, publisher)
	users := userservice.NewUserService(ctx, userRepo, walletRepo, rates, sessionRepo, tokens)

	server := &http.Server{
		Addr:              appCfg.HTTPAddress(),
		Handler:           httptransport.NewRouter(users, wallets, tokens),
		ReadHeaderTimeout: appCfg.ReadHeaderTimeout,
		WriteTimeout:      appCfg.WriteTimeout,
		ReadTimeout:       appCfg.ReadTimeout,
		IdleTimeout:       appCfg.IdleTimeout,
	}

	go func() {
		log.Info().Str("addr", server.Addr).Msg("Starting HTTP server")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Err(err).Msg("HTTP server failed")
			stop()
		}
	}()

	<-ctx.Done()

	log.Info().Msg("Shutting down HTTP server")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), appCfg.ShutdownTimeout)
	defer cancelShutdown()
	return server.Shutdown(shutdownCtx)
}
