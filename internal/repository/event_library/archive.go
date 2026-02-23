package event_library

import (
	"context"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) Archive(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `UPDATE event_library SET status = $2 WHERE id = $1`, id, model.EventStatusArchived)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return serviceModel.ErrEventNotFound
	}

	return nil
}
