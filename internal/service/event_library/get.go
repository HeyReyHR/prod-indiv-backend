package event_library

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) Get(ctx context.Context, id string) (*model.EventLibraryItem, error) {
	event, err := s.repository.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return event, nil
}
