package grpcclient

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	eventv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/event/v1"
)

type EventServiceClient struct {
	eventv1.EventServiceClient
	conn *grpc.ClientConn
}

func NewEventServiceClient(addr string) (*EventServiceClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &EventServiceClient{EventServiceClient: eventv1.NewEventServiceClient(conn), conn: conn}, nil
}

func (c *EventServiceClient) Close() error { return c.conn.Close() }
