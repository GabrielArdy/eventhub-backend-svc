package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/port"
)

// GetPlatformStatsUseCase implements FR-RPT-004. Admin-only access is
// enforced by the Gateway's role check, not here — this service has no
// notion of caller identity/role at all, consistent with it never being
// called by anything except the Gateway on an Admin's behalf.
type GetPlatformStatsUseCase struct {
	stats port.StatsRepository
}

func NewGetPlatformStatsUseCase(stats port.StatsRepository) *GetPlatformStatsUseCase {
	return &GetPlatformStatsUseCase{stats: stats}
}

func (uc *GetPlatformStatsUseCase) Execute(ctx context.Context) (*domain.PlatformStats, error) {
	return uc.stats.GetPlatformStats(ctx)
}
