// Package authclient implements ticketing-service's port.AuthServiceClient
// against auth-service's gRPC surface — the cross-bounded-context call for
// age-restricted event enforcement (01-backend-enhance.md Item 1b/3a),
// mirroring eventclient's pattern exactly.
package authclient

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	authv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/auth/v1"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

type Client struct {
	stub authv1.AuthServiceClient
	conn *grpc.ClientConn
}

var _ port.AuthServiceClient = (*Client)(nil)

func Connect(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &Client{stub: authv1.NewAuthServiceClient(conn), conn: conn}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) GetUserBirthInfo(ctx context.Context, userID string) (*port.UserBirthInfo, error) {
	resp, err := c.stub.GetUserBirthInfo(ctx, &authv1.GetUserBirthInfoRequest{UserId: userID})
	if err != nil {
		return nil, err
	}
	info := &port.UserBirthInfo{HasDateOfBirth: resp.GetHasDateOfBirth()}
	if resp.GetDateOfBirth() != nil {
		t := resp.GetDateOfBirth().AsTime()
		info.DateOfBirth = &t
	}
	return info, nil
}
