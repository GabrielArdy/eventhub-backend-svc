// Package orderclient implements payment-service's port.OrderServiceClient
// against ticketing-service's gRPC surface — the cross-bounded-context
// call documented in 05-domain-driven-design.md §6 (Conformist pattern).
package orderclient

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	ticketingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/ticketing/v1"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

type Client struct {
	stub ticketingv1.OrderServiceClient
	conn *grpc.ClientConn
}

var _ port.OrderServiceClient = (*Client)(nil)

func Connect(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &Client{stub: ticketingv1.NewOrderServiceClient(conn), conn: conn}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) GetOrder(ctx context.Context, orderID, userID string) (*port.OrderInfo, error) {
	resp, err := c.stub.GetOrder(ctx, &ticketingv1.GetOrderRequest{OrderId: orderID, UserId: userID})
	if err != nil {
		return nil, err
	}
	return &port.OrderInfo{
		Status:      resp.GetStatus(),
		UserID:      resp.GetUserId(),
		EventID:     resp.GetEventId(),
		SubtotalIDR: resp.GetSubtotalIdr(),
	}, nil
}

func (c *Client) ConfirmPaid(ctx context.Context, orderID string) error {
	_, err := c.stub.ConfirmOrderPaid(ctx, &ticketingv1.ConfirmOrderPaidRequest{OrderId: orderID})
	return err
}

func (c *Client) CancelOrder(ctx context.Context, orderID string) error {
	_, err := c.stub.CancelOrder(ctx, &ticketingv1.CancelOrderRequest{OrderId: orderID})
	return err
}

func (c *Client) RefundOrder(ctx context.Context, orderID string) error {
	_, err := c.stub.RefundOrder(ctx, &ticketingv1.RefundOrderRequest{OrderId: orderID})
	return err
}
