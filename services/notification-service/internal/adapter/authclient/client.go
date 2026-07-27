// Package authclient implements notification-service's
// port.UserServiceClient against auth-service's gRPC surface — the
// cross-bounded-context call documented in 05-domain-driven-design.md §6
// (Conformist pattern), used only to resolve a UserID to an email when
// the triggering event doesn't carry one directly.
package authclient

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"

	authv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/auth/v1"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/port"
)

type Client struct {
	stub authv1.AuthServiceClient
	conn *grpc.ClientConn
}

var _ port.UserServiceClient = (*Client)(nil)

func Connect(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpcmiddleware.ClientStatsHandler())
	if err != nil {
		return nil, err
	}
	return &Client{stub: authv1.NewAuthServiceClient(conn), conn: conn}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) GetUser(ctx context.Context, userID string) (*port.UserInfo, error) {
	resp, err := c.stub.GetMe(ctx, &authv1.GetMeRequest{UserId: userID})
	if err != nil {
		return nil, err
	}
	return &port.UserInfo{Email: resp.GetEmail()}, nil
}
