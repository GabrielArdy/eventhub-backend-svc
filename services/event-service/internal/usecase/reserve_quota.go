package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

// ReserveQuotaUseCase and ReleaseQuotaUseCase are thin pass-throughs to the
// repository's atomic counter operations — kept as use cases (rather than
// called directly from the gRPC handler) so the handler stays uniformly
// thin per 07-backend-architecture.md §2.4, matching every other RPC.
type ReserveQuotaUseCase struct {
	events port.EventRepository
}

func NewReserveQuotaUseCase(events port.EventRepository) *ReserveQuotaUseCase {
	return &ReserveQuotaUseCase{events: events}
}

func (uc *ReserveQuotaUseCase) Execute(ctx context.Context, ticketTypeID string, qty int) (bool, error) {
	return uc.events.ReserveQuota(ctx, domain.TicketTypeID(ticketTypeID), qty)
}

type ReleaseQuotaUseCase struct {
	events port.EventRepository
}

func NewReleaseQuotaUseCase(events port.EventRepository) *ReleaseQuotaUseCase {
	return &ReleaseQuotaUseCase{events: events}
}

func (uc *ReleaseQuotaUseCase) Execute(ctx context.Context, ticketTypeID string, qty int) error {
	return uc.events.ReleaseQuota(ctx, domain.TicketTypeID(ticketTypeID), qty)
}
