package grpcclient

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	notificationv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/notification/v1"
)

type NotificationServiceClient struct {
	notificationv1.NotificationServiceClient
	conn *grpc.ClientConn
}

func NewNotificationServiceClient(addr string) (*NotificationServiceClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &NotificationServiceClient{NotificationServiceClient: notificationv1.NewNotificationServiceClient(conn), conn: conn}, nil
}

func (c *NotificationServiceClient) Close() error { return c.conn.Close() }
