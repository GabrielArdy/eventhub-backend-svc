package domain

// Money is an integer minor-unit IDR amount — IDR has no minor unit in
// practice, but the value stays integer-only so arithmetic can never
// introduce float rounding bugs (10-database-design.md §Money Type).
// Arithmetic is intentionally not exposed yet — nothing in this service's
// current scope sums Money values; FeeCalculator (Payments context) is
// where that belongs when payment-service lands.
type Money struct {
	amountIDR int64
}

func NewMoney(amountIDR int64) (Money, error) {
	if amountIDR < 0 {
		return Money{}, ErrNegativeAmount
	}
	return Money{amountIDR: amountIDR}, nil
}

func (m Money) AmountIDR() int64 { return m.amountIDR }
