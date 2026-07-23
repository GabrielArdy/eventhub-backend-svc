package postgres

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/eventhub-id/eventhub-backend/services/attendance-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/domain"
)

func uuidToPg(id string) pgtype.UUID {
	if id == "" {
		return pgtype.UUID{}
	}
	parsed, err := uuid.Parse(id)
	if err != nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: parsed, Valid: true}
}

func pgToUUID(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return uuid.UUID(id.Bytes).String()
}

func toPgTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func fromPgTimestamptz(t pgtype.Timestamptz) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}

func fromPgTimestamptzPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	tm := t.Time
	return &tm
}

func toDomainTicketValidity(row sqlc.TicketValidity) *domain.TicketValidity {
	return &domain.TicketValidity{
		ID:           domain.TicketValidityID(pgToUUID(row.ID)),
		EventID:      row.EventID,
		TicketTypeID: row.TicketTypeID,
		SeatID:       row.SeatID,
		QRTokenHash:  row.QrTokenHash,
		Status:       domain.ValidityStatus(row.Status),
		CheckedInAt:  fromPgTimestamptzPtr(row.CheckedInAt),
		CheckedInBy:  row.CheckedInBy,
		CreatedAt:    fromPgTimestamptz(row.CreatedAt),
		UpdatedAt:    fromPgTimestamptz(row.UpdatedAt),
	}
}
