package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"

	reportingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/reporting/v1"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/grpcclient"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/reqctx"
)

type ReportingHandler struct {
	reporting *grpcclient.ReportingServiceClient
}

func NewReportingHandler(reporting *grpcclient.ReportingServiceClient) *ReportingHandler {
	return &ReportingHandler{reporting: reporting}
}

func orgIDFromReqCtx(ctx context.Context) string {
	orgID, _ := ctx.Value(reqctx.OrgIDKey).(string)
	return orgID
}

func parseDateOrZero(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}
	}
	return t
}

func (h *ReportingHandler) GetEventReport(ctx context.Context, request generated.GetEventReportRequestObject) (generated.GetEventReportResponseObject, error) {
	resp, err := h.reporting.GetEventReport(ctx, &reportingv1.GetEventReportRequest{EventId: request.Id, OrgId: orgIDFromReqCtx(ctx)})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.GetEventReport404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.GetEventReport403JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	out := generated.GetEventReport200JSONResponse{Success: true}
	out.Data.EventId = strPtr(resp.GetEventId())
	out.Data.TicketSold = intPtr(int(resp.GetTicketSold()))
	out.Data.RevenueGrossIdr = int64Ptr(resp.GetRevenueGrossIdr())
	out.Data.PlatformFeeIdr = int64Ptr(resp.GetPlatformFeeIdr())
	out.Data.GatewayFeeIdr = int64Ptr(resp.GetGatewayFeeIdr())
	out.Data.RevenueNetIdr = int64Ptr(resp.GetRevenueNetIdr())
	out.Data.CheckinCount = intPtr(int(resp.GetCheckinCount()))
	out.Data.RefundTotalIdr = int64Ptr(resp.GetRefundTotalIdr())
	payoutStatus := generated.EventReportObjectPayoutStatus(resp.GetPayoutStatus())
	out.Data.PayoutStatus = &payoutStatus
	byType := make([]generated.TicketTypeSalesObject, 0, len(resp.GetByTicketType()))
	for _, t := range resp.GetByTicketType() {
		byType = append(byType, generated.TicketTypeSalesObject{
			TicketTypeId: strPtr(t.GetTicketTypeId()),
			Count:        intPtr(int(t.GetCount())),
		})
	}
	out.Data.ByTicketType = &byType
	daily := make([]generated.DailySalesObject, 0, len(resp.GetDailySales()))
	for _, d := range resp.GetDailySales() {
		date := openapi_types.Date{Time: parseDateOrZero(d.GetDate())}
		daily = append(daily, generated.DailySalesObject{
			Date:       &date,
			Count:      intPtr(int(d.GetCount())),
			RevenueIdr: int64Ptr(d.GetRevenueIdr()),
		})
	}
	out.Data.DailySales = &daily
	return out, nil
}

func (h *ReportingHandler) GetPlatformStats(ctx context.Context, request generated.GetPlatformStatsRequestObject) (generated.GetPlatformStatsResponseObject, error) {
	resp, err := h.reporting.GetPlatformStats(ctx, &reportingv1.GetPlatformStatsRequest{})
	if err != nil {
		apiErr := mapGRPCError(err)
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.GetPlatformStats200JSONResponse{Success: true}
	out.Data.GmvIdr = int64Ptr(resp.GetGmvIdr())
	out.Data.ActiveOrganizerCount = intPtr(int(resp.GetActiveOrganizerCount()))
	out.Data.EventCount = intPtr(int(resp.GetEventCount()))
	return out, nil
}
