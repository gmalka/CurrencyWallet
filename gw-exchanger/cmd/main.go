package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gmalka/currency-wallet/gw-exchanger/internal/config"
	"github.com/gmalka/currency-wallet/gw-exchanger/internal/repository/postgres"
	"github.com/gmalka/currency-wallet/gw-exchanger/internal/service/exchangeservice"
	"github.com/gmalka/currency-wallet/gw-exchanger/internal/transport/grpc"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
)

func main() {
	configPath := flag.String("c", "", "path to a local environment file")
	flag.Parse()

	log.Logger = log.With().Str("app", "gw-exchanger").Logger()
	if err := run(*configPath); err != nil {
		log.Fatal().Err(err).Msg("exchanger failed")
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

	repo := postgres.NewWalletRepository(db)
	service := exchangeservice.NewExchangeService(repo)
	handler := grpc.NewExchangeHandler(service)
	server := grpc.NewServer(handler)

	listener, err := net.Listen("tcp", appCfg.GRPCAddress())
	if err != nil {
		return fmt.Errorf("listen for gRPC: %w", err)
	}

	go func() {
		log.Info().Str("addr", listener.Addr().String()).Msg("Starting gRPC server")
		if err := server.Serve(listener); err != nil && ctx.Err() == nil {
			log.Err(err).Msg("gRPC server failed")
			stop()
		}
	}()

	<-ctx.Done()

	log.Info().Msg("Shutting down gRPC server")
	timer := time.AfterFunc(appCfg.ShutdownTimeout, func() {
		log.Warn().Msg("Shutdown timed out, forcing gRPC server to stop")
		server.Stop()
	})
	defer timer.Stop()
	server.GracefulStop()
	return nil
}
