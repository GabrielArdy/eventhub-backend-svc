package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type OrganizerApplicationRepository struct {
	queries *sqlc.Queries
}

var _ port.OrganizerApplicationRepository = (*OrganizerApplicationRepository)(nil)

func NewOrganizerApplicationRepository(q *sqlc.Queries) *OrganizerApplicationRepository {
	return &OrganizerApplicationRepository{queries: q}
}

func (r *OrganizerApplicationRepository) Save(ctx context.Context, a *domain.OrganizerApplication) error {
	if a.ID == "" {
		row, err := r.queries.InsertOrganizerApplication(ctx, sqlc.InsertOrganizerApplicationParams{
			UserID:              uuidToPg(string(a.UserID)),
			OrganizationName:    a.OrganizationName,
			IdentityDocumentUrl: a.IdentityDocumentURL,
			Status:              sqlc.OrganizerApplicationStatus(a.Status),
			CreatedAt:           toPgTimestamptz(a.CreatedAt),
			UpdatedAt:           toPgTimestamptz(a.UpdatedAt),
		})
		if err != nil {
			return err
		}
		a.ID = domain.ApplicationID(pgToUUID(row.ID))
		return nil
	}

	return r.queries.UpdateOrganizerApplication(ctx, sqlc.UpdateOrganizerApplicationParams{
		ID:              uuidToPg(string(a.ID)),
		Status:          sqlc.OrganizerApplicationStatus(a.Status),
		RejectionReason: a.RejectionReason,
		UpdatedAt:       toPgTimestamptz(a.UpdatedAt),
	})
}

func (r *OrganizerApplicationRepository) FindByID(ctx context.Context, id domain.ApplicationID) (*domain.OrganizerApplication, error) {
	row, err := r.queries.GetOrganizerApplicationByID(ctx, uuidToPg(string(id)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return toDomainApplication(row), nil
}

func (r *OrganizerApplicationRepository) FindPendingByUserID(ctx context.Context, userID domain.UserID) (*domain.OrganizerApplication, error) {
	row, err := r.queries.GetPendingOrganizerApplicationByUserID(ctx, uuidToPg(string(userID)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return toDomainApplication(row), nil
}

func toDomainApplication(row sqlc.OrganizerApplication) *domain.OrganizerApplication {
	return &domain.OrganizerApplication{
		ID:                  domain.ApplicationID(pgToUUID(row.ID)),
		UserID:              domain.UserID(pgToUUID(row.UserID)),
		OrganizationName:    row.OrganizationName,
		IdentityDocumentURL: row.IdentityDocumentUrl,
		Status:              domain.ApplicationStatus(row.Status),
		RejectionReason:     row.RejectionReason,
		CreatedAt:           fromPgTimestamptz(row.CreatedAt),
		UpdatedAt:           fromPgTimestamptz(row.UpdatedAt),
	}
}
