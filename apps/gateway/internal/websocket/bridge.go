package websocket

import (
	"context"
	"encoding/json"

	"github.com/nats-io/nats.go/jetstream"

	gatewaynats "github.com/eventhub-id/eventhub-backend/apps/gateway/internal/adapter/nats"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/grpcclient"
	eventv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/event/v1"
	reportingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/reporting/v1"
)

// Bridge wires the gateway's NATS consumers (adapter/nats) to the Hub —
// the only place that knows the room-naming convention
// (seatmap:<eventID>, checkin:<eventID>, dashboard:<eventID>) and the
// only place a NATS message ever gets translated into a Broadcast call.
type Bridge struct {
	hub             *Hub
	nats            *gatewaynats.Client
	eventClient     *grpcclient.EventServiceClient
	reportingClient *grpcclient.ReportingServiceClient
}

func NewBridge(hub *Hub, nats *gatewaynats.Client, eventClient *grpcclient.EventServiceClient, reportingClient *grpcclient.ReportingServiceClient) *Bridge {
	return &Bridge{hub: hub, nats: nats, eventClient: eventClient, reportingClient: reportingClient}
}

// Start subscribes every event this package cares about. Returns every
// ConsumeContext so the caller can Stop() them on shutdown, same pattern
// every backend service's wire.go already uses.
func (b *Bridge) Start(ctx context.Context) ([]jetstream.ConsumeContext, error) {
	var ccs []jetstream.ConsumeContext

	cc, err := b.nats.StartSeatLockedConsumer(ctx, func(ctx context.Context, p gatewaynats.SeatLockedPayload) error {
		return b.broadcastEvent("seatmap:"+p.EventID, "seat_locked", p)
	})
	if err != nil {
		return nil, err
	}
	ccs = append(ccs, cc)

	cc, err = b.nats.StartSeatReleasedConsumer(ctx, func(ctx context.Context, p gatewaynats.SeatReleasedPayload) error {
		return b.broadcastEvent("seatmap:"+p.EventID, "seat_released", p)
	})
	if err != nil {
		return nil, err
	}
	ccs = append(ccs, cc)

	cc, err = b.nats.StartSeatSoldConsumer(ctx, func(ctx context.Context, p gatewaynats.SeatSoldPayload) error {
		return b.broadcastEvent("seatmap:"+p.EventID, "seat_sold", p)
	})
	if err != nil {
		return nil, err
	}
	ccs = append(ccs, cc)

	cc, err = b.nats.StartCheckInRecordedConsumer(ctx, func(ctx context.Context, p gatewaynats.CheckInRecordedPayload) error {
		if err := b.broadcastEvent("checkin:"+p.EventID, "checkin_recorded", p); err != nil {
			return err
		}
		return b.pushDashboard(ctx, p.EventID)
	})
	if err != nil {
		return nil, err
	}
	ccs = append(ccs, cc)

	cc, err = b.nats.StartTicketIssuedConsumer(ctx, func(ctx context.Context, p gatewaynats.TicketIssuedPayload) error {
		return b.pushDashboard(ctx, p.EventID)
	})
	if err != nil {
		return nil, err
	}
	ccs = append(ccs, cc)

	cc, err = b.nats.StartPaymentSucceededConsumer(ctx, func(ctx context.Context, p gatewaynats.PaymentSucceededPayload) error {
		return b.pushDashboard(ctx, p.EventID)
	})
	if err != nil {
		return nil, err
	}
	ccs = append(ccs, cc)

	cc, err = b.nats.StartRefundCompletedConsumer(ctx, func(ctx context.Context, p gatewaynats.RefundCompletedPayload) error {
		return b.pushDashboard(ctx, p.EventID)
	})
	if err != nil {
		return nil, err
	}
	ccs = append(ccs, cc)

	return ccs, nil
}

// message is the envelope every WebSocket broadcast is wrapped in — a
// `type` discriminator plus the room-specific payload, so a frontend
// client can dispatch on msg.type instead of sniffing which fields are
// present to guess which of several possible payload shapes it received.
type message struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

func (b *Bridge) broadcastEvent(room, eventType string, v any) error {
	payload, err := json.Marshal(message{Type: eventType, Data: v})
	if err != nil {
		return err
	}
	b.hub.Broadcast(room, payload)
	return nil
}

// pushDashboard re-pulls the full report snapshot from reporting-service
// rather than have the gateway re-derive revenue/checkin totals itself
// from raw event deltas — that aggregation is reporting-service's job,
// not the hub's. GetPublicEvent resolves the event's owning org (no
// ownership check, safe for this server-side lookup — the caller-side
// authz already happened once at WS-subscribe time in handler.go).
func (b *Bridge) pushDashboard(ctx context.Context, eventID string) error {
	eventResp, err := b.eventClient.GetPublicEvent(ctx, &eventv1.GetPublicEventRequest{EventId: eventID})
	if err != nil {
		return err
	}
	report, err := b.reportingClient.GetEventReport(ctx, &reportingv1.GetEventReportRequest{
		EventId: eventID,
		OrgId:   eventResp.GetEvent().GetOrgId(),
	})
	if err != nil {
		return err
	}
	return b.broadcastEvent("dashboard:"+eventID, "dashboard_update", report)
}
