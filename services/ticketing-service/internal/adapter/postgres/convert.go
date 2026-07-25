package postgres

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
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

func fromPgTimestamptzPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	tm := t.Time
	return &tm
}

func toInsertOrderParams(o *domain.Order) sqlc.InsertOrderParams {
	return sqlc.InsertOrderParams{
		ID:             uuidToPg(string(o.ID)),
		UserID:         o.UserID,
		EventID:        o.EventID,
		Status:         sqlc.OrderStatus(o.Status),
		ExpiresAt:      toPgTimestamptz(o.ExpiresAt),
		SubtotalIdr:    o.Pricing.Subtotal.AmountIDR(),
		PlatformFeeIdr: o.Pricing.PlatformFee.AmountIDR(),
		GatewayFeeIdr:  o.Pricing.GatewayFee.AmountIDR(),
		TotalIdr:       o.Pricing.Total.AmountIDR(),
		CreatedAt:      toPgTimestamptz(o.CreatedAt),
		UpdatedAt:      toPgTimestamptz(o.UpdatedAt),
	}
}

func toUpdateOrderParams(o *domain.Order) sqlc.UpdateOrderParams {
	return sqlc.UpdateOrderParams{
		ID:        uuidToPg(string(o.ID)),
		Status:    sqlc.OrderStatus(o.Status),
		UpdatedAt: toPgTimestamptz(o.UpdatedAt),
	}
}

func toDomainOrder(row sqlc.Order) *domain.Order {
	subtotal, _ := domain.NewMoney(row.SubtotalIdr)
	platformFee, _ := domain.NewMoney(row.PlatformFeeIdr)
	gatewayFee, _ := domain.NewMoney(row.GatewayFeeIdr)
	total, _ := domain.NewMoney(row.TotalIdr)
	return &domain.Order{
		ID:        domain.OrderID(pgToUUID(row.ID)),
		UserID:    row.UserID,
		EventID:   row.EventID,
		Status:    domain.OrderStatus(row.Status),
		ExpiresAt: fromPgTimestamptz(row.ExpiresAt),
		Pricing: domain.OrderPricing{
			Subtotal:    subtotal,
			PlatformFee: platformFee,
			GatewayFee:  gatewayFee,
			Total:       total,
		},
		CreatedAt: fromPgTimestamptz(row.CreatedAt),
		UpdatedAt: fromPgTimestamptz(row.UpdatedAt),
	}
}

func toInsertOrderItemParams(orderID domain.OrderID, item *domain.OrderItem) sqlc.InsertOrderItemParams {
	return sqlc.InsertOrderItemParams{
		OrderID:        uuidToPg(string(orderID)),
		TicketTypeID:   string(item.TicketTypeID),
		Quantity:       int32(item.Quantity),
		UnitPriceIdr:   item.UnitPrice.AmountIDR(),
		SubtotalIdr:    item.Subtotal.AmountIDR(),
		SeatID:         item.SeatID,
		TicketTypeCode: item.TicketTypeCode,
	}
}

func toDomainOrderItem(row sqlc.OrderItem) domain.OrderItem {
	unitPrice, _ := domain.NewMoney(row.UnitPriceIdr)
	subtotal, _ := domain.NewMoney(row.SubtotalIdr)
	return domain.OrderItem{
		TicketTypeID:   domain.TicketTypeID(row.TicketTypeID),
		TicketTypeCode: row.TicketTypeCode,
		SeatID:         row.SeatID,
		Quantity:       int(row.Quantity),
		UnitPrice:      unitPrice,
		Subtotal:       subtotal,
	}
}
