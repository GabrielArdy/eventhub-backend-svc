package domain

import "math"

type FeeBearer string

const (
	FeeBearerBuyer     FeeBearer = "BUYER"
	FeeBearerOrganizer FeeBearer = "ORGANIZER"
)

// PlatformFeeRate is BR-PAY-003: platform fee = ceil(subtotal × 3%).
const PlatformFeeRate = 0.03

// Gateway fee schedule per 11-payment-module.md §9. EWALLET here stands
// in for GoPay/ShopeePay/OVO's shared 2.0% tier — DANA's distinct 1.5%
// tier would need a per-provider method rather than a method *type*, out
// of this pass's scope.
const (
	BankTransferFlatFeeIDR = 4500
	CreditCardFeeRate      = 0.019
	CreditCardFeeCapIDR    = 200000
	EwalletFeeRate         = 0.02
)

// FeeBreakdown mirrors the domain model's FeeBreakdown value object
// (05-domain-driven-design.md §3.4) — always Money, never computed
// client-side (11-payment-module.md §9).
type FeeBreakdown struct {
	GrossAmount Money // subtotal
	PlatformFee Money
	GatewayFee  Money
	NetAmount   Money // what the buyer actually pays when FeeBearerBuyer
}

// FeeCalculator is a pure function per 05-domain-driven-design.md §4:
// (GrossAmount, FeeBearer) -> FeeBreakdown, ceil-rounding per BR-PAY-003.
// InitiatePaymentUseCase resolves the bearer per-event via event-service's
// FeeBearer field (FR-ORG-012), falling back to FeeBearerBuyer.
type FeeCalculator struct{}

func (FeeCalculator) Calculate(subtotal Money, method PaymentMethod, bearer FeeBearer) FeeBreakdown {
	platformFee, _ := NewMoney(ceilAmount(subtotal.AmountIDR(), PlatformFeeRate))
	gatewayFee, _ := NewMoney(gatewayFeeFor(method, subtotal.AmountIDR()))

	net := subtotal
	if bearer == FeeBearerBuyer {
		net = subtotal.Add(platformFee).Add(gatewayFee)
	}
	return FeeBreakdown{
		GrossAmount: subtotal,
		PlatformFee: platformFee,
		GatewayFee:  gatewayFee,
		NetAmount:   net,
	}
}

func gatewayFeeFor(method PaymentMethod, subtotalIDR int64) int64 {
	switch method {
	case MethodBankTransfer:
		return BankTransferFlatFeeIDR
	case MethodCreditCard:
		fee := ceilAmount(subtotalIDR, CreditCardFeeRate)
		if fee > CreditCardFeeCapIDR {
			return CreditCardFeeCapIDR
		}
		return fee
	case MethodEwallet:
		return ceilAmount(subtotalIDR, EwalletFeeRate)
	default:
		return 0
	}
}

func ceilAmount(amountIDR int64, rate float64) int64 {
	return int64(math.Ceil(float64(amountIDR) * rate))
}
