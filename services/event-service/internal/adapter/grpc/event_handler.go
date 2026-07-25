// Package grpc is the inbound adapter — thin. Deserializes the request,
// calls exactly one use case, serializes the response. No business logic
// (07-backend-architecture.md §2.4).
package grpc

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	commonv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/common/v1"
	eventv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/event/v1"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/usecase"
)

type EventHandler struct {
	eventv1.UnimplementedEventServiceServer

	createEvent      *usecase.CreateEventUseCase
	getEvent         *usecase.GetEventUseCase
	listEvents       *usecase.ListEventsUseCase
	updateEvent      *usecase.UpdateEventUseCase
	setLayout        *usecase.SetLayoutUseCase
	addTicketType    *usecase.AddTicketTypeUseCase
	updateTicketType *usecase.UpdateTicketTypeUseCase
	publishEvent     *usecase.PublishEventUseCase
	cancelEvent      *usecase.CancelEventUseCase
	getPublicEvent   *usecase.GetPublicEventUseCase
	reserveQuota     *usecase.ReserveQuotaUseCase
	releaseQuota     *usecase.ReleaseQuotaUseCase
	setFeeBearer     *usecase.SetFeeBearerUseCase
	listPublished    *usecase.ListPublishedEventsUseCase
	geocodeSearch    *usecase.GeocodeSearchUseCase
	geocodeReverse   *usecase.GeocodeReverseUseCase
	finalizeLayout   *usecase.FinalizeLayoutUseCase
}

func NewEventHandler(
	createEvent *usecase.CreateEventUseCase,
	getEvent *usecase.GetEventUseCase,
	listEvents *usecase.ListEventsUseCase,
	updateEvent *usecase.UpdateEventUseCase,
	setLayout *usecase.SetLayoutUseCase,
	addTicketType *usecase.AddTicketTypeUseCase,
	updateTicketType *usecase.UpdateTicketTypeUseCase,
	publishEvent *usecase.PublishEventUseCase,
	cancelEvent *usecase.CancelEventUseCase,
	getPublicEvent *usecase.GetPublicEventUseCase,
	reserveQuota *usecase.ReserveQuotaUseCase,
	releaseQuota *usecase.ReleaseQuotaUseCase,
	setFeeBearer *usecase.SetFeeBearerUseCase,
	listPublished *usecase.ListPublishedEventsUseCase,
	geocodeSearch *usecase.GeocodeSearchUseCase,
	geocodeReverse *usecase.GeocodeReverseUseCase,
	finalizeLayout *usecase.FinalizeLayoutUseCase,
) *EventHandler {
	return &EventHandler{
		createEvent:      createEvent,
		getEvent:         getEvent,
		listEvents:       listEvents,
		updateEvent:      updateEvent,
		setLayout:        setLayout,
		addTicketType:    addTicketType,
		updateTicketType: updateTicketType,
		publishEvent:     publishEvent,
		cancelEvent:      cancelEvent,
		getPublicEvent:   getPublicEvent,
		reserveQuota:     reserveQuota,
		releaseQuota:     releaseQuota,
		setFeeBearer:     setFeeBearer,
		listPublished:    listPublished,
		geocodeSearch:    geocodeSearch,
		geocodeReverse:   geocodeReverse,
		finalizeLayout:   finalizeLayout,
	}
}

func (h *EventHandler) CreateEvent(ctx context.Context, req *eventv1.CreateEventRequest) (*eventv1.CreateEventResponse, error) {
	out, err := h.createEvent.Execute(ctx, usecase.CreateEventInput{
		OrgID:          req.GetOrgId(),
		Title:          req.GetTitle(),
		Description:    req.GetDescription(),
		Category:       req.GetCategory(),
		StartAt:        req.GetStartAt().AsTime(),
		EndAt:          req.GetEndAt().AsTime(),
		VenueType:      req.GetVenueType(),
		VenueAddress:   req.GetVenueAddress(),
		VenueOnlineURL: req.GetVenueOnlineUrl(),
		MaxCapacity:    int(req.GetMaxCapacity()),
		AgeRestricted:  req.GetAgeRestricted(),
		MinimumAge:     zeroToNilInt(int(req.GetMinimumAge())),
		PosterImageURL: zeroToNilStr(req.GetPosterImageUrl()),
		PosterThumbURL: zeroToNilStr(req.GetPosterThumbUrl()),
		VenueLatitude:  zeroToNilFloat(req.GetVenueLatitude()),
		VenueLongitude: zeroToNilFloat(req.GetVenueLongitude()),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.CreateEventResponse{EventId: out.EventID}, nil
}

func (h *EventHandler) GetEvent(ctx context.Context, req *eventv1.GetEventRequest) (*eventv1.GetEventResponse, error) {
	event, err := h.getEvent.Execute(ctx, req.GetEventId(), req.GetOrgId())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.GetEventResponse{Event: toProtoEvent(event)}, nil
}

func (h *EventHandler) ListEvents(ctx context.Context, req *eventv1.ListEventsRequest) (*eventv1.ListEventsResponse, error) {
	out, err := h.listEvents.Execute(ctx, usecase.ListEventsInput{
		OrgID:   req.GetOrgId(),
		Page:    int(req.GetPage().GetPage()),
		PerPage: int(req.GetPage().GetPerPage()),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	events := make([]*eventv1.Event, 0, len(out.Events))
	for _, e := range out.Events {
		events = append(events, toProtoEvent(e))
	}
	var totalPages int32
	if out.PerPage > 0 {
		totalPages = int32((out.Total + int64(out.PerPage) - 1) / int64(out.PerPage))
	}
	return &eventv1.ListEventsResponse{
		Events: events,
		Page: &commonv1.PageResponse{
			Page:       int32(out.Page),
			PerPage:    int32(out.PerPage),
			Total:      out.Total,
			TotalPages: totalPages,
		},
	}, nil
}

func (h *EventHandler) UpdateEvent(ctx context.Context, req *eventv1.UpdateEventRequest) (*eventv1.UpdateEventResponse, error) {
	event, err := h.updateEvent.Execute(ctx, usecase.UpdateEventInput{
		EventID:        req.GetEventId(),
		OrgID:          req.GetOrgId(),
		Title:          req.GetTitle(),
		Description:    req.GetDescription(),
		Category:       req.GetCategory(),
		StartAt:        req.GetStartAt().AsTime(),
		EndAt:          req.GetEndAt().AsTime(),
		VenueType:      req.GetVenueType(),
		VenueAddress:   req.GetVenueAddress(),
		VenueOnlineURL: req.GetVenueOnlineUrl(),
		MaxCapacity:    int(req.GetMaxCapacity()),
		AgeRestricted:  req.GetAgeRestricted(),
		MinimumAge:     zeroToNilInt(int(req.GetMinimumAge())),
		PosterImageURL: zeroToNilStr(req.GetPosterImageUrl()),
		PosterThumbURL: zeroToNilStr(req.GetPosterThumbUrl()),
		VenueLatitude:  zeroToNilFloat(req.GetVenueLatitude()),
		VenueLongitude: zeroToNilFloat(req.GetVenueLongitude()),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.UpdateEventResponse{Event: toProtoEvent(event)}, nil
}

func (h *EventHandler) SetLayout(ctx context.Context, req *eventv1.SetLayoutRequest) (*eventv1.SetLayoutResponse, error) {
	err := h.setLayout.Execute(ctx, usecase.SetLayoutInput{
		EventID: req.GetEventId(),
		OrgID:   req.GetOrgId(),
		Type:    req.GetType(),
		Data:    req.GetData(),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.SetLayoutResponse{Set: true}, nil
}

func (h *EventHandler) AddTicketType(ctx context.Context, req *eventv1.AddTicketTypeRequest) (*eventv1.AddTicketTypeResponse, error) {
	tt, err := h.addTicketType.Execute(ctx, usecase.AddTicketTypeInput{
		EventID:     req.GetEventId(),
		OrgID:       req.GetOrgId(),
		Name:        req.GetName(),
		PriceIDR:    req.GetPriceIdr(),
		Quota:       int(req.GetQuota()),
		SaleStartAt: req.GetSaleStartAt().AsTime(),
		SaleEndAt:   req.GetSaleEndAt().AsTime(),
		MaxPerUser:  int(req.GetMaxPerUser()),
		Code:        req.GetCode(),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.AddTicketTypeResponse{TicketType: toProtoTicketType(tt)}, nil
}

func (h *EventHandler) UpdateTicketType(ctx context.Context, req *eventv1.UpdateTicketTypeRequest) (*eventv1.UpdateTicketTypeResponse, error) {
	err := h.updateTicketType.Execute(ctx, usecase.UpdateTicketTypeInput{
		EventID:      req.GetEventId(),
		TicketTypeID: req.GetTicketTypeId(),
		OrgID:        req.GetOrgId(),
		Name:         req.GetName(),
		PriceIDR:     req.GetPriceIdr(),
		Quota:        int(req.GetQuota()),
		SaleStartAt:  req.GetSaleStartAt().AsTime(),
		SaleEndAt:    req.GetSaleEndAt().AsTime(),
		MaxPerUser:   int(req.GetMaxPerUser()),
		Active:       req.GetActive(),
		Code:         req.GetCode(),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.UpdateTicketTypeResponse{Updated: true}, nil
}

func (h *EventHandler) PublishEvent(ctx context.Context, req *eventv1.PublishEventRequest) (*eventv1.PublishEventResponse, error) {
	if err := h.publishEvent.Execute(ctx, req.GetEventId(), req.GetOrgId()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.PublishEventResponse{Status: string(domain.StatusPublished)}, nil
}

func (h *EventHandler) CancelEvent(ctx context.Context, req *eventv1.CancelEventRequest) (*eventv1.CancelEventResponse, error) {
	if err := h.cancelEvent.Execute(ctx, req.GetEventId(), req.GetOrgId(), req.GetReason()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.CancelEventResponse{Status: string(domain.StatusCancelled)}, nil
}

func (h *EventHandler) GetPublicEvent(ctx context.Context, req *eventv1.GetPublicEventRequest) (*eventv1.GetEventResponse, error) {
	event, err := h.getPublicEvent.Execute(ctx, req.GetEventId())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.GetEventResponse{Event: toProtoEvent(event)}, nil
}

func (h *EventHandler) ReserveTicketTypeQuota(ctx context.Context, req *eventv1.ReserveTicketTypeQuotaRequest) (*eventv1.ReserveTicketTypeQuotaResponse, error) {
	reserved, err := h.reserveQuota.Execute(ctx, req.GetTicketTypeId(), int(req.GetQuantity()))
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.ReserveTicketTypeQuotaResponse{Reserved: reserved}, nil
}

func (h *EventHandler) ReleaseTicketTypeQuota(ctx context.Context, req *eventv1.ReleaseTicketTypeQuotaRequest) (*eventv1.ReleaseTicketTypeQuotaResponse, error) {
	if err := h.releaseQuota.Execute(ctx, req.GetTicketTypeId(), int(req.GetQuantity())); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.ReleaseTicketTypeQuotaResponse{Released: true}, nil
}

func (h *EventHandler) SetFeeBearer(ctx context.Context, req *eventv1.SetFeeBearerRequest) (*eventv1.SetFeeBearerResponse, error) {
	if err := h.setFeeBearer.Execute(ctx, req.GetEventId(), req.GetOrgId(), req.GetFeeBearer()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.SetFeeBearerResponse{Set: true}, nil
}

func (h *EventHandler) ListPublishedEvents(ctx context.Context, req *eventv1.ListPublishedEventsRequest) (*eventv1.ListEventsResponse, error) {
	var from, to *time.Time
	if req.GetFrom() != nil {
		t := req.GetFrom().AsTime()
		from = &t
	}
	if req.GetTo() != nil {
		t := req.GetTo().AsTime()
		to = &t
	}
	out, err := h.listPublished.Execute(ctx, usecase.ListPublishedEventsInput{
		Category: req.GetCategory(),
		From:     from,
		To:       to,
		Page:     int(req.GetPage().GetPage()),
		PerPage:  int(req.GetPage().GetPerPage()),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	events := make([]*eventv1.Event, 0, len(out.Events))
	for _, e := range out.Events {
		events = append(events, toProtoEvent(e))
	}
	var totalPages int32
	if out.PerPage > 0 {
		totalPages = int32((out.Total + int64(out.PerPage) - 1) / int64(out.PerPage))
	}
	return &eventv1.ListEventsResponse{
		Events: events,
		Page: &commonv1.PageResponse{
			Page:       int32(out.Page),
			PerPage:    int32(out.PerPage),
			Total:      out.Total,
			TotalPages: totalPages,
		},
	}, nil
}

func (h *EventHandler) Geocode(ctx context.Context, req *eventv1.GeocodeRequest) (*eventv1.GeocodeResponse, error) {
	results, err := h.geocodeSearch.Execute(ctx, req.GetQuery())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	out := &eventv1.GeocodeResponse{}
	for _, r := range results {
		out.Results = append(out.Results, &eventv1.GeocodeResultProto{
			DisplayName: r.DisplayName,
			Latitude:    r.Latitude,
			Longitude:   r.Longitude,
		})
	}
	return out, nil
}

func (h *EventHandler) ReverseGeocode(ctx context.Context, req *eventv1.ReverseGeocodeRequest) (*eventv1.ReverseGeocodeResponse, error) {
	result, err := h.geocodeReverse.Execute(ctx, req.GetLatitude(), req.GetLongitude())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.ReverseGeocodeResponse{
		DisplayName: result.DisplayName,
		Latitude:    result.Latitude,
		Longitude:   result.Longitude,
	}, nil
}

func (h *EventHandler) FinalizeLayout(ctx context.Context, req *eventv1.FinalizeLayoutRequest) (*eventv1.FinalizeLayoutResponse, error) {
	if err := h.finalizeLayout.Execute(ctx, req.GetEventId(), req.GetOrgId()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &eventv1.FinalizeLayoutResponse{Status: string(domain.LayoutStatusFinalized)}, nil
}

func toProtoEvent(e *domain.Event) *eventv1.Event {
	pe := &eventv1.Event{
		Id:             string(e.ID),
		OrgId:          e.OrgID,
		Title:          e.Title,
		Description:    e.Description,
		Category:       e.Category,
		StartAt:        timestamppb.New(e.Schedule.StartAt),
		EndAt:          timestamppb.New(e.Schedule.EndAt),
		VenueType:      string(e.Venue.Type),
		VenueAddress:   e.Venue.Address,
		VenueOnlineUrl: e.Venue.OnlineURL,
		MaxCapacity:    int32(e.MaxCapacity),
		Status:         string(e.Status),
		CancelReason:   e.CancelReason,
		CreatedAt:      timestamppb.New(e.CreatedAt),
		FeeBearer:      string(e.FeeBearer),
		AgeRestricted:  e.AgeRestricted,
		MinimumAge:     int32(intOrZero(e.MinimumAge)),
		PosterImageUrl: strOrZero(e.PosterImageURL),
		PosterThumbUrl: strOrZero(e.PosterThumbURL),
		VenueLatitude:  floatOrZero(e.VenueLatitude),
		VenueLongitude: floatOrZero(e.VenueLongitude),
	}
	for i := range e.TicketTypes {
		pe.TicketTypes = append(pe.TicketTypes, toProtoTicketType(&e.TicketTypes[i]))
	}
	if e.Layout != nil {
		pe.Layout = &eventv1.EventLayout{Type: string(e.Layout.Type), Data: e.Layout.Data, Status: string(e.Layout.Status)}
	}
	return pe
}

func toProtoTicketType(tt *domain.TicketType) *eventv1.TicketType {
	return &eventv1.TicketType{
		Id:          string(tt.ID),
		Name:        tt.Name,
		Price:       &commonv1.Money{AmountIdr: tt.Price.AmountIDR()},
		Quota:       int32(tt.Quota),
		QuotaSold:   int32(tt.QuotaSold),
		SaleStartAt: timestamppb.New(tt.SaleStartAt),
		SaleEndAt:   timestamppb.New(tt.SaleEndAt),
		MaxPerUser:  int32(tt.MaxPerUser),
		Active:      tt.Active,
		Code:        tt.Code,
	}
}

func zeroToNilInt(i int) *int {
	if i == 0 {
		return nil
	}
	return &i
}

func zeroToNilStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func zeroToNilFloat(f float64) *float64 {
	if f == 0 {
		return nil
	}
	return &f
}

func intOrZero(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}

func strOrZero(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func floatOrZero(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}
