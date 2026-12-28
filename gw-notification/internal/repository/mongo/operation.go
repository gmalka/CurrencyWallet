package mongo

import (
	"context"
	"fmt"

	"github.com/gmalka/currency-wallet/gw-notification/internal/config"
	"github.com/gmalka/currency-wallet/gw-notification/models"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type OperationRepository struct {
	collection *mongo.Collection
}

func NewOperationRepository(client *mongo.Client, cfg config.MongoConfig) *OperationRepository {
	return &OperationRepository{collection: client.Database(cfg.Database).Collection(cfg.Collection)}
}

func (r *OperationRepository) SaveOperations(ctx context.Context, events []models.WalletEvent) error {
	writes := make([]mongo.WriteModel, 0, len(events))
	for _, event := range events {
		log.Debug().
			Str("transaction_id", event.TransactionID).
			Str("type", event.Type).
			Str("currency", event.Currency).
			Float64("amount", event.Amount).
			Msg("Preparing operation for MongoDB bulk write")

		write := mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": event.TransactionID}).
			SetUpdate(bson.M{"$setOnInsert": event}).
			SetUpsert(true)
		writes = append(writes, write)
	}

	_, err := r.collection.BulkWrite(ctx, writes, options.BulkWrite().SetOrdered(false))
	if err != nil {
		return fmt.Errorf("save %d operations to MongoDB %s.%s: %w",
			len(events), r.collection.Database().Name(), r.collection.Name(), err)
	}
	return nil
}
