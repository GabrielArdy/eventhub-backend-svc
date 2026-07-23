// Package mockgateway is a deterministic stand-in for the real
// Midtrans/Xendit integration (PaymentGatewayPolicy's circuit-breaker
// choice between them is out of this pass's scope) — no real gateway
// credentials exist in this environment, so InitiatePaymentUseCase talks
// to this instead. Simulating a webhook against it (settlement/deny) is a
// manual/test concern, not something this package does itself.
package mockgateway

import (
	"context"
	"fmt"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

type Client struct{}

var _ port.PaymentGatewayClient = (*Client)(nil)

func New() *Client { return &Client{} }

func (c *Client) CreateVirtualAccount(ctx context.Context, paymentRef string, amountIDR int64) (domain.GatewayInstructions, error) {
	return domain.GatewayInstructions{
		GatewayTxnID: "MOCK-VA-" + paymentRef,
		VANumber:     fmt.Sprintf("8808%s", paymentRef),
		BankCode:     "BCA",
	}, nil
}

func (c *Client) CreateEwallet(ctx context.Context, paymentRef string, amountIDR int64) (domain.GatewayInstructions, error) {
	return domain.GatewayInstructions{
		GatewayTxnID: "MOCK-EW-" + paymentRef,
		RedirectURL:  "https://mock-gateway.eventhub.id/pay/" + paymentRef,
	}, nil
}
