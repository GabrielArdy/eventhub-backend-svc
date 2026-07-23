package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/port"
)

type StatsRepository struct {
	queries *sqlc.Queries
}

var _ port.StatsRepository = (*StatsRepository)(nil)

func NewStatsRepository(pool *pgxpool.Pool, q *sqlc.Queries) *StatsRepository {
	return &StatsRepository{queries: q}
}

func (r *StatsRepository) EnsureEvent(ctx context.Context, eventID, orgID string) error {
	return r.queries.EnsureEventStats(ctx, sqlc.EnsureEventStatsParams{EventID: eventID, OrgID: orgID})
}

func (r *StatsRepository) RecordPayment(ctx context.Context, eventID string, gross, platformFee, gatewayFee, net int64, day string) error {
	if err := r.queries.IncrementPaymentStats(ctx, sqlc.IncrementPaymentStatsParams{
		EventID:     eventID,
		Gross:       gross,
		PlatformFee: platformFee,
		GatewayFee:  gatewayFee,
		Net:         net,
	}); err != nil {
		return err
	}
	saleDate, err := time.Parse("2006-01-02", day)
	if err != nil {
		return err
	}
	return r.queries.UpsertDailySales(ctx, sqlc.UpsertDailySalesParams{
		EventID:    eventID,
		SaleDate:   pgtype.Date{Time: saleDate, Valid: true},
		RevenueIdr: gross,
	})
}

func (r *StatsRepository) RecordTicketIssued(ctx context.Context, eventID, ticketTypeID string) error {
	if err := r.queries.IncrementTicketSold(ctx, eventID); err != nil {
		return err
	}
	return r.queries.UpsertTicketTypeSales(ctx, sqlc.UpsertTicketTypeSalesParams{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
	})
}

func (r *StatsRepository) RecordCheckIn(ctx context.Context, eventID string) error {
	return r.queries.IncrementCheckinCount(ctx, eventID)
}

func (r *StatsRepository) RecordRefund(ctx context.Context, eventID string, amountIDR int64) error {
	return r.queries.IncrementRefundTotal(ctx, sqlc.IncrementRefundTotalParams{EventID: eventID, RefundTotalIdr: amountIDR})
}

func (r *StatsRepository) SetPayoutStatus(ctx context.Context, eventID, status string) error {
	return r.queries.SetPayoutStatus(ctx, sqlc.SetPayoutStatusParams{EventID: eventID, PayoutStatus: status})
}

func (r *StatsRepository) GetEventReport(ctx context.Context, eventID string) (*domain.EventReport, error) {
	row, err := r.queries.GetEventStatsByEventID(ctx, eventID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}

	byTypeRows, err := r.queries.ListTicketTypeSalesByEventID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	byType := make([]domain.TicketTypeSales, 0, len(byTypeRows))
	for _, r := range byTypeRows {
		byType = append(byType, domain.TicketTypeSales{TicketTypeID: r.TicketTypeID, Count: int(r.Count)})
	}

	dailyRows, err := r.queries.ListDailySalesByEventID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	daily := make([]domain.DailySales, 0, len(dailyRows))
	for _, d := range dailyRows {
		daily = append(daily, domain.DailySales{
			Date:       d.SaleDate.Time.Format("2006-01-02"),
			Count:      int(d.Count),
			RevenueIDR: d.RevenueIdr,
		})
	}

	return &domain.EventReport{
		Stats: domain.EventStats{
			EventID:      row.EventID,
			OrgID:        row.OrgID,
			TicketSold:   int(row.TicketSold),
			RevenueGross: row.RevenueGrossIdr,
			PlatformFee:  row.PlatformFeeIdr,
			GatewayFee:   row.GatewayFeeIdr,
			RevenueNet:   row.RevenueNetIdr,
			CheckinCount: int(row.CheckinCount),
			RefundTotal:  row.RefundTotalIdr,
			PayoutStatus: row.PayoutStatus,
		},
		ByTicketType: byType,
		DailySales:   daily,
	}, nil
}

func (r *StatsRepository) GetPlatformStats(ctx context.Context) (*domain.PlatformStats, error) {
	row, err := r.queries.GetPlatformStats(ctx)
	if err != nil {
		return nil, err
	}
	return &domain.PlatformStats{
		GMVIDR:               row.GmvIdr,
		ActiveOrganizerCount: int(row.ActiveOrganizerCount),
		EventCount:           int(row.EventCount),
		RefundRate:           row.RefundRate,
	}, nil
}
