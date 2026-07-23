package domain

// Money is an integer minor-unit IDR amount, arithmetic only through
// these methods — never a float, so rounding bugs are structurally
// impossible (10-database-design.md §Money Type).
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

func (m Money) Add(other Money) Money {
	return Money{amountIDR: m.amountIDR + other.amountIDR}
}

func (m Money) MultiplyInt(n int) Money {
	return Money{amountIDR: m.amountIDR * int64(n)}
}
