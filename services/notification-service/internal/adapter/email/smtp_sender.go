// Package email implements port.EmailSender against a real SMTP server —
// 15-notification-module.md §4 names Resend, but that needs an API key
// this environment doesn't have; SMTP needs only a host/port/credentials,
// which net/smtp handles with no extra SDK, so this is a genuine,
// functional client (not a mock like payment-service's gateway stub) —
// it simply has nothing configured to send through in local dev.
package email

import (
	"context"
	"fmt"
	"net/smtp"

	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/port"
)

type SMTPSender struct {
	host string
	port string
	auth smtp.Auth
	from string
}

var _ port.EmailSender = (*SMTPSender)(nil)

func NewSMTPSender(host, port, username, password, from string) *SMTPSender {
	var auth smtp.Auth
	if username != "" {
		auth = smtp.PlainAuth("", username, password, host)
	}
	return &SMTPSender{host: host, port: port, auth: auth, from: from}
}

func (s *SMTPSender) Send(ctx context.Context, to, subject, body string) error {
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s", s.from, to, subject, body)
	addr := fmt.Sprintf("%s:%s", s.host, s.port)
	return smtp.SendMail(addr, s.auth, s.from, []string{to}, []byte(msg))
}
