package kafka

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
)

const publishTimeout = 2 * time.Second

func (c *Client) PublishEvent(ctx context.Context, event models.WalletEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return errorcustom.ErrEventEncode.WithCode(http.StatusInternalServerError).WithCause(err)
	}

	publishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), publishTimeout)
	defer cancel()

	return c.send(publishCtx, []byte(event.UserID.String()), data)
}
