// Package geocode implements port.GeocodeClient against the Nominatim
// HTTP API shape (/search, /reverse) — the same shape a self-hosted
// Nominatim instance or most Nominatim-compatible commercial providers
// expose, so swapping providers is just NOMINATIM_BASE_URL, no code
// change (01-backend-enhance.md Item 3c).
package geocode

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

// Client talks to a Nominatim-shaped HTTP API. baseURL defaults (in
// wire.go) to the public OpenStreetMap instance for local dev only — its
// 1 req/s policy makes it unsuitable for production traffic; production
// deployments must point NOMINATIM_BASE_URL at a self-hosted or
// commercial instance.
type Client struct {
	baseURL   string
	userAgent string
	http      *http.Client
}

var _ port.GeocodeClient = (*Client)(nil)

func New(baseURL, userAgent string) *Client {
	return &Client{baseURL: baseURL, userAgent: userAgent, http: &http.Client{Timeout: 10 * time.Second}}
}

type nominatimResult struct {
	DisplayName string `json:"display_name"`
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
}

func (c *Client) Search(ctx context.Context, query string) ([]port.GeocodeResult, error) {
	u := fmt.Sprintf("%s/search?q=%s&format=json&limit=10", c.baseURL, url.QueryEscape(query))
	var raw []nominatimResult
	if err := c.get(ctx, u, &raw); err != nil {
		return nil, err
	}
	results := make([]port.GeocodeResult, 0, len(raw))
	for _, r := range raw {
		lat, latErr := strconv.ParseFloat(r.Lat, 64)
		lon, lonErr := strconv.ParseFloat(r.Lon, 64)
		if latErr != nil || lonErr != nil {
			continue
		}
		results = append(results, port.GeocodeResult{DisplayName: r.DisplayName, Latitude: lat, Longitude: lon})
	}
	return results, nil
}

func (c *Client) Reverse(ctx context.Context, lat, lng float64) (*port.GeocodeResult, error) {
	u := fmt.Sprintf("%s/reverse?lat=%f&lon=%f&format=json", c.baseURL, lat, lng)
	var raw nominatimResult
	if err := c.get(ctx, u, &raw); err != nil {
		return nil, err
	}
	if raw.DisplayName == "" {
		return nil, apperrors.ErrNotFound
	}
	resultLat, _ := strconv.ParseFloat(raw.Lat, 64)
	resultLon, _ := strconv.ParseFloat(raw.Lon, 64)
	return &port.GeocodeResult{DisplayName: raw.DisplayName, Latitude: resultLat, Longitude: resultLon}, nil
}

func (c *Client) get(ctx context.Context, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("geocode: build request: %w", err)
	}
	// Nominatim's usage policy requires an identifying User-Agent on every
	// request — a generic/absent one gets silently rate-limited or blocked.
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", apperrors.ErrUpstreamServiceUnavailable, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("geocode: read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: geocode provider returned %d", apperrors.ErrUpstreamServiceUnavailable, resp.StatusCode)
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("geocode: decode response: %w", err)
	}
	return nil
}
