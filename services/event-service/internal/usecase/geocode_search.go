package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

// GeocodeSearchUseCase is a thin passthrough — this is infra (proxying a
// third-party API so the frontend never calls it directly), not a
// bounded-context concern, so there's no domain logic beyond input
// validation.
type GeocodeSearchUseCase struct {
	geocode port.GeocodeClient
}

func NewGeocodeSearchUseCase(geocode port.GeocodeClient) *GeocodeSearchUseCase {
	return &GeocodeSearchUseCase{geocode: geocode}
}

func (uc *GeocodeSearchUseCase) Execute(ctx context.Context, query string) ([]port.GeocodeResult, error) {
	if query == "" {
		return nil, &apperrors.ValidationError{Field: "query", Message: "is required"}
	}
	return uc.geocode.Search(ctx, query)
}

// GeocodeReverseUseCase resolves a lat/lng pair back to a display address.
type GeocodeReverseUseCase struct {
	geocode port.GeocodeClient
}

func NewGeocodeReverseUseCase(geocode port.GeocodeClient) *GeocodeReverseUseCase {
	return &GeocodeReverseUseCase{geocode: geocode}
}

func (uc *GeocodeReverseUseCase) Execute(ctx context.Context, lat, lng float64) (*port.GeocodeResult, error) {
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return nil, &apperrors.ValidationError{Field: "lat/lng", Message: "out of range"}
	}
	return uc.geocode.Reverse(ctx, lat, lng)
}
