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
	"github.com/gmalka/currency-wallet/gw-analytics/internal/broker/kafka"
	"github.com/gmalka/currency-wallet/gw-analytics/internal/config"
	"github.com/gmalka/currency-wallet/gw-analytics/internal/repository/clickhouse"
	"github.com/gmalka/currency-wallet/gw-analytics/internal/service/analyticsservice"
	httptransport "github.com/gmalka/currency-wallet/gw-analytics/internal/transport/http"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	configPath := flag.String("c", "", "path to a local environment file")
	flag.Parse()

	log.Logger = log.With().Str("app", "gw-analytics").Logger()
	if err := run(*configPath); err != nil {
		log.Fatal().Err(err).Msg("analytics failed")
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

	dbCfg, err := config.ClickHouse()
	if err != nil {
		return err
	}
	kafkaCfg, err := config.Kafka()
	if err != nil {
		return err
	}
	conn, err := clickhouse.NewClickHouseConnection(ctx, dbCfg)
	if err != nil {
		return err
	}
	defer conn.Close()

	repo := clickhouse.NewEventRepository(conn)
	service := analyticsservice.NewAnalyticsService(repo)
	consumer, err := kafka.NewConsumer(kafkaCfg, service)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              appCfg.HTTPAddress(),
		Handler:           httptransport.NewRouter(service),
		ReadHeaderTimeout: appCfg.ReadHeaderTimeout,
		ReadTimeout:       appCfg.ReadTimeout,
		WriteTimeout:      appCfg.WriteTimeout,
		IdleTimeout:       appCfg.IdleTimeout,
	}

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		log.Info().Str("topic", kafkaCfg.Topic).Str("group", kafkaCfg.GroupID).Msg("Starting Kafka consumer")
		if err := consumer.Run(ctx); err != nil && !errors.Is(err, ctx.Err()) {
			return err
		}
		return nil
	})
	group.Go(func() error {
		log.Info().Str("addr", server.Addr).Msg("Starting HTTP server")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve analytics HTTP: %w", err)
		}
		return nil
	})

	<-ctx.Done()
	log.Info().Msg("Shutting down analytics")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), appCfg.ShutdownTimeout)
	defer cancel()
	shutdownErr := server.Shutdown(shutdownCtx)
	return errors.Join(shutdownErr, group.Wait())
}
