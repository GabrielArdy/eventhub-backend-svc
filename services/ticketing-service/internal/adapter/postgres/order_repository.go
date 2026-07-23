package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

type OrderRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

var _ port.OrderRepository = (*OrderRepository)(nil)

func NewOrderRepository(pool *pgxpool.Pool, q *sqlc.Queries) *OrderRepository {
	return &OrderRepository{pool: pool, queries: q}
}

// Save persists the Order aggregate and its child Items in a single
// transaction. Items are immutable once created in this pass's scope (no
// UpdateOrderItem use case exists), so only a fresh (ID=="") Order ever
// has Items to insert.
func (r *OrderRepository) Save(ctx context.Context, o *domain.Order) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	q := r.queries.WithTx(tx)

	if o.ID == "" {
		row, err := q.InsertOrder(ctx, toInsertOrderParams(o))
		if err != nil {
			return err
		}
		o.ID = domain.OrderID(pgToUUID(row.ID))
		for i := range o.Items {
			if err := q.InsertOrderItem(ctx, toInsertOrderItemParams(o.ID, &o.Items[i])); err != nil {
				return err
			}
		}
	} else {
		if err := q.UpdateOrder(ctx, toUpdateOrderParams(o)); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *OrderRepository) FindByID(ctx context.Context, id domain.OrderID) (*domain.Order, error) {
	row, err := r.queries.GetOrderByID(ctx, uuidToPg(string(id)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	order := toDomainOrder(row)

	itemRows, err := r.queries.ListOrderItemsByOrderID(ctx, uuidToPg(string(id)))
	if err != nil {
		return nil, err
	}
	for _, itemRow := range itemRows {
		order.Items = append(order.Items, toDomainOrderItem(itemRow))
	}
	return order, nil
}

func (r *OrderRepository) FindExpirable(ctx context.Context, now time.Time, limit int) ([]*domain.Order, error) {
	rows, err := r.queries.ListExpirableOrders(ctx, sqlc.ListExpirableOrdersParams{
		ExpiresAt: toPgTimestamptz(now),
		RowLimit:  int32(limit),
	})
	if err != nil {
		return nil, err
	}
	orders := make([]*domain.Order, 0, len(rows))
	for _, row := range rows {
		order := toDomainOrder(row)
		itemRows, err := r.queries.ListOrderItemsByOrderID(ctx, row.ID)
		if err != nil {
			return nil, err
		}
		for _, itemRow := range itemRows {
			order.Items = append(order.Items, toDomainOrderItem(itemRow))
		}
		orders = append(orders, order)
	}
	return orders, nil
}

func (r *OrderRepository) SumActiveQuantity(ctx context.Context, userID string, ticketTypeID domain.TicketTypeID) (int, error) {
	sum, err := r.queries.SumActiveQuantityByUserAndTicketType(ctx, sqlc.SumActiveQuantityByUserAndTicketTypeParams{
		UserID:       userID,
		TicketTypeID: string(ticketTypeID),
	})
	if err != nil {
		return 0, err
	}
	return int(sum), nil
}
