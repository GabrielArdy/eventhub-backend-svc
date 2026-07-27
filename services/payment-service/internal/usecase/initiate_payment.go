package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

type InitiatePaymentUseCase struct {
	payments port.PaymentRepository
	orders   port.OrderServiceClient
	events   port.EventServiceClient
	gateway  port.PaymentGatewayClient
	clock    port.Clock
}

func NewInitiatePaymentUseCase(payments port.PaymentRepository, orders port.OrderServiceClient, events port.EventServiceClient, gateway port.PaymentGatewayClient, clock port.Clock) *InitiatePaymentUseCase {
	return &InitiatePaymentUseCase{payments: payments, orders: orders, events: events, gateway: gateway, clock: clock}
}

type InitiatePaymentInput struct {
	OrderID string
	UserID  string
	Method  string
	// Channel is optional — empty means domain.DefaultChannelFor(method), preserving prior
	// behavior (BCA / GoPay) for any caller that doesn't send it yet.
	Channel string
}

// Execute implements FR-PAY-001: validates the order is PENDING_PAYMENT
// and has no existing Payment (PAYMENT_EXISTS guard — the DB's unique
// constraint on order_id is the real backstop, 10-database-design.md
// §7.4), computes the fee breakdown, calls the gateway for instructions,
// and persists a WAITING_PAYMENT Payment (11-payment-module.md §6).
func (uc *InitiatePaymentUseCase) Execute(ctx context.Context, in InitiatePaymentInput) (*domain.Payment, error) {
	method := domain.PaymentMethod(in.Method)
	switch method {
	case domain.MethodBankTransfer, domain.MethodEwallet:
		// supported — dispatched to the gateway below.
	case domain.MethodCreditCard:
		// Midtrans Core API card charges need a card token minted
		// client-side (Midtrans.js 3DS), which InitiatePaymentInput has
		// no field for yet — out of this pass's scope.
		return nil, &apperrors.ValidationError{Field: "method", Message: "credit card is not yet supported — use BANK_TRANSFER or EWALLET"}
	default:
		return nil, &apperrors.ValidationError{Field: "method", Message: "must be BANK_TRANSFER, EWALLET, or CREDIT_CARD"}
	}

	channel := domain.PaymentChannel(in.Channel)
	if channel == "" {
		channel = domain.DefaultChannelFor(method)
	} else if !domain.ValidChannelForMethod(method, channel) {
		return nil, &apperrors.ValidationError{Field: "channel", Message: "channel does not match method"}
	}

	orderInfo, err := uc.orders.GetOrder(ctx, in.OrderID, in.UserID)
	if err != nil {
		return nil, err
	}
	if orderInfo.Status != "PENDING_PAYMENT" {
		return nil, apperrors.ErrOrderNotPending
	}

	if _, err := uc.payments.FindByOrderID(ctx, in.OrderID); err == nil {
		return nil, apperrors.ErrPaymentExists
	} else if !apperrors.Is(err, apperrors.ErrNotFound) {
		return nil, err
	}

	subtotal, err := domain.NewMoney(orderInfo.SubtotalIDR)
	if err != nil {
		return nil, err
	}
	// FR-ORG-012: fee bearer is per-event configurable via event-service's
	// SetFeeBearer, defaulting to BUYER (event-service's own default for
	// every event that never called it) if the read fails or returns an
	// unrecognized value — never silently 500 InitiatePayment over a
	// non-critical cross-service read.
	bearer := domain.FeeBearerBuyer
	if eventInfo, err := uc.events.GetEvent(ctx, orderInfo.EventID); err == nil {
		if fb := domain.FeeBearer(eventInfo.FeeBearer); fb == domain.FeeBearerBuyer || fb == domain.FeeBearerOrganizer {
			bearer = fb
		}
	}
	fees := (domain.FeeCalculator{}).Calculate(subtotal, method, bearer)

	var instructions domain.GatewayInstructions
	if method == domain.MethodBankTransfer {
		instructions, err = uc.gateway.CreateVirtualAccount(ctx, in.OrderID, fees.NetAmount.AmountIDR(), channel)
	} else {
		instructions, err = uc.gateway.CreateEwallet(ctx, in.OrderID, fees.NetAmount.AmountIDR(), channel)
	}
	if err != nil {
		return nil, err
	}

	payment := domain.NewPayment(in.OrderID, orderInfo.EventID, in.UserID, method, channel, fees, instructions, uc.clock.Now())
	if err := uc.payments.Insert(ctx, payment); err != nil {
		return nil, err
	}
	return payment, nil
}
