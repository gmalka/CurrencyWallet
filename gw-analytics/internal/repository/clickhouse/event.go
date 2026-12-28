package clickhouse

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/gmalka/currency-wallet/gw-analytics/models"
)

const insertEventsQuery = `INSERT INTO wallet_events (transaction_id, user_id, type, status, amount, currency,
	to_amount, to_currency, created_at, received_at, retry_count)`

type EventRepository struct {
	conn clickhouse.Conn
}

func NewEventRepository(conn clickhouse.Conn) *EventRepository {
	return &EventRepository{conn: conn}
}

func (r *EventRepository) SaveEvents(ctx context.Context, events []models.AnalyticsEvent) error {
	batch, err := r.conn.PrepareBatch(ctx, insertEventsQuery)
	if err != nil {
		return fmt.Errorf("prepare ClickHouse batch for wallet_events: %w", err)
	}
	defer batch.Close()

	for _, event := range events {
		err := batch.Append(
			event.TransactionID, event.UserID, event.Type, event.Status,
			event.Amount, event.Currency, event.ToAmount, event.ToCurrency,
			event.CreatedAt, event.ReceivedAt, event.RetryCount,
		)
		if err != nil {
			return fmt.Errorf("append transaction %q to ClickHouse batch: %w", event.TransactionID, err)
		}
	}
	if err := batch.Send(); err != nil {
		return fmt.Errorf("save %d events to ClickHouse wallet_events: %w", len(events), err)
	}
	return nil
}
