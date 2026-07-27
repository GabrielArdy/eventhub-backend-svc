package grpcclient

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	reportingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/reporting/v1"
)

type ReportingServiceClient struct {
	reportingv1.ReportingServiceClient
	conn *grpc.ClientConn
}

func NewReportingServiceClient(addr string) (*ReportingServiceClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &ReportingServiceClient{ReportingServiceClient: reportingv1.NewReportingServiceClient(conn), conn: conn}, nil
}

func (c *ReportingServiceClient) Close() error { return c.conn.Close() }
