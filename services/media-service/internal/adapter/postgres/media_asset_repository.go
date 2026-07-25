package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/eventhub-id/eventhub-backend/services/media-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/port"
)

type MediaAssetRepository struct {
	queries *sqlc.Queries
}

var _ port.MediaAssetRepository = (*MediaAssetRepository)(nil)

func NewMediaAssetRepository(q *sqlc.Queries) *MediaAssetRepository {
	return &MediaAssetRepository{queries: q}
}

func (r *MediaAssetRepository) Insert(ctx context.Context, a *domain.MediaAsset) error {
	row, err := r.queries.InsertMediaAsset(ctx, sqlc.InsertMediaAssetParams{
		UploaderUserID: a.UploaderUserID,
		Purpose:        sqlc.MediaPurpose(a.Purpose),
		ObjectKey:      a.ObjectKey,
		ThumbObjectKey: a.ThumbObjectKey,
		ContentType:    a.ContentType,
		SizeBytes:      a.SizeBytes,
		CreatedAt:      pgtype.Timestamptz{Time: a.CreatedAt, Valid: true},
	})
	if err != nil {
		return err
	}
	a.ID = domain.MediaAssetID(uuid.UUID(row.ID.Bytes).String())
	return nil
}
