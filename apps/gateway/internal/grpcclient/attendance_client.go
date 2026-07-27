package grpcclient

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	attendancev1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/attendance/v1"
)

type AttendanceServiceClient struct {
	attendancev1.AttendanceServiceClient
	conn *grpc.ClientConn
}

func NewAttendanceServiceClient(addr string) (*AttendanceServiceClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &AttendanceServiceClient{AttendanceServiceClient: attendancev1.NewAttendanceServiceClient(conn), conn: conn}, nil
}

func (c *AttendanceServiceClient) Close() error { return c.conn.Close() }
