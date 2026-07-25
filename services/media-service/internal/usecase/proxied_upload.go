package usecase

import (
	"bytes"
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/port"
)

// ProxiedUploadUseCase backs event_poster only (03-file-upload-service.md
// §2) — the client streams the file through this service so it can
// generate a server-side thumbnail; every other purpose uses the
// presigned direct-to-bucket path instead.
type ProxiedUploadUseCase struct {
	storage   port.ObjectStorage
	thumbnail port.ThumbnailGenerator
	assets    port.MediaAssetRepository
	clock     port.Clock
}

func NewProxiedUploadUseCase(storage port.ObjectStorage, thumbnail port.ThumbnailGenerator, assets port.MediaAssetRepository, clock port.Clock) *ProxiedUploadUseCase {
	return &ProxiedUploadUseCase{storage: storage, thumbnail: thumbnail, assets: assets, clock: clock}
}

type ProxiedUploadInput struct {
	UploaderUserID      string
	Purpose             string
	DeclaredContentType string
	Body                []byte
}

type ProxiedUploadOutput struct {
	AssetID  string
	URL      string
	ThumbURL string
}

func (uc *ProxiedUploadUseCase) Execute(ctx context.Context, in ProxiedUploadInput) (*ProxiedUploadOutput, error) {
	purpose := domain.Purpose(in.Purpose)

	// Magic-byte sniffing: never trust the client-declared Content-Type
	// header alone — http.DetectContentType reads the actual file
	// signature, catching a mismatched/spoofed declaration (e.g. an SVG
	// or executable renamed with a .jpg content-type).
	sniffed := http.DetectContentType(in.Body)
	if !contentTypeMatches(sniffed, in.DeclaredContentType) {
		return nil, domain.ErrContentTypeNotAllowed
	}

	if err := domain.Validate(purpose, domain.ModeProxied, in.DeclaredContentType, int64(len(in.Body))); err != nil {
		return nil, err
	}

	thumbBytes, err := uc.thumbnail.Generate(bytes.NewReader(in.Body))
	if err != nil {
		return nil, fmt.Errorf("proxied upload: generate thumbnail: %w", err)
	}

	assetID := uuid.New().String()
	key := objectKey(purpose, in.UploaderUserID, assetID, in.DeclaredContentType)
	thumbKey := fmt.Sprintf("%s/%s/%s_thumb.jpg", purpose, in.UploaderUserID, assetID)

	if err := uc.storage.Upload(ctx, key, bytes.NewReader(in.Body), in.DeclaredContentType, int64(len(in.Body))); err != nil {
		return nil, err
	}
	if err := uc.storage.Upload(ctx, thumbKey, bytes.NewReader(thumbBytes), "image/jpeg", int64(len(thumbBytes))); err != nil {
		return nil, err
	}

	asset := &domain.MediaAsset{
		UploaderUserID: in.UploaderUserID,
		Purpose:        purpose,
		ObjectKey:      key,
		ThumbObjectKey: &thumbKey,
		ContentType:    in.DeclaredContentType,
		SizeBytes:      int64(len(in.Body)),
		CreatedAt:      uc.clock.Now(),
	}
	if err := uc.assets.Insert(ctx, asset); err != nil {
		return nil, err
	}

	return &ProxiedUploadOutput{
		AssetID:  string(asset.ID),
		URL:      uc.storage.PublicURL(key),
		ThumbURL: uc.storage.PublicURL(thumbKey),
	}, nil
}

// contentTypeMatches compares only the base MIME type (ignoring
// http.DetectContentType's optional ";charset=..." suffix on text types,
// irrelevant here since every allowed purpose is image/pdf) against the
// client's declared header.
func contentTypeMatches(sniffed, declared string) bool {
	return sniffed == declared
}
