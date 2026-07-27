package grpcclient

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	ticketingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/ticketing/v1"
)

type TicketServiceClient struct {
	ticketingv1.TicketServiceClient
	conn *grpc.ClientConn
}

func NewTicketServiceClient(addr string) (*TicketServiceClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &TicketServiceClient{TicketServiceClient: ticketingv1.NewTicketServiceClient(conn), conn: conn}, nil
}

func (c *TicketServiceClient) Close() error { return c.conn.Close() }
