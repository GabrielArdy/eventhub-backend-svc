// Package grpc is the inbound adapter — thin. Deserializes the request,
// calls exactly one use case, serializes the response. No business logic
// (07-backend-architecture.md §2.4).
package grpc

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	reportingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/reporting/v1"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/usecase"
)

type ReportingHandler struct {
	reportingv1.UnimplementedReportingServiceServer

	getEventReport   *usecase.GetEventReportUseCase
	getPlatformStats *usecase.GetPlatformStatsUseCase
}

func NewReportingHandler(getEventReport *usecase.GetEventReportUseCase, getPlatformStats *usecase.GetPlatformStatsUseCase) *ReportingHandler {
	return &ReportingHandler{getEventReport: getEventReport, getPlatformStats: getPlatformStats}
}

func (h *ReportingHandler) GetEventReport(ctx context.Context, req *reportingv1.GetEventReportRequest) (*reportingv1.EventReportResponse, error) {
	report, err := h.getEventReport.Execute(ctx, req.GetEventId(), req.GetOrgId())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return toProtoEventReport(report), nil
}

func (h *ReportingHandler) GetPlatformStats(ctx context.Context, req *reportingv1.GetPlatformStatsRequest) (*reportingv1.PlatformStatsResponse, error) {
	stats, err := h.getPlatformStats.Execute(ctx)
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &reportingv1.PlatformStatsResponse{
		GmvIdr:               stats.GMVIDR,
		ActiveOrganizerCount: int32(stats.ActiveOrganizerCount),
		EventCount:           int32(stats.EventCount),
		RefundRate:           stats.RefundRate,
	}, nil
}

func toProtoEventReport(r *domain.EventReport) *reportingv1.EventReportResponse {
	resp := &reportingv1.EventReportResponse{
		EventId:         r.Stats.EventID,
		TicketSold:      int32(r.Stats.TicketSold),
		RevenueGrossIdr: r.Stats.RevenueGross,
		PlatformFeeIdr:  r.Stats.PlatformFee,
		GatewayFeeIdr:   r.Stats.GatewayFee,
		RevenueNetIdr:   r.Stats.RevenueNet,
		CheckinCount:    int32(r.Stats.CheckinCount),
		RefundTotalIdr:  r.Stats.RefundTotal,
		PayoutStatus:    r.Stats.PayoutStatus,
	}
	for _, t := range r.ByTicketType {
		resp.ByTicketType = append(resp.ByTicketType, &reportingv1.TicketTypeSales{
			TicketTypeId: t.TicketTypeID,
			Count:        int32(t.Count),
		})
	}
	for _, d := range r.DailySales {
		resp.DailySales = append(resp.DailySales, &reportingv1.DailySales{
			Date:       d.Date,
			Count:      int32(d.Count),
			RevenueIdr: d.RevenueIDR,
		})
	}
	return resp
}
