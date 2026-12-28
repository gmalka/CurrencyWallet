package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gmalka/currency-wallet/gw-notification/internal/broker/kafka"
	"github.com/gmalka/currency-wallet/gw-notification/internal/config"
	"github.com/gmalka/currency-wallet/gw-notification/internal/repository/mongo"
	"github.com/gmalka/currency-wallet/gw-notification/internal/service/notificationservice"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
)

func main() {
	configPath := flag.String("c", "", "path to a local environment file")
	flag.Parse()

	log.Logger = log.With().Str("app", "gw-notification").Logger()
	if err := run(*configPath); err != nil {
		log.Fatal().Err(err).Msg("notification failed")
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

	mongoCfg, err := config.Mongo()
	if err != nil {
		return err
	}
	kafkaCfg, err := config.Kafka()
	if err != nil {
		return err
	}

	client, err := mongo.NewMongoConnection(ctx, mongoCfg)
	if err != nil {
		return err
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), appCfg.ShutdownTimeout)
		defer cancel()
		if err := client.Disconnect(shutdownCtx); err != nil {
			log.Error().Err(err).Msg("Failed to disconnect from MongoDB")
		}
	}()
	log.Info().Msg("Connected to MongoDB")

	repo := mongo.NewOperationRepository(client, mongoCfg)
	service := notificationservice.NewNotificationService(repo, appCfg.MinAmount)
	consumer, err := kafka.NewConsumer(kafkaCfg, service)
	if err != nil {
		return err
	}

	log.Info().Str("topic", kafkaCfg.Topic).Str("group", kafkaCfg.GroupID).Msg("Starting Kafka consumer")
	if err := consumer.Run(ctx); err != nil && !errors.Is(err, ctx.Err()) {
		return err
	}
	log.Info().Msg("Kafka consumer stopped")
	return nil
}
