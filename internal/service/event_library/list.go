package event_library

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) List(ctx context.Context, page, size int, status *model.EventStatus, category *model.EventCategory) ([]*model.EventLibraryItem, int, error) {
	var rStatus *repoModel.EventStatus
	if status != nil {
		val := repoModel.EventStatus(*status)
		rStatus = &val
	}

	var rCategory *repoModel.EventCategory
	if category != nil {
		val := repoModel.EventCategory(*category)
		rCategory = &val
	}

	list, err := s.repository.List(ctx, page, size, rStatus, rCategory)
	if err != nil {
		return nil, 0, err
	}

	count, err := s.repository.CountEvents(ctx, rStatus, rCategory)
	if err != nil {
		return nil, 0, err
	}

	return list, count, nil
}
