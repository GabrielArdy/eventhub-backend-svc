package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/port"
)

// PresignedUploadUseCase backs avatar/identity_document/event_background
// (03-file-upload-service.md §2) — the client uploads directly to the
// bucket via the returned signed URL; this service never sees the bytes.
type PresignedUploadUseCase struct {
	storage port.ObjectStorage
	assets  port.MediaAssetRepository
	clock   port.Clock
}

func NewPresignedUploadUseCase(storage port.ObjectStorage, assets port.MediaAssetRepository, clock port.Clock) *PresignedUploadUseCase {
	return &PresignedUploadUseCase{storage: storage, assets: assets, clock: clock}
}

type PresignedUploadInput struct {
	UploaderUserID string
	Purpose        string
	ContentType    string
}

type PresignedUploadOutput struct {
	AssetID   string
	UploadURL string
	PublicURL string
}

func (uc *PresignedUploadUseCase) Execute(ctx context.Context, in PresignedUploadInput) (*PresignedUploadOutput, error) {
	purpose := domain.Purpose(in.Purpose)
	// Size isn't known yet at presign time (the client hasn't uploaded);
	// the content-type/mode check still catches wrong-purpose and
	// SVG-smuggling attempts before a URL is ever issued. The bucket-side
	// size limit is out of this pass's scope (provider-specific policy
	// config, not application code).
	if err := domain.Validate(purpose, domain.ModePresigned, in.ContentType, 0); err != nil {
		return nil, err
	}

	assetID := uuid.New().String()
	key := objectKey(purpose, in.UploaderUserID, assetID, in.ContentType)

	uploadURL, err := uc.storage.PresignPut(ctx, key, in.ContentType)
	if err != nil {
		return nil, err
	}

	asset := &domain.MediaAsset{
		UploaderUserID: in.UploaderUserID,
		Purpose:        purpose,
		ObjectKey:      key,
		ContentType:    in.ContentType,
		CreatedAt:      uc.clock.Now(),
	}
	if err := uc.assets.Insert(ctx, asset); err != nil {
		return nil, err
	}

	return &PresignedUploadOutput{
		AssetID:   string(asset.ID),
		UploadURL: uploadURL,
		PublicURL: uc.storage.PublicURL(key),
	}, nil
}

// objectKey is this pass's provisional key structure — {purpose}/{uploader}/{uuid}.{ext}.
func objectKey(purpose domain.Purpose, uploaderID, assetID, contentType string) string {
	return fmt.Sprintf("%s/%s/%s.%s", purpose, uploaderID, assetID, extForContentType(contentType))
}

func extForContentType(contentType string) string {
	switch contentType {
	case "image/jpeg":
		return "jpg"
	case "image/png":
		return "png"
	case "image/webp":
		return "webp"
	case "application/pdf":
		return "pdf"
	default:
		// unreachable given domain.Validate's allowlist gate, but a safe
		// fallback beats a key with no extension.
		return strings.TrimPrefix(contentType, "image/")
	}
}
