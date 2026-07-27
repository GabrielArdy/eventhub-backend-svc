package postgres

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
)

func uuidToPg(id string) pgtype.UUID {
	if id == "" {
		return pgtype.UUID{}
	}
	parsed, err := uuid.Parse(id)
	if err != nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: parsed, Valid: true}
}

func pgToUUID(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return uuid.UUID(id.Bytes).String()
}

func toPgTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func fromPgTimestamptz(t pgtype.Timestamptz) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}

func toInsertPaymentParams(p *domain.Payment) sqlc.InsertPaymentParams {
	return sqlc.InsertPaymentParams{
		OrderID:        p.OrderID,
		EventID:        p.EventID,
		UserID:         p.UserID,
		Method:         sqlc.PaymentMethod(p.Method),
		Channel:        string(p.Channel),
		Status:         sqlc.PaymentStatus(p.Status),
		IdempotencyKey: p.IdempotencyKey,
		SubtotalIdr:    p.Fees.GrossAmount.AmountIDR(),
		PlatformFeeIdr: p.Fees.PlatformFee.AmountIDR(),
		GatewayFeeIdr:  p.Fees.GatewayFee.AmountIDR(),
		TotalIdr:       p.Fees.NetAmount.AmountIDR(),
		VaNumber:       p.Instructions.VANumber,
		BankCode:       p.Instructions.BankCode,
		RedirectUrl:    p.Instructions.RedirectURL,
		ExpiresAt:      toPgTimestamptz(p.ExpiresAt),
		CreatedAt:      toPgTimestamptz(p.CreatedAt),
		UpdatedAt:      toPgTimestamptz(p.UpdatedAt),
	}
}

func toDomainPayment(row sqlc.Payment) *domain.Payment {
	subtotal, _ := domain.NewMoney(row.SubtotalIdr)
	platformFee, _ := domain.NewMoney(row.PlatformFeeIdr)
	gatewayFee, _ := domain.NewMoney(row.GatewayFeeIdr)
	total, _ := domain.NewMoney(row.TotalIdr)
	return &domain.Payment{
		ID:             domain.PaymentID(pgToUUID(row.ID)),
		OrderID:        row.OrderID,
		EventID:        row.EventID,
		UserID:         row.UserID,
		Method:         domain.PaymentMethod(row.Method),
		Channel:        domain.PaymentChannel(row.Channel),
		Status:         domain.PaymentStatus(row.Status),
		IdempotencyKey: row.IdempotencyKey,
		Fees: domain.FeeBreakdown{
			GrossAmount: subtotal,
			PlatformFee: platformFee,
			GatewayFee:  gatewayFee,
			NetAmount:   total,
		},
		Instructions: domain.GatewayInstructions{
			GatewayTxnID: row.IdempotencyKey,
			VANumber:     row.VaNumber,
			BankCode:     row.BankCode,
			RedirectURL:  row.RedirectUrl,
		},
		ExpiresAt: fromPgTimestamptz(row.ExpiresAt),
		CreatedAt: fromPgTimestamptz(row.CreatedAt),
		UpdatedAt: fromPgTimestamptz(row.UpdatedAt),
	}
}
