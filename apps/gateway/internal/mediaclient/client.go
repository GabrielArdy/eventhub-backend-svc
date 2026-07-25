// Package mediaclient is a plain HTTP client to media-service — not a
// gRPC wrapper like every other grpcclient, since media-service has no
// gRPC surface at all (03-file-upload-service.md's own reasoning:
// multipart doesn't fit gRPC well). The Gateway still fronts it, same as
// every other backend service, so callers never talk to media-service
// directly.
package mediaclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func New(baseURL string) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{Timeout: 30 * time.Second}}
}

// Error carries media-service's own {code, message} so the Gateway's
// handler can map it the same way mapGRPCError maps a gRPC status, just
// without a gRPC status code to start from.
type Error struct {
	HTTPStatus int
	Code       string
	Message    string
}

func (e *Error) Error() string { return fmt.Sprintf("mediaclient: %s: %s", e.Code, e.Message) }

type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type PresignedUploadResult struct {
	AssetID   string `json:"asset_id"`
	UploadURL string `json:"upload_url"`
	PublicURL string `json:"public_url"`
}

func (c *Client) PresignedUpload(ctx context.Context, bearerToken, purpose, contentType string) (*PresignedUploadResult, error) {
	body, err := json.Marshal(map[string]string{"purpose": purpose, "content_type": contentType})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/presigned-upload", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+bearerToken)

	env, err := c.do(req)
	if err != nil {
		return nil, err
	}
	var out PresignedUploadResult
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type ProxiedUploadResult struct {
	AssetID  string `json:"asset_id"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumb_url"`
}

// ProxiedUpload re-encodes the file bytes it already read from the
// caller's incoming multipart request into a new outgoing multipart
// request to media-service — one intentional buffering hop at the
// Gateway, not true end-to-end streaming, since media-service's own
// proxied path already buffers up to its size cap synchronously
// (usecase.ProxiedUploadInput.Body []byte) either way.
func (c *Client) ProxiedUpload(ctx context.Context, bearerToken, purpose, filename, contentType string, file []byte) (*ProxiedUploadResult, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if err := w.WriteField("purpose", purpose); err != nil {
		return nil, err
	}
	part, err := w.CreatePart(map[string][]string{
		"Content-Disposition": {fmt.Sprintf(`form-data; name="file"; filename=%q`, filename)},
		"Content-Type":        {contentType},
	})
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, bytes.NewReader(file)); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/upload", &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+bearerToken)

	env, err := c.do(req)
	if err != nil {
		return nil, err
	}
	var out ProxiedUploadResult
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) do(req *http.Request) (*envelope, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, &Error{HTTPStatus: http.StatusServiceUnavailable, Code: "SERVICE_UNAVAILABLE", Message: err.Error()}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, err
	}
	if !env.Success {
		return nil, &Error{HTTPStatus: resp.StatusCode, Code: env.Error.Code, Message: env.Error.Message}
	}
	return &env, nil
}
