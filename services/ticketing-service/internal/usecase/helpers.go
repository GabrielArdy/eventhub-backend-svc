package usecase

import (
	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
)

// translateDomainErr maps ticketing-service's local domain sentinels to
// the shared pkg/errors taxonomy at the usecase boundary — the domain
// package itself stays stdlib-only (07-backend-architecture.md §2.1).
// Both call sites already guard against this case before calling the
// domain method, so this is defense-in-depth, not the primary path.
func translateDomainErr(err error) error {
	switch {
	case err == nil:
		return nil
	case apperrors.Is(err, domain.ErrOrderNotPending):
		return apperrors.ErrOrderNotPending
	default:
		return err
	}
}
