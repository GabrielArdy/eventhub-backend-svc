package domain_test

import (
	"testing"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
)

// TestFeeCalculator_BR_PAY_003 mirrors the fee contract in
// 11-payment-module.md §9: platform fee = ceil(subtotal × 3%), gateway fee
// per the method's flat/percentage schedule, total = subtotal + fees when
// the buyer bears them.
func TestFeeCalculator_BR_PAY_003(t *testing.T) {
	subtotal, err := domain.NewMoney(100000) // Rp 100,000
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fees := (domain.FeeCalculator{}).Calculate(subtotal, domain.MethodBankTransfer, domain.FeeBearerBuyer)

	if got, want := fees.PlatformFee.AmountIDR(), int64(3000); got != want { // ceil(100000*0.03)=3000
		t.Fatalf("platform fee: got %d, want %d", got, want)
	}
	if got, want := fees.GatewayFee.AmountIDR(), int64(domain.BankTransferFlatFeeIDR); got != want {
		t.Fatalf("gateway fee: got %d, want %d", got, want)
	}
	if got, want := fees.NetAmount.AmountIDR(), int64(107500); got != want { // 100000+3000+4500
		t.Fatalf("net amount: got %d, want %d", got, want)
	}
}

func TestFeeCalculator_CeilRounding(t *testing.T) {
	// 33333 * 0.03 = 999.99 -> ceil -> 1000, not truncated to 999.
	subtotal, err := domain.NewMoney(33333)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fees := (domain.FeeCalculator{}).Calculate(subtotal, domain.MethodBankTransfer, domain.FeeBearerBuyer)
	if got, want := fees.PlatformFee.AmountIDR(), int64(1000); got != want {
		t.Fatalf("expected ceil-rounded platform fee %d, got %d", want, got)
	}
}

func TestFeeCalculator_CreditCardFeeCap(t *testing.T) {
	// 1.9% of a very large subtotal must be capped at Rp 200,000.
	subtotal, err := domain.NewMoney(50_000_000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fees := (domain.FeeCalculator{}).Calculate(subtotal, domain.MethodCreditCard, domain.FeeBearerBuyer)
	if got, want := fees.GatewayFee.AmountIDR(), int64(domain.CreditCardFeeCapIDR); got != want {
		t.Fatalf("expected capped gateway fee %d, got %d", want, got)
	}
}

func TestFeeCalculator_OrganizerBearsFees(t *testing.T) {
	subtotal, err := domain.NewMoney(100000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fees := (domain.FeeCalculator{}).Calculate(subtotal, domain.MethodBankTransfer, domain.FeeBearerOrganizer)
	if got, want := fees.NetAmount.AmountIDR(), int64(100000); got != want {
		t.Fatalf("expected buyer to pay only subtotal when organizer bears fees: got %d, want %d", got, want)
	}
}
