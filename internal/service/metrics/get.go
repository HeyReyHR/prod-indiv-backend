package metrics

import (
	"context"

	serviceModel "github.com/HeyReyHR/app/internal/model"
)

func (s *service) Get(ctx context.Context, id string) (*serviceModel.Metric, error) {
	return s.repository.Get(ctx, id)
}

func (s *service) GetByKey(ctx context.Context, key string) (*serviceModel.Metric, error) {
	return s.repository.GetByKey(ctx, key)
}
