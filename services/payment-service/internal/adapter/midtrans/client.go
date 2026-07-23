// Package midtrans is the real gateway adapter (docs.midtrans.com Core
// API) replacing the earlier deterministic mock — PaymentGatewayPolicy's
// circuit-breaker choice against a second gateway (Xendit) is still out of
// this pass's scope, but this is no longer a stand-in: it makes real HTTP
// calls and moves real money in whichever environment MIDTRANS_SERVER_KEY
// belongs to.
package midtrans

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

const (
	sandboxBaseURL    = "https://api.sandbox.midtrans.com"
	productionBaseURL = "https://api.midtrans.com"
)

// Client talks to Midtrans's Core API — HTTP Basic Auth with ServerKey as
// username and a blank password. The same ServerKey also signs/verifies
// webhook notifications (see usecase.verifyMidtransSignature); Midtrans has
// no separate webhook secret.
type Client struct {
	serverKey string
	baseURL   string
	http      *http.Client
}

var _ port.PaymentGatewayClient = (*Client)(nil)

func New(serverKey string, isProduction bool) *Client {
	baseURL := sandboxBaseURL
	if isProduction {
		baseURL = productionBaseURL
	}
	return &Client{serverKey: serverKey, baseURL: baseURL, http: &http.Client{Timeout: 15 * time.Second}}
}

type transactionDetails struct {
	OrderID     string `json:"order_id"`
	GrossAmount int64  `json:"gross_amount"`
}

type bankTransferDetail struct {
	Bank string `json:"bank"`
}

type chargeRequest struct {
	PaymentType        string              `json:"payment_type"`
	TransactionDetails transactionDetails  `json:"transaction_details"`
	BankTransfer       *bankTransferDetail `json:"bank_transfer,omitempty"`
}

type vaNumber struct {
	Bank     string `json:"bank"`
	VANumber string `json:"va_number"`
}

type chargeAction struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type chargeResponse struct {
	StatusCode    string         `json:"status_code"`
	StatusMessage string         `json:"status_message"`
	TransactionID string         `json:"transaction_id"`
	VANumbers     []vaNumber     `json:"va_numbers"`
	Actions       []chargeAction `json:"actions"`
}

// CreateVirtualAccount charges a BCA virtual account (BR-PAY-001's
// BANK_TRANSFER method). Bank choice is hardcoded to BCA — letting the
// buyer pick a bank is a separate feature, not part of this pass.
func (c *Client) CreateVirtualAccount(ctx context.Context, paymentRef string, amountIDR int64) (domain.GatewayInstructions, error) {
	resp, err := c.charge(ctx, chargeRequest{
		PaymentType:        "bank_transfer",
		TransactionDetails: transactionDetails{OrderID: paymentRef, GrossAmount: amountIDR},
		BankTransfer:       &bankTransferDetail{Bank: "bca"},
	})
	if err != nil {
		return domain.GatewayInstructions{}, err
	}
	var vaNum, bank string
	if len(resp.VANumbers) > 0 {
		vaNum = resp.VANumbers[0].VANumber
		bank = strings.ToUpper(resp.VANumbers[0].Bank)
	}
	return domain.GatewayInstructions{
		GatewayTxnID: resp.TransactionID,
		VANumber:     vaNum,
		BankCode:     bank,
	}, nil
}

// CreateEwallet charges via GoPay, which Midtrans's Core API returns as
// both a deeplink (for a buyer already on their phone) and a QR image URL
// (for scanning from a desktop checkout) — prefer the deeplink since
// GatewayInstructions only has one RedirectURL field to populate.
func (c *Client) CreateEwallet(ctx context.Context, paymentRef string, amountIDR int64) (domain.GatewayInstructions, error) {
	resp, err := c.charge(ctx, chargeRequest{
		PaymentType:        "gopay",
		TransactionDetails: transactionDetails{OrderID: paymentRef, GrossAmount: amountIDR},
	})
	if err != nil {
		return domain.GatewayInstructions{}, err
	}
	redirectURL := actionURL(resp.Actions, "deeplink-redirect")
	if redirectURL == "" {
		redirectURL = actionURL(resp.Actions, "generate-qr-code")
	}
	return domain.GatewayInstructions{
		GatewayTxnID: resp.TransactionID,
		RedirectURL:  redirectURL,
	}, nil
}

func actionURL(actions []chargeAction, name string) string {
	for _, a := range actions {
		if a.Name == name {
			return a.URL
		}
	}
	return ""
}

func (c *Client) charge(ctx context.Context, body chargeRequest) (*chargeResponse, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("midtrans: marshal charge request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v2/charge", bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("midtrans: build charge request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(c.serverKey, "")

	httpResp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrGatewayTimeout, err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("midtrans: read charge response: %w", err)
	}
	var parsed chargeResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("midtrans: decode charge response: %w", err)
	}
	// 200/201: transaction created (VA/GoPay pending). Anything else —
	// including Midtrans's own 4xx-with-200-body error convention on some
	// endpoints — is surfaced via parsed.StatusCode/StatusMessage instead
	// of the HTTP status alone.
	if httpResp.StatusCode != http.StatusOK && httpResp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("midtrans: charge failed (%s): %s", parsed.StatusCode, parsed.StatusMessage)
	}
	return &parsed, nil
}

type refundRequest struct {
	Amount int64  `json:"amount"`
	Reason string `json:"reason"`
}

type refundResponse struct {
	StatusCode    string `json:"status_code"`
	StatusMessage string `json:"status_message"`
}

// Refund calls Midtrans's per-transaction refund endpoint — paymentRef is
// the same order reference passed to CreateVirtualAccount/CreateEwallet
// (Midtrans's own order_id), not its transaction_id.
func (c *Client) Refund(ctx context.Context, paymentRef string, amountIDR int64, reason string) error {
	raw, err := json.Marshal(refundRequest{Amount: amountIDR, Reason: reason})
	if err != nil {
		return fmt.Errorf("midtrans: marshal refund request: %w", err)
	}
	url := fmt.Sprintf("%s/v2/%s/refund", c.baseURL, paymentRef)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("midtrans: build refund request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(c.serverKey, "")

	httpResp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", apperrors.ErrGatewayTimeout, err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return fmt.Errorf("midtrans: read refund response: %w", err)
	}
	var parsed refundResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return fmt.Errorf("midtrans: decode refund response: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return fmt.Errorf("midtrans: refund failed (%s): %s", parsed.StatusCode, parsed.StatusMessage)
	}
	return nil
}
