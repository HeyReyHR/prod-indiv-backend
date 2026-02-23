package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) GetExperiment(ctx context.Context, id string) (*model.Experiment, error) {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return nil, err
	}

	return exp, nil
}
