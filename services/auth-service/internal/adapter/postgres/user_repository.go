package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type UserRepository struct {
	queries *sqlc.Queries
}

var _ port.UserRepository = (*UserRepository)(nil)

func NewUserRepository(q *sqlc.Queries) *UserRepository {
	return &UserRepository{queries: q}
}

// Save inserts a new user when ID is unset, otherwise updates the existing
// row — the repository, not the domain, decides insert-vs-update, since
// that is a persistence concern (07-backend-architecture.md §3).
func (r *UserRepository) Save(ctx context.Context, u *domain.User) error {
	if u.ID == "" {
		row, err := r.queries.InsertUser(ctx, sqlc.InsertUserParams{
			FirstName:     u.FirstName,
			MiddleName:    nilIfEmpty(u.MiddleName),
			LastName:      u.LastName,
			NameConfirmed: u.NameConfirmed,
			DateOfBirth:   toPgDatePtr(u.DateOfBirth),
			Email:         u.Email.String(),
			PasswordHash:  u.PasswordHash.String(),
			Role:          sqlc.UserRole(u.Role),
			Status:        sqlc.UserStatus(u.Status),
			CreatedAt:     toPgTimestamptz(u.CreatedAt),
			UpdatedAt:     toPgTimestamptz(u.UpdatedAt),
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return apperrors.ErrEmailAlreadyExists
			}
			return err
		}
		u.ID = domain.UserID(pgToUUID(row.ID))
		return nil
	}

	err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:                  uuidToPg(string(u.ID)),
		FirstName:           u.FirstName,
		MiddleName:          nilIfEmpty(u.MiddleName),
		LastName:            u.LastName,
		NameConfirmed:       u.NameConfirmed,
		DateOfBirth:         toPgDatePtr(u.DateOfBirth),
		AvatarUrl:           u.AvatarURL,
		PasswordHash:        u.PasswordHash.String(),
		Role:                sqlc.UserRole(u.Role),
		Status:              sqlc.UserStatus(u.Status),
		OrgID:               u.OrgID,
		FailedLoginAttempts: int32(u.FailedLoginAttempts),
		LastFailedLoginAt:   toPgTimestamptzPtr(u.LastFailedLoginAt),
		LockedUntil:         toPgTimestamptzPtr(u.LockedUntil),
		UpdatedAt:           toPgTimestamptz(u.UpdatedAt),
	})
	return err
}

func (r *UserRepository) FindByID(ctx context.Context, id domain.UserID) (*domain.User, error) {
	row, err := r.queries.GetUserByID(ctx, uuidToPg(string(id)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return toDomainUser(row)
}

func (r *UserRepository) FindByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	row, err := r.queries.GetUserByEmail(ctx, email.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return toDomainUser(row)
}

func toDomainUser(row sqlc.User) (*domain.User, error) {
	email, err := domain.NewEmail(row.Email)
	if err != nil {
		return nil, err
	}
	return &domain.User{
		ID:                  domain.UserID(pgToUUID(row.ID)),
		FirstName:           row.FirstName,
		MiddleName:          emptyIfNil(row.MiddleName),
		LastName:            row.LastName,
		NameConfirmed:       row.NameConfirmed,
		DateOfBirth:         fromPgDatePtr(row.DateOfBirth),
		Email:               email,
		PasswordHash:        domain.NewPasswordHash(row.PasswordHash),
		Role:                domain.Role(row.Role),
		Status:              domain.UserStatus(row.Status),
		AvatarURL:           row.AvatarUrl,
		OrgID:               row.OrgID,
		FailedLoginAttempts: int(row.FailedLoginAttempts),
		LastFailedLoginAt:   fromPgTimestamptzPtr(row.LastFailedLoginAt),
		LockedUntil:         fromPgTimestamptzPtr(row.LockedUntil),
		CreatedAt:           fromPgTimestamptz(row.CreatedAt),
		UpdatedAt:           fromPgTimestamptz(row.UpdatedAt),
	}, nil
}
