// Package grpcclient holds generated+wrapped clients for every backend
// service (06-monorepo-structure.md §3.1). mTLS between Gateway and
// services is a production concern (11-security-architecture.md §10);
// local dev uses insecure transport credentials, swapped for mTLS via
// deployment config, not application code, when this ships to a cluster.
package grpcclient

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	authv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/auth/v1"
)

type AuthServiceClient struct {
	authv1.AuthServiceClient
	conn *grpc.ClientConn
}

func NewAuthServiceClient(addr string) (*AuthServiceClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &AuthServiceClient{AuthServiceClient: authv1.NewAuthServiceClient(conn), conn: conn}, nil
}

func (c *AuthServiceClient) Close() error { return c.conn.Close() }
