package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

// GetTicketUseCase implements FR-TKT-008: view a single ticket including
// its QR token. PDF rendering is a separate async concern
// (generate-ticket-pdf, out of this pass's scope).
type GetTicketUseCase struct {
	tickets port.TicketRepository
}

func NewGetTicketUseCase(tickets port.TicketRepository) *GetTicketUseCase {
	return &GetTicketUseCase{tickets: tickets}
}

func (uc *GetTicketUseCase) Execute(ctx context.Context, id, userID string) (*domain.Ticket, error) {
	ticket, err := uc.tickets.FindByID(ctx, domain.TicketID(id))
	if err != nil {
		return nil, err
	}
	if ticket.UserID != userID {
		return nil, apperrors.ErrUnauthorized
	}
	return ticket, nil
}
