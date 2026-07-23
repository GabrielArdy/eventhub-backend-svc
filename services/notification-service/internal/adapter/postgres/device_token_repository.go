package postgres

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/notification-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/port"
)

type DeviceTokenRepository struct {
	queries *sqlc.Queries
}

var _ port.DeviceTokenRepository = (*DeviceTokenRepository)(nil)

func NewDeviceTokenRepository(q *sqlc.Queries) *DeviceTokenRepository {
	return &DeviceTokenRepository{queries: q}
}

func (r *DeviceTokenRepository) Upsert(ctx context.Context, userID, token, platform string) error {
	return r.queries.UpsertDeviceToken(ctx, sqlc.UpsertDeviceTokenParams{
		UserID:   userID,
		Token:    token,
		Platform: platform,
	})
}

func (r *DeviceTokenRepository) FindByUserID(ctx context.Context, userID string) ([]domain.DeviceToken, error) {
	rows, err := r.queries.ListDeviceTokensByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	tokens := make([]domain.DeviceToken, 0, len(rows))
	for _, row := range rows {
		tokens = append(tokens, domain.DeviceToken{
			UserID:    row.UserID,
			Token:     row.Token,
			Platform:  row.Platform,
			CreatedAt: fromPgTimestamptz(row.CreatedAt),
			UpdatedAt: fromPgTimestamptz(row.UpdatedAt),
		})
	}
	return tokens, nil
}
