package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/port"
)

// GetEventReportUseCase implements FR-RPT-001/002.
type GetEventReportUseCase struct {
	stats port.StatsRepository
}

func NewGetEventReportUseCase(stats port.StatsRepository) *GetEventReportUseCase {
	return &GetEventReportUseCase{stats: stats}
}

func (uc *GetEventReportUseCase) Execute(ctx context.Context, eventID, orgID string) (*domain.EventReport, error) {
	report, err := uc.stats.GetEventReport(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if report.Stats.OrgID != orgID {
		return nil, apperrors.ErrUnauthorized
	}
	return report, nil
}
