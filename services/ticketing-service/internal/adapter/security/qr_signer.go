// Package security implements ticketing-service's port.TicketQRSigner —
// the QR generation contract from 12-ticketing-module.md §7.
package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

type QRSigner struct {
	secret []byte
}

var _ port.TicketQRSigner = (*QRSigner)(nil)

func NewQRSigner(secret string) *QRSigner {
	return &QRSigner{secret: []byte(secret)}
}

// Sign never encodes the raw ticket_id directly into the token — the HMAC
// output is opaque, and the mapping back to a ticket_id happens only via
// a database lookup at scan time (Attendance module, out of this pass's
// scope), never by decoding the token itself.
func (s *QRSigner) Sign(ticketID string, issuedAt time.Time) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(ticketID + issuedAt.Format(time.RFC3339Nano)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
