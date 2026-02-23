package event_library

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) Archive(ctx context.Context, id string) error {
	event, err := s.repository.Get(ctx, id)
	if err != nil {
		return err
	}
	if event.Status == model.EventStatusArchived {
		return model.ErrEventArchived
	}

	return s.repository.Archive(ctx, id)
}
