package features

import (
	"context"
	"time"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) ArchiveFeature(ctx context.Context, key string) (time.Time, error) {
	feature, _, err := s.GetFeatureByKey(ctx, key)
	if err != nil {
		return time.Time{}, err
	}
	if feature.Status == model.FeatureStatusArchived {
		return time.Time{}, model.ErrFlagArchived
	}

	return s.repository.ArchiveFeature(ctx, key)
}
