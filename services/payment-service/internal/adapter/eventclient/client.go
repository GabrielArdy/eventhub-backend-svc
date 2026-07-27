// Package eventclient implements payment-service's port.EventServiceClient
// against event-service's GetPublicEvent RPC — the same M2M, no-ownership-
// check RPC ticketing-service already calls (05-domain-driven-design.md
// §6 Conformist pattern). Built once, serves two needs: EndAt anchors the
// D+7 payout sweep (FR-PAY-007), FeeBearer decides who pays the platform
// fee on a new payment (FR-ORG-012).
package eventclient

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	eventv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/event/v1"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

type Client struct {
	stub eventv1.EventServiceClient
	conn *grpc.ClientConn
}

var _ port.EventServiceClient = (*Client)(nil)

func Connect(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &Client{stub: eventv1.NewEventServiceClient(conn), conn: conn}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) GetEvent(ctx context.Context, eventID string) (*port.EventInfo, error) {
	resp, err := c.stub.GetPublicEvent(ctx, &eventv1.GetPublicEventRequest{EventId: eventID})
	if err != nil {
		return nil, err
	}
	event := resp.GetEvent()
	return &port.EventInfo{
		Status:    event.GetStatus(),
		OrgID:     event.GetOrgId(),
		EndAt:     event.GetEndAt().AsTime(),
		FeeBearer: event.GetFeeBearer(),
	}, nil
}
