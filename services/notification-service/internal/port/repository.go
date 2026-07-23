// Package port defines the interfaces the usecase layer depends on —
// owned by the core, implemented by outer-ring adapters
// (07-backend-architecture.md §2.3).
package port

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/domain"
)

type NotificationRepository interface {
	Insert(ctx context.Context, n *domain.Notification) error
}

type DeviceTokenRepository interface {
	Upsert(ctx context.Context, userID, token, platform string) error
	FindByUserID(ctx context.Context, userID string) ([]domain.DeviceToken, error)
}
