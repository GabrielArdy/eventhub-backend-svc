// Package eventclient implements ticketing-service's port.EventServiceClient
// against event-service's gRPC surface — the cross-bounded-context call
// documented in 05-domain-driven-design.md §6 (Conformist pattern).
package eventclient

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	eventv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/event/v1"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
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
	e := resp.GetEvent()
	info := &port.EventInfo{
		Status:        e.GetStatus(),
		TicketTypes:   make(map[string]port.TicketTypeInfo, len(e.GetTicketTypes())),
		AgeRestricted: e.GetAgeRestricted(),
		MinimumAge:    int(e.GetMinimumAge()),
	}
	if layout := e.GetLayout(); layout != nil {
		info.LayoutType = layout.GetType()
		info.LayoutData = layout.GetData()
	}
	for _, tt := range e.GetTicketTypes() {
		info.TicketTypes[tt.GetId()] = port.TicketTypeInfo{
			PriceIDR:    tt.GetPrice().GetAmountIdr(),
			MaxPerUser:  int(tt.GetMaxPerUser()),
			Active:      tt.GetActive(),
			SaleStartAt: tt.GetSaleStartAt().AsTime(),
			SaleEndAt:   tt.GetSaleEndAt().AsTime(),
			Code:        tt.GetCode(),
		}
	}
	return info, nil
}

func (c *Client) ReserveQuota(ctx context.Context, ticketTypeID string, qty int) (bool, error) {
	resp, err := c.stub.ReserveTicketTypeQuota(ctx, &eventv1.ReserveTicketTypeQuotaRequest{
		TicketTypeId: ticketTypeID,
		Quantity:     int32(qty),
	})
	if err != nil {
		return false, err
	}
	return resp.GetReserved(), nil
}

func (c *Client) ReleaseQuota(ctx context.Context, ticketTypeID string, qty int) error {
	_, err := c.stub.ReleaseTicketTypeQuota(ctx, &eventv1.ReleaseTicketTypeQuotaRequest{
		TicketTypeId: ticketTypeID,
		Quantity:     int32(qty),
	})
	return err
}
