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
		return b.broadcastJSON("seatmap:"+p.EventID, p)
	})
	if err != nil {
		return nil, err
	}
	ccs = append(ccs, cc)

	cc, err = b.nats.StartSeatReleasedConsumer(ctx, func(ctx context.Context, p gatewaynats.SeatReleasedPayload) error {
		return b.broadcastJSON("seatmap:"+p.EventID, p)
	})
	if err != nil {
		return nil, err
	}
	ccs = append(ccs, cc)

	cc, err = b.nats.StartSeatSoldConsumer(ctx, func(ctx context.Context, p gatewaynats.SeatSoldPayload) error {
		return b.broadcastJSON("seatmap:"+p.EventID, p)
	})
	if err != nil {
		return nil, err
	}
	ccs = append(ccs, cc)

	cc, err = b.nats.StartCheckInRecordedConsumer(ctx, func(ctx context.Context, p gatewaynats.CheckInRecordedPayload) error {
		if err := b.broadcastJSON("checkin:"+p.EventID, p); err != nil {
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

func (b *Bridge) broadcastJSON(room string, v any) error {
	payload, err := json.Marshal(v)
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
	return b.broadcastJSON("dashboard:"+eventID, report)
}
