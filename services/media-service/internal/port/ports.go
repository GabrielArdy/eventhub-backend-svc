// Package port defines the interfaces the usecase layer depends on —
// owned by the core, implemented by outer-ring adapters
// (07-backend-architecture.md §2.3).
package port

import (
	"context"
	"io"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/domain"
)

type Clock interface {
	Now() time.Time
}

// ObjectStorage abstracts the S3-compatible bucket (MinIO/R2/Spaces/S3 —
// 03-file-upload-service.md §3). PresignPut never touches the bucket
// itself; Upload/PublicURL are used by the proxied path.
type ObjectStorage interface {
	// PresignPut returns a time-limited signed PUT URL the client uploads
	// directly to — a 5-minute TTL per the doc.
	PresignPut(ctx context.Context, key, contentType string) (url string, err error)
	Upload(ctx context.Context, key string, body io.Reader, contentType string, size int64) error
	PublicURL(key string) string
}

// ThumbnailGenerator produces a resized JPEG from an uploaded image — used
// only by the proxied path (event_poster).
type ThumbnailGenerator interface {
	Generate(src io.Reader) ([]byte, error)
}

// MediaAssetRepository persists the upload ledger row.
type MediaAssetRepository interface {
	Insert(ctx context.Context, a *domain.MediaAsset) error
}
