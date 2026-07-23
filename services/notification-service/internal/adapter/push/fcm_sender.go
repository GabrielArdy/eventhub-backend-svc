// Package push implements port.PushSender against Firebase Cloud
// Messaging's legacy HTTP API (a single static server-key header) rather
// than FCM v1 (which needs a service-account JWT exchange) — a
// deliberate simplification given the scope of this pass, still a real
// HTTP call against Google's API, not a mock. Swapping to v1 later only
// touches this file.
package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/port"
)

const fcmLegacyEndpoint = "https://fcm.googleapis.com/fcm/send"

type FCMSender struct {
	serverKey string
	client    *http.Client
}

var _ port.PushSender = (*FCMSender)(nil)

func NewFCMSender(serverKey string) *FCMSender {
	return &FCMSender{serverKey: serverKey, client: &http.Client{}}
}

type fcmNotification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type fcmMessage struct {
	To           string            `json:"to"`
	Notification fcmNotification   `json:"notification"`
	Data         map[string]string `json:"data,omitempty"`
}

func (s *FCMSender) Send(ctx context.Context, deviceToken, title, body string, data map[string]string) error {
	payload, err := json.Marshal(fcmMessage{
		To:           deviceToken,
		Notification: fcmNotification{Title: title, Body: body},
		Data:         data,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fcmLegacyEndpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "key="+s.serverKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fcm: unexpected status %d", resp.StatusCode)
	}
	return nil
}
