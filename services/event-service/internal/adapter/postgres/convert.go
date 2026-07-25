package postgres

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/eventhub-id/eventhub-backend/services/event-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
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

func toInt16Ptr(i *int) *int16 {
	if i == nil {
		return nil
	}
	v := int16(*i)
	return &v
}

func fromInt16Ptr(i *int16) *int {
	if i == nil {
		return nil
	}
	v := int(*i)
	return &v
}

func toInsertEventParams(e *domain.Event) sqlc.InsertEventParams {
	return sqlc.InsertEventParams{
		OrgID:          e.OrgID,
		Title:          e.Title,
		Description:    e.Description,
		Category:       e.Category,
		StartAt:        toPgTimestamptz(e.Schedule.StartAt),
		EndAt:          toPgTimestamptz(e.Schedule.EndAt),
		VenueType:      sqlc.VenueType(e.Venue.Type),
		VenueAddress:   e.Venue.Address,
		VenueOnlineUrl: e.Venue.OnlineURL,
		MaxCapacity:    int32(e.MaxCapacity),
		Status:         sqlc.EventStatus(e.Status),
		FeeBearer:      sqlc.FeeBearer(e.FeeBearer),
		AgeRestricted:  e.AgeRestricted,
		MinimumAge:     toInt16Ptr(e.MinimumAge),
		PosterImageUrl: e.PosterImageURL,
		PosterThumbUrl: e.PosterThumbURL,
		VenueLatitude:  e.VenueLatitude,
		VenueLongitude: e.VenueLongitude,
		CreatedAt:      toPgTimestamptz(e.CreatedAt),
		UpdatedAt:      toPgTimestamptz(e.UpdatedAt),
	}
}

func toUpdateEventParams(e *domain.Event) sqlc.UpdateEventParams {
	return sqlc.UpdateEventParams{
		ID:             uuidToPg(string(e.ID)),
		Title:          e.Title,
		Description:    e.Description,
		Category:       e.Category,
		StartAt:        toPgTimestamptz(e.Schedule.StartAt),
		EndAt:          toPgTimestamptz(e.Schedule.EndAt),
		VenueType:      sqlc.VenueType(e.Venue.Type),
		VenueAddress:   e.Venue.Address,
		VenueOnlineUrl: e.Venue.OnlineURL,
		MaxCapacity:    int32(e.MaxCapacity),
		Status:         sqlc.EventStatus(e.Status),
		CancelReason:   e.CancelReason,
		AgeRestricted:  e.AgeRestricted,
		MinimumAge:     toInt16Ptr(e.MinimumAge),
		PosterImageUrl: e.PosterImageURL,
		PosterThumbUrl: e.PosterThumbURL,
		VenueLatitude:  e.VenueLatitude,
		VenueLongitude: e.VenueLongitude,
		UpdatedAt:      toPgTimestamptz(e.UpdatedAt),
	}
}

func toDomainEvent(row sqlc.Event) *domain.Event {
	return &domain.Event{
		ID:          domain.EventID(pgToUUID(row.ID)),
		OrgID:       row.OrgID,
		Title:       row.Title,
		Description: row.Description,
		Category:    row.Category,
		Schedule: domain.DateRange{
			StartAt: fromPgTimestamptz(row.StartAt),
			EndAt:   fromPgTimestamptz(row.EndAt),
		},
		Venue: domain.Venue{
			Type:      domain.VenueType(row.VenueType),
			Address:   row.VenueAddress,
			OnlineURL: row.VenueOnlineUrl,
		},
		MaxCapacity:    int(row.MaxCapacity),
		Status:         domain.EventStatus(row.Status),
		CancelReason:   row.CancelReason,
		FeeBearer:      domain.FeeBearer(row.FeeBearer),
		AgeRestricted:  row.AgeRestricted,
		MinimumAge:     fromInt16Ptr(row.MinimumAge),
		PosterImageURL: row.PosterImageUrl,
		PosterThumbURL: row.PosterThumbUrl,
		VenueLatitude:  row.VenueLatitude,
		VenueLongitude: row.VenueLongitude,
		CreatedAt:      fromPgTimestamptz(row.CreatedAt),
		UpdatedAt:      fromPgTimestamptz(row.UpdatedAt),
	}
}

func toInsertTicketTypeParams(eventID domain.EventID, tt *domain.TicketType) sqlc.InsertTicketTypeParams {
	return sqlc.InsertTicketTypeParams{
		EventID:     uuidToPg(string(eventID)),
		Name:        tt.Name,
		Code:        tt.Code,
		PriceIdr:    tt.Price.AmountIDR(),
		Quota:       int32(tt.Quota),
		SaleStartAt: toPgTimestamptz(tt.SaleStartAt),
		SaleEndAt:   toPgTimestamptz(tt.SaleEndAt),
		MaxPerUser:  int32(tt.MaxPerUser),
		Active:      tt.Active,
		CreatedAt:   toPgTimestamptz(tt.CreatedAt),
		UpdatedAt:   toPgTimestamptz(tt.UpdatedAt),
	}
}

func toUpdateTicketTypeParams(eventID domain.EventID, tt *domain.TicketType) sqlc.UpdateTicketTypeParams {
	return sqlc.UpdateTicketTypeParams{
		ID:          uuidToPg(string(tt.ID)),
		EventID:     uuidToPg(string(eventID)),
		Name:        tt.Name,
		Code:        tt.Code,
		PriceIdr:    tt.Price.AmountIDR(),
		Quota:       int32(tt.Quota),
		SaleStartAt: toPgTimestamptz(tt.SaleStartAt),
		SaleEndAt:   toPgTimestamptz(tt.SaleEndAt),
		MaxPerUser:  int32(tt.MaxPerUser),
		Active:      tt.Active,
		UpdatedAt:   toPgTimestamptz(tt.UpdatedAt),
	}
}

func toDomainTicketType(row sqlc.TicketType) domain.TicketType {
	price, _ := domain.NewMoney(row.PriceIdr)
	return domain.TicketType{
		ID:          domain.TicketTypeID(pgToUUID(row.ID)),
		Name:        row.Name,
		Code:        row.Code,
		Price:       price,
		Quota:       int(row.Quota),
		QuotaSold:   int(row.QuotaSold),
		SaleStartAt: fromPgTimestamptz(row.SaleStartAt),
		SaleEndAt:   fromPgTimestamptz(row.SaleEndAt),
		MaxPerUser:  int(row.MaxPerUser),
		Active:      row.Active,
		CreatedAt:   fromPgTimestamptz(row.CreatedAt),
		UpdatedAt:   fromPgTimestamptz(row.UpdatedAt),
	}
}
