package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/common/v1"
	eventv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/event/v1"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/grpcclient"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/reqctx"
)

type EventHandler struct {
	events *grpcclient.EventServiceClient
}

func NewEventHandler(events *grpcclient.EventServiceClient) *EventHandler {
	return &EventHandler{events: events}
}

func orgIDFromCtx(ctx context.Context) string {
	orgID, _ := ctx.Value(reqctx.OrgIDKey).(string)
	return orgID
}

func (h *EventHandler) CreateEvent(ctx context.Context, request generated.CreateEventRequestObject) (generated.CreateEventResponseObject, error) {
	body := request.Body
	resp, err := h.events.CreateEvent(ctx, &eventv1.CreateEventRequest{
		OrgId:          orgIDFromCtx(ctx),
		Title:          body.Title,
		Description:    derefStr(body.Description),
		Category:       derefStr(body.Category),
		StartAt:        timestampFromTime(body.StartAt),
		EndAt:          timestampFromTime(body.EndAt),
		VenueType:      string(body.VenueType),
		VenueAddress:   derefStr(body.VenueAddress),
		VenueOnlineUrl: derefStr(body.VenueOnlineUrl),
		MaxCapacity:    int32(body.MaxCapacity),
		AgeRestricted:  derefBool(body.AgeRestricted),
		MinimumAge:     int32(derefInt(body.MinimumAge)),
		PosterImageUrl: derefStr(body.PosterImageUrl),
		PosterThumbUrl: derefStr(body.PosterThumbUrl),
		VenueLatitude:  derefFloat(body.VenueLatitude),
		VenueLongitude: derefFloat(body.VenueLongitude),
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusBadRequest:
			return generated.CreateEvent400JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	getResp, err := h.events.GetEvent(ctx, &eventv1.GetEventRequest{EventId: resp.EventId, OrgId: orgIDFromCtx(ctx)})
	if err != nil {
		apiErr := mapGRPCError(err)
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	return generated.CreateEvent201JSONResponse{Success: true, Data: toEventObject(getResp.Event)}, nil
}

func (h *EventHandler) ListEvents(ctx context.Context, request generated.ListEventsRequestObject) (generated.ListEventsResponseObject, error) {
	page, perPage := 1, 20
	if request.Params.Page != nil {
		page = *request.Params.Page
	}
	if request.Params.PerPage != nil {
		perPage = *request.Params.PerPage
	}
	resp, err := h.events.ListEvents(ctx, &eventv1.ListEventsRequest{
		OrgId: orgIDFromCtx(ctx),
		Page:  &commonv1.PageRequest{Page: int32(page), PerPage: int32(perPage)},
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.ListEvents200JSONResponse{Success: true}
	events := make([]generated.EventObject, 0, len(resp.Events))
	for _, e := range resp.Events {
		events = append(events, toEventObject(e))
	}
	out.Data.Events = &events
	if resp.Page != nil {
		p := int(resp.Page.Page)
		pp := int(resp.Page.PerPage)
		total := resp.Page.Total
		tp := int(resp.Page.TotalPages)
		out.Data.Page = &p
		out.Data.PerPage = &pp
		out.Data.Total = &total
		out.Data.TotalPages = &tp
	}
	return out, nil
}

func (h *EventHandler) GetEvent(ctx context.Context, request generated.GetEventRequestObject) (generated.GetEventResponseObject, error) {
	resp, err := h.events.GetEvent(ctx, &eventv1.GetEventRequest{EventId: request.Id, OrgId: orgIDFromCtx(ctx)})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.GetEvent404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.GetEvent403JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	return generated.GetEvent200JSONResponse{Success: true, Data: toEventObject(resp.Event)}, nil
}

func (h *EventHandler) UpdateEvent(ctx context.Context, request generated.UpdateEventRequestObject) (generated.UpdateEventResponseObject, error) {
	body := request.Body
	resp, err := h.events.UpdateEvent(ctx, &eventv1.UpdateEventRequest{
		EventId:        request.Id,
		OrgId:          orgIDFromCtx(ctx),
		Title:          body.Title,
		Description:    derefStr(body.Description),
		Category:       derefStr(body.Category),
		StartAt:        timestampFromTime(body.StartAt),
		EndAt:          timestampFromTime(body.EndAt),
		VenueType:      string(body.VenueType),
		VenueAddress:   derefStr(body.VenueAddress),
		VenueOnlineUrl: derefStr(body.VenueOnlineUrl),
		MaxCapacity:    int32(body.MaxCapacity),
		AgeRestricted:  derefBool(body.AgeRestricted),
		MinimumAge:     int32(derefInt(body.MinimumAge)),
		PosterImageUrl: derefStr(body.PosterImageUrl),
		PosterThumbUrl: derefStr(body.PosterThumbUrl),
		VenueLatitude:  derefFloat(body.VenueLatitude),
		VenueLongitude: derefFloat(body.VenueLongitude),
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusBadRequest:
			return generated.UpdateEvent400JSONResponse(errorBody(apiErr)), nil
		case http.StatusNotFound:
			return generated.UpdateEvent404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.UpdateEvent403JSONResponse(errorBody(apiErr)), nil
		case http.StatusConflict:
			return generated.UpdateEvent409JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	return generated.UpdateEvent200JSONResponse{Success: true, Data: toEventObject(resp.Event)}, nil
}

func (h *EventHandler) PublishEvent(ctx context.Context, request generated.PublishEventRequestObject) (generated.PublishEventResponseObject, error) {
	resp, err := h.events.PublishEvent(ctx, &eventv1.PublishEventRequest{EventId: request.Id, OrgId: orgIDFromCtx(ctx)})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.PublishEvent404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.PublishEvent403JSONResponse(errorBody(apiErr)), nil
		case http.StatusConflict:
			return generated.PublishEvent409JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	out := generated.PublishEvent200JSONResponse{Success: true}
	out.Data.Status = &resp.Status
	return out, nil
}

func (h *EventHandler) CancelEvent(ctx context.Context, request generated.CancelEventRequestObject) (generated.CancelEventResponseObject, error) {
	resp, err := h.events.CancelEvent(ctx, &eventv1.CancelEventRequest{
		EventId: request.Id,
		OrgId:   orgIDFromCtx(ctx),
		Reason:  request.Body.Reason,
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.CancelEvent404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.CancelEvent403JSONResponse(errorBody(apiErr)), nil
		case http.StatusConflict:
			return generated.CancelEvent409JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	out := generated.CancelEvent200JSONResponse{Success: true}
	out.Data.Status = &resp.Status
	return out, nil
}

func (h *EventHandler) SetEventLayout(ctx context.Context, request generated.SetEventLayoutRequestObject) (generated.SetEventLayoutResponseObject, error) {
	data, err := json.Marshal(request.Body.Data)
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, errorBody(apiError{HTTPStatus: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid layout data"}))
	}
	_, err = h.events.SetLayout(ctx, &eventv1.SetLayoutRequest{
		EventId: request.Id,
		OrgId:   orgIDFromCtx(ctx),
		Type:    string(request.Body.Type),
		Data:    data,
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.SetEventLayout404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.SetEventLayout403JSONResponse(errorBody(apiErr)), nil
		case http.StatusConflict:
			return generated.SetEventLayout409JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	set := true
	out := generated.SetEventLayout200JSONResponse{Success: true}
	out.Data.Set = &set
	return out, nil
}

func (h *EventHandler) AddTicketType(ctx context.Context, request generated.AddTicketTypeRequestObject) (generated.AddTicketTypeResponseObject, error) {
	body := request.Body
	resp, err := h.events.AddTicketType(ctx, &eventv1.AddTicketTypeRequest{
		EventId:     request.Id,
		OrgId:       orgIDFromCtx(ctx),
		Name:        body.Name,
		PriceIdr:    body.PriceIdr,
		Quota:       int32(body.Quota),
		SaleStartAt: timestampFromTime(body.SaleStartAt),
		SaleEndAt:   timestampFromTime(body.SaleEndAt),
		MaxPerUser:  int32(body.MaxPerUser),
		Code:        derefStr(body.Code),
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusBadRequest:
			return generated.AddTicketType400JSONResponse(errorBody(apiErr)), nil
		case http.StatusNotFound:
			return generated.AddTicketType404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.AddTicketType403JSONResponse(errorBody(apiErr)), nil
		case http.StatusConflict:
			return generated.AddTicketType409JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	return generated.AddTicketType201JSONResponse{Success: true, Data: toTicketTypeObject(resp.TicketType)}, nil
}

func (h *EventHandler) SetFeeBearer(ctx context.Context, request generated.SetFeeBearerRequestObject) (generated.SetFeeBearerResponseObject, error) {
	_, err := h.events.SetFeeBearer(ctx, &eventv1.SetFeeBearerRequest{
		EventId:   request.Id,
		OrgId:     orgIDFromCtx(ctx),
		FeeBearer: string(request.Body.FeeBearer),
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusBadRequest:
			return generated.SetFeeBearer400JSONResponse(errorBody(apiErr)), nil
		case http.StatusNotFound:
			return generated.SetFeeBearer404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.SetFeeBearer403JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	set := true
	out := generated.SetFeeBearer200JSONResponse{Success: true}
	out.Data.Set = &set
	return out, nil
}

func (h *EventHandler) ListPublishedEvents(ctx context.Context, request generated.ListPublishedEventsRequestObject) (generated.ListPublishedEventsResponseObject, error) {
	page, perPage := 1, 20
	if request.Params.Page != nil {
		page = *request.Params.Page
	}
	if request.Params.PerPage != nil {
		perPage = *request.Params.PerPage
	}
	req := &eventv1.ListPublishedEventsRequest{
		Page: &commonv1.PageRequest{Page: int32(page), PerPage: int32(perPage)},
	}
	if request.Params.Category != nil {
		req.Category = *request.Params.Category
	}
	if request.Params.From != nil {
		req.From = timestampFromTime(*request.Params.From)
	}
	if request.Params.To != nil {
		req.To = timestampFromTime(*request.Params.To)
	}
	resp, err := h.events.ListPublishedEvents(ctx, req)
	if err != nil {
		apiErr := mapGRPCError(err)
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.ListPublishedEvents200JSONResponse{Success: true}
	events := make([]generated.EventObject, 0, len(resp.Events))
	for _, e := range resp.Events {
		events = append(events, toEventObject(e))
	}
	out.Data.Events = &events
	if resp.Page != nil {
		p := int(resp.Page.Page)
		pp := int(resp.Page.PerPage)
		total := resp.Page.Total
		tp := int(resp.Page.TotalPages)
		out.Data.Page = &p
		out.Data.PerPage = &pp
		out.Data.Total = &total
		out.Data.TotalPages = &tp
	}
	return out, nil
}

func (h *EventHandler) FinalizeEventLayout(ctx context.Context, request generated.FinalizeEventLayoutRequestObject) (generated.FinalizeEventLayoutResponseObject, error) {
	resp, err := h.events.FinalizeLayout(ctx, &eventv1.FinalizeLayoutRequest{EventId: request.Id, OrgId: orgIDFromCtx(ctx)})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.FinalizeEventLayout404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.FinalizeEventLayout403JSONResponse(errorBody(apiErr)), nil
		case http.StatusConflict:
			return generated.FinalizeEventLayout409JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	out := generated.FinalizeEventLayout200JSONResponse{Success: true}
	status := generated.FinalizeLayoutResponseDataStatus(resp.Status)
	out.Data.Status = &status
	return out, nil
}

func (h *EventHandler) GeocodeSearch(ctx context.Context, request generated.GeocodeSearchRequestObject) (generated.GeocodeSearchResponseObject, error) {
	resp, err := h.events.Geocode(ctx, &eventv1.GeocodeRequest{Query: request.Params.Query})
	if err != nil {
		apiErr := mapGRPCError(err)
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.GeocodeSearch200JSONResponse{Success: true}
	results := make([]generated.GeocodeResultObject, 0, len(resp.Results))
	for _, r := range resp.Results {
		results = append(results, generated.GeocodeResultObject{
			DisplayName: strPtr(r.DisplayName),
			Latitude:    float64Ptr(r.Latitude),
			Longitude:   float64Ptr(r.Longitude),
		})
	}
	out.Data.Results = &results
	return out, nil
}

func (h *EventHandler) GeocodeReverse(ctx context.Context, request generated.GeocodeReverseRequestObject) (generated.GeocodeReverseResponseObject, error) {
	resp, err := h.events.ReverseGeocode(ctx, &eventv1.ReverseGeocodeRequest{Latitude: request.Params.Lat, Longitude: request.Params.Lng})
	if err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusNotFound {
			return generated.GeocodeReverse404JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.GeocodeReverse200JSONResponse{Success: true}
	out.Data.DisplayName = strPtr(resp.DisplayName)
	out.Data.Latitude = float64Ptr(resp.Latitude)
	out.Data.Longitude = float64Ptr(resp.Longitude)
	return out, nil
}

func (h *EventHandler) UpdateTicketType(ctx context.Context, request generated.UpdateTicketTypeRequestObject) (generated.UpdateTicketTypeResponseObject, error) {
	body := request.Body
	_, err := h.events.UpdateTicketType(ctx, &eventv1.UpdateTicketTypeRequest{
		EventId:      request.Id,
		TicketTypeId: request.TicketTypeId,
		OrgId:        orgIDFromCtx(ctx),
		Name:         body.Name,
		PriceIdr:     body.PriceIdr,
		Quota:        int32(body.Quota),
		SaleStartAt:  timestampFromTime(body.SaleStartAt),
		SaleEndAt:    timestampFromTime(body.SaleEndAt),
		MaxPerUser:   int32(body.MaxPerUser),
		Active:       body.Active,
		Code:         derefStr(body.Code),
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusNotFound:
			return generated.UpdateTicketType404JSONResponse(errorBody(apiErr)), nil
		case http.StatusForbidden:
			return generated.UpdateTicketType403JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	updated := true
	out := generated.UpdateTicketType200JSONResponse{Success: true}
	out.Data.Updated = &updated
	return out, nil
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func timestampFromTime(t time.Time) *timestamppb.Timestamp {
	return timestamppb.New(t)
}

func toEventObject(e *eventv1.Event) generated.EventObject {
	startAt := e.GetStartAt().AsTime()
	endAt := e.GetEndAt().AsTime()
	createdAt := e.GetCreatedAt().AsTime()
	status := generated.EventObjectStatus(e.GetStatus())
	venueType := generated.EventObjectVenueType(e.GetVenueType())

	obj := generated.EventObject{
		Id:             strPtr(e.GetId()),
		OrgId:          strPtr(e.GetOrgId()),
		Title:          strPtr(e.GetTitle()),
		Description:    strPtr(e.GetDescription()),
		Category:       strPtr(e.GetCategory()),
		StartAt:        &startAt,
		EndAt:          &endAt,
		VenueType:      &venueType,
		VenueAddress:   strPtr(e.GetVenueAddress()),
		VenueOnlineUrl: strPtr(e.GetVenueOnlineUrl()),
		MaxCapacity:    intPtr(int(e.GetMaxCapacity())),
		Status:         &status,
		CancelReason:   strPtr(e.GetCancelReason()),
		CreatedAt:      &createdAt,
	}
	if fb := generated.EventObjectFeeBearer(e.GetFeeBearer()); fb != "" {
		obj.FeeBearer = &fb
	}
	obj.AgeRestricted = boolPtr(e.GetAgeRestricted())
	if e.GetMinimumAge() != 0 {
		obj.MinimumAge = intPtr(int(e.GetMinimumAge()))
	}
	if e.GetPosterImageUrl() != "" {
		obj.PosterImageUrl = strPtr(e.GetPosterImageUrl())
	}
	if e.GetPosterThumbUrl() != "" {
		obj.PosterThumbUrl = strPtr(e.GetPosterThumbUrl())
	}
	if e.GetVenueLatitude() != 0 {
		obj.VenueLatitude = float64Ptr(e.GetVenueLatitude())
	}
	if e.GetVenueLongitude() != 0 {
		obj.VenueLongitude = float64Ptr(e.GetVenueLongitude())
	}
	ticketTypes := make([]generated.TicketTypeObject, 0, len(e.GetTicketTypes()))
	for _, tt := range e.GetTicketTypes() {
		ticketTypes = append(ticketTypes, toTicketTypeObject(tt))
	}
	obj.TicketTypes = &ticketTypes
	if e.GetLayout() != nil {
		var data map[string]any
		_ = json.Unmarshal(e.GetLayout().GetData(), &data)
		layoutType := generated.EventLayoutObjectType(e.GetLayout().GetType())
		layoutStatus := generated.EventLayoutObjectStatus(e.GetLayout().GetStatus())
		obj.Layout = &generated.EventLayoutObject{Type: &layoutType, Data: &data, Status: &layoutStatus}
	}
	return obj
}

func toTicketTypeObject(tt *eventv1.TicketType) generated.TicketTypeObject {
	saleStartAt := tt.GetSaleStartAt().AsTime()
	saleEndAt := tt.GetSaleEndAt().AsTime()
	return generated.TicketTypeObject{
		Id:          strPtr(tt.GetId()),
		Name:        strPtr(tt.GetName()),
		Code:        strPtr(tt.GetCode()),
		PriceIdr:    int64Ptr(tt.GetPrice().GetAmountIdr()),
		Quota:       intPtr(int(tt.GetQuota())),
		QuotaSold:   intPtr(int(tt.GetQuotaSold())),
		SaleStartAt: &saleStartAt,
		SaleEndAt:   &saleEndAt,
		MaxPerUser:  intPtr(int(tt.GetMaxPerUser())),
		Active:      boolPtr(tt.GetActive()),
	}
}

func strPtr(s string) *string       { return &s }
func intPtr(i int) *int             { return &i }
func int64Ptr(i int64) *int64       { return &i }
func boolPtr(b bool) *bool          { return &b }
func float64Ptr(f float64) *float64 { return &f }

func derefBool(b *bool) bool {
	if b == nil {
		return false
	}
	return *b
}

func derefInt(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}

func derefFloat(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}
