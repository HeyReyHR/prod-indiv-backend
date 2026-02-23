package reporting

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) GetAttribution(ctx context.Context, experimentId string) (*model.AttributionResult, error) {
	row, err := s.reportingRepo.GetAttribution(ctx, experimentId)
	if err != nil {
		return nil, err
	}

	return &model.AttributionResult{
		TotalDecisions:              int(row.TotalDecisions),              //nolint:gosec
		DecisionsWithAttribution:    int(row.DecisionsWithAttribution),    //nolint:gosec
		DecisionsWithoutAttribution: int(row.DecisionsWithoutAttribution), //nolint:gosec
	}, nil
}
