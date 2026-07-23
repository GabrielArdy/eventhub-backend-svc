package postgres

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/notification-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/port"
)

type NotificationRepository struct {
	queries *sqlc.Queries
}

var _ port.NotificationRepository = (*NotificationRepository)(nil)

func NewNotificationRepository(q *sqlc.Queries) *NotificationRepository {
	return &NotificationRepository{queries: q}
}

func (r *NotificationRepository) Insert(ctx context.Context, n *domain.Notification) error {
	return r.queries.InsertNotification(ctx, sqlc.InsertNotificationParams{
		UserID:    n.UserID,
		Channel:   sqlc.NotificationChannel(n.Channel),
		Type:      n.Type,
		Recipient: n.Recipient,
		Subject:   n.Subject,
		Body:      n.Body,
		Status:    sqlc.NotificationStatus(n.Status),
		Error:     n.Error,
		CreatedAt: toPgTimestamptz(n.CreatedAt),
	})
}
