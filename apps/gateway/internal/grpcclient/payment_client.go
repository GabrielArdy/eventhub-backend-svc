package grpcclient

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	paymentv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/payment/v1"
)

type PaymentServiceClient struct {
	paymentv1.PaymentServiceClient
	conn *grpc.ClientConn
}

func NewPaymentServiceClient(addr string) (*PaymentServiceClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &PaymentServiceClient{PaymentServiceClient: paymentv1.NewPaymentServiceClient(conn), conn: conn}, nil
}

func (c *PaymentServiceClient) Close() error { return c.conn.Close() }
