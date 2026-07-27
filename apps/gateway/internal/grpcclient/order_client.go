package grpcclient

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	ticketingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/ticketing/v1"
)

type OrderServiceClient struct {
	ticketingv1.OrderServiceClient
	conn *grpc.ClientConn
}

func NewOrderServiceClient(addr string) (*OrderServiceClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &OrderServiceClient{OrderServiceClient: ticketingv1.NewOrderServiceClient(conn), conn: conn}, nil
}

func (c *OrderServiceClient) Close() error { return c.conn.Close() }
