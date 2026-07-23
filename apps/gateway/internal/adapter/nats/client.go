// Package nats is the gateway's own event consumer — unlike every backend
// service's NATS adapter, this one exists purely to feed the WebSocket hub
// (internal/websocket) live updates, not to drive any business logic.
// Mirrors reporting-service's adapter/nats/client.go exactly (same
// consume[T] generic, same defensive CreateOrUpdateStream calls for
// streams this package doesn't own).
package nats

import (
	"context"
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	ticketingStreamName = "TICKETING"
	ticketingSubject    = "eventhub.ticketing.>"
	seatLockedSubject   = "eventhub.ticketing.SeatLocked"
	seatReleasedSubject = "eventhub.ticketing.SeatReleased"
	seatSoldSubject     = "eventhub.ticketing.SeatSold"

	attendanceStreamName   = "ATTENDANCE"
	attendanceSubject      = "eventhub.attendance.>"
	checkInRecordedSubject = "eventhub.attendance.CheckInRecorded"

	paymentStreamName       = "PAYMENT"
	paymentSubject          = "eventhub.payment.>"
	paymentSucceededSubject = "eventhub.payment.PaymentSucceeded"
	refundCompletedSubject  = "eventhub.payment.RefundCompleted"

	consumerDurablePrefix = "gateway-"
)

type Client struct {
	js jetstream.JetStream
}

func Connect(url string) (*Client, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	streams := []jetstream.StreamConfig{
		{Name: ticketingStreamName, Subjects: []string{ticketingSubject}},
		{Name: attendanceStreamName, Subjects: []string{attendanceSubject}},
		{Name: paymentStreamName, Subjects: []string{paymentSubject}},
	}
	for _, cfg := range streams {
		if _, err := js.CreateOrUpdateStream(ctx, cfg); err != nil {
			return nil, err
		}
	}
	return &Client{js: js}, nil
}

func consume[T any](ctx context.Context, js jetstream.JetStream, streamName, subject, durable string, handle func(context.Context, T) error) (jetstream.ConsumeContext, error) {
	stream, err := js.Stream(ctx, streamName)
	if err != nil {
		return nil, err
	}
	consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Durable:       durable,
		FilterSubject: subject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return nil, err
	}
	return consumer.Consume(func(msg jetstream.Msg) {
		var payload T
		if err := json.Unmarshal(msg.Data(), &payload); err != nil {
			_ = msg.Term()
			return
		}
		if err := handle(context.Background(), payload); err != nil {
			_ = msg.Nak()
			return
		}
		_ = msg.Ack()
	})
}

// SeatLockedPayload, SeatReleasedPayload, SeatSoldPayload, and
// CheckInRecordedPayload below carry explicit json tags (snake_case,
// matching the REST API's convention) since bridge.go re-marshals these
// same structs verbatim as the WebSocket broadcast payload for the
// seatmap:*/checkin:* rooms — this is the wire contract a frontend
// client actually sees, not just an internal NATS decode shape.
type SeatLockedPayload struct {
	EventID   string    `json:"event_id"`
	SeatID    string    `json:"seat_id"`
	OrderID   string    `json:"order_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (c *Client) StartSeatLockedConsumer(ctx context.Context, handle func(context.Context, SeatLockedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, ticketingStreamName, seatLockedSubject, consumerDurablePrefix+"seat-locked", handle)
}

type SeatReleasedPayload struct {
	EventID string `json:"event_id"`
	SeatID  string `json:"seat_id"`
}

func (c *Client) StartSeatReleasedConsumer(ctx context.Context, handle func(context.Context, SeatReleasedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, ticketingStreamName, seatReleasedSubject, consumerDurablePrefix+"seat-released", handle)
}

type SeatSoldPayload struct {
	EventID string `json:"event_id"`
	SeatID  string `json:"seat_id"`
	OrderID string `json:"order_id"`
}

func (c *Client) StartSeatSoldConsumer(ctx context.Context, handle func(context.Context, SeatSoldPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, ticketingStreamName, seatSoldSubject, consumerDurablePrefix+"seat-sold", handle)
}

type CheckInRecordedPayload struct {
	TicketID    string `json:"ticket_id"`
	EventID     string `json:"event_id"`
	CheckedInAt string `json:"checked_in_at"`
	StaffID     string `json:"staff_id"`
}

func (c *Client) StartCheckInRecordedConsumer(ctx context.Context, handle func(context.Context, CheckInRecordedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, attendanceStreamName, checkInRecordedSubject, consumerDurablePrefix+"checkin-recorded", handle)
}

type TicketIssuedPayload struct {
	TicketID     string
	OrderID      string
	EventID      string
	TicketTypeID string
	SeatID       string
	QRTokenHash  string
}

func (c *Client) StartTicketIssuedConsumer(ctx context.Context, handle func(context.Context, TicketIssuedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, ticketingStreamName, "eventhub.ticketing.TicketIssued", consumerDurablePrefix+"ticket-issued", handle)
}

type PaymentSucceededPayload struct {
	PaymentID   string
	OrderID     string
	EventID     string
	UserID      string
	GrossAmount int64
	PlatformFee int64
	GatewayFee  int64
	Total       int64
}

func (c *Client) StartPaymentSucceededConsumer(ctx context.Context, handle func(context.Context, PaymentSucceededPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, paymentStreamName, paymentSucceededSubject, consumerDurablePrefix+"payment-succeeded", handle)
}

type RefundCompletedPayload struct {
	PaymentID string
	OrderID   string
	EventID   string
	UserID    string
	AmountIDR int64
	Reason    string
}

func (c *Client) StartRefundCompletedConsumer(ctx context.Context, handle func(context.Context, RefundCompletedPayload) error) (jetstream.ConsumeContext, error) {
	return consume(ctx, c.js, paymentStreamName, refundCompletedSubject, consumerDurablePrefix+"refund-completed", handle)
}
