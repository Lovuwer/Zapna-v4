package jobs

import (
	"context"
	"errors"

	"github.com/zapna/core/internal/db"
)

type WebhookDeadLetterAlertQueries interface {
	SelectWebhookDeadLetterAlertReceipts(context.Context, db.SelectWebhookDeadLetterAlertReceiptsParams) ([]db.SelectWebhookDeadLetterAlertReceiptsRow, error)
}

type WebhookDeadLetterAlertQueryStore struct {
	Queries WebhookDeadLetterAlertQueries
}

var ErrWebhookDeadLetterAlertQueriesRequired = errors.New("webhook dead-letter alert queries required")

func NewWebhookDeadLetterAlertQueryStore(queries WebhookDeadLetterAlertQueries) WebhookDeadLetterAlertQueryStore {
	return WebhookDeadLetterAlertQueryStore{Queries: queries}
}

func (s WebhookDeadLetterAlertQueryStore) SelectWebhookDeadLetterAlertReceipts(ctx context.Context, filter WebhookDeadLetterAlertFilter) ([]WebhookDeadLetterAlertReceipt, error) {
	if s.Queries == nil {
		return nil, ErrWebhookDeadLetterAlertQueriesRequired
	}
	rows, err := s.Queries.SelectWebhookDeadLetterAlertReceipts(ctx, db.SelectWebhookDeadLetterAlertReceiptsParams{
		OlderThan: filter.ReceivedBefore,
	})
	if err != nil {
		return nil, err
	}
	receipts := make([]WebhookDeadLetterAlertReceipt, 0, len(rows))
	for _, row := range rows {
		receipts = append(receipts, WebhookDeadLetterAlertReceipt{
			ID:          row.ID,
			Provider:    row.Provider,
			RawBodyHash: row.RawBodyHash,
			State:       row.State,
			ErrorCode:   row.ErrorCode,
			ReceivedAt:  row.ReceivedAt,
		})
	}
	return receipts, nil
}
