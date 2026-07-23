package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/port"
)

type ValidationStatus string

const (
	ValidationValid          ValidationStatus = "VALID"
	ValidationAlreadyUsed    ValidationStatus = "ALREADY_USED"
	ValidationExpired        ValidationStatus = "EXPIRED"
	ValidationRefunded       ValidationStatus = "REFUNDED"
	ValidationWrongEvent     ValidationStatus = "WRONG_EVENT"
	ValidationInvalidQRToken ValidationStatus = "INVALID_QR_TOKEN"
)

type ValidateTicketInput struct {
	TicketID string
	QRToken  string
	StaffID  string
	EventID  string // the event staff is scanning for — WRONG_EVENT guard
}

type ValidationResult struct {
	Status       ValidationStatus
	TicketTypeID string
	SeatID       *string
	CheckedInAt  *time.Time // set only on VALID/ALREADY_USED
}

type ValidateTicketUseCase struct {
	tickets port.TicketValidityRepository
	pub     port.EventPublisher
	clock   port.Clock
}

func NewValidateTicketUseCase(tickets port.TicketValidityRepository, pub port.EventPublisher, clock port.Clock) *ValidateTicketUseCase {
	return &ValidateTicketUseCase{tickets: tickets, pub: pub, clock: clock}
}

// Execute implements FR-ATT-001-004 / BR-TKT-003
// (14-attendance-module.md §4). ALREADY_USED/EXPIRED/REFUNDED/WRONG_EVENT/
// INVALID_QR_TOKEN are business outcomes returned in ValidationResult, not
// errors — §4's explicit design decision so the scanner UI has one
// predictable response shape, never an exception path for "someone
// already got in." A returned error means something actually went wrong
// (DB failure), not a scan outcome.
func (uc *ValidateTicketUseCase) Execute(ctx context.Context, in ValidateTicketInput) (*ValidationResult, error) {
	tv, err := uc.tickets.FindByID(ctx, domain.TicketValidityID(in.TicketID))
	if err != nil {
		if apperrors.Is(err, apperrors.ErrNotFound) {
			return &ValidationResult{Status: ValidationInvalidQRToken}, nil
		}
		return nil, err
	}
	if hashQRToken(in.QRToken) != tv.QRTokenHash {
		return &ValidationResult{Status: ValidationInvalidQRToken}, nil
	}
	if tv.EventID != in.EventID {
		return &ValidationResult{Status: ValidationWrongEvent}, nil
	}

	switch tv.Status {
	case domain.StatusUsed:
		return &ValidationResult{Status: ValidationAlreadyUsed, TicketTypeID: tv.TicketTypeID, SeatID: tv.SeatID, CheckedInAt: tv.CheckedInAt}, nil
	case domain.StatusExpired:
		return &ValidationResult{Status: ValidationExpired, TicketTypeID: tv.TicketTypeID, SeatID: tv.SeatID}, nil
	case domain.StatusRefunded:
		return &ValidationResult{Status: ValidationRefunded, TicketTypeID: tv.TicketTypeID, SeatID: tv.SeatID}, nil
	}

	now := uc.clock.Now()
	ok, current, err := uc.tickets.TryCheckIn(ctx, tv.ID, in.StaffID, now)
	if err != nil {
		return nil, err
	}
	if !ok {
		// Lost a race against a concurrent scan of the same ticket
		// (§9's concurrency acceptance criterion) — report the real
		// current state, never VALID twice.
		return &ValidationResult{Status: ValidationAlreadyUsed, TicketTypeID: current.TicketTypeID, SeatID: current.SeatID, CheckedInAt: current.CheckedInAt}, nil
	}

	_ = uc.pub.Publish(ctx, domain.CheckInRecorded{
		TicketID:    string(current.ID),
		EventID:     current.EventID,
		CheckedInAt: current.CheckedInAt.Format(time.RFC3339),
		StaffID:     in.StaffID,
	})
	return &ValidationResult{Status: ValidationValid, TicketTypeID: current.TicketTypeID, SeatID: current.SeatID, CheckedInAt: current.CheckedInAt}, nil
}

// hashQRToken must match ticketing-service's hashQRToken exactly (plain
// SHA-256, no secret) — attendance-service never holds the QR signing key,
// only the hash needed to compare against a scanned token
// (05-domain-driven-design.md §3.5/§7).
func hashQRToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
