// Package storage implements port.ObjectStorage against any S3-compatible
// bucket (MinIO/R2/Spaces/AWS S3) via AWS SDK v2 with a custom endpoint —
// the standard, provider-agnostic way to talk to all four from Go without
// a provider-specific SDK import (03-file-upload-service.md §3).
package storage

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/port"
)

// presignTTL is the presigned PUT URL lifetime (03-file-upload-service.md §3).
const presignTTL = 5 * time.Minute

type Client struct {
	s3            *s3.Client
	presignClient *s3.PresignClient
	bucket        string
	publicBaseURL string
}

var _ port.ObjectStorage = (*Client)(nil)

// Config carries the env-var-sourced S3-compatible credentials — no real
// values exist yet (scaffolded, same posture as this pass's Midtrans
// integration); wire.go loads these from Config and this constructor never
// hits the network itself, so an empty/placeholder config only fails at
// first actual PresignPut/Upload call, not at startup.
type Config struct {
	Endpoint      string // empty means default AWS S3 endpoint resolution
	Region        string
	AccessKey     string
	SecretKey     string
	Bucket        string
	PublicBaseURL string // CDN/bucket public URL prefix used to build public_url
}

func New(ctx context.Context, cfg Config) (*Client, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(cfg.Region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("storage: load aws config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
		}
		// Path-style addressing (bucket in the URL path, not a subdomain)
		// is what MinIO/most self-hosted S3-compatible stores expect;
		// virtual-hosted-style (the AWS S3 default) breaks against them.
		o.UsePathStyle = true
	})

	return &Client{
		s3:            client,
		presignClient: s3.NewPresignClient(client),
		bucket:        cfg.Bucket,
		publicBaseURL: strings.TrimSuffix(cfg.PublicBaseURL, "/"),
	}, nil
}

func (c *Client) PresignPut(ctx context.Context, key, contentType string) (string, error) {
	req, err := c.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(c.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(presignTTL))
	if err != nil {
		return "", fmt.Errorf("storage: presign put: %w", err)
	}
	return req.URL, nil
}

func (c *Client) Upload(ctx context.Context, key string, body io.Reader, contentType string, size int64) error {
	_, err := c.s3.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(c.bucket),
		Key:           aws.String(key),
		Body:          body,
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	})
	if err != nil {
		return fmt.Errorf("storage: upload: %w", err)
	}
	return nil
}

func (c *Client) PublicURL(key string) string {
	return c.publicBaseURL + "/" + key
}
