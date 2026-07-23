package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

// ListMyTicketsUseCase implements FR-TKT-007: view all tickets, optionally
// filtered by status.
type ListMyTicketsUseCase struct {
	tickets port.TicketRepository
}

func NewListMyTicketsUseCase(tickets port.TicketRepository) *ListMyTicketsUseCase {
	return &ListMyTicketsUseCase{tickets: tickets}
}

func (uc *ListMyTicketsUseCase) Execute(ctx context.Context, userID, status string) ([]*domain.Ticket, error) {
	return uc.tickets.FindByUserID(ctx, userID, status)
}
