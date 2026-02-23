package event_library

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetByName(ctx context.Context, name string) (*model.EventLibraryItem, error) {
	var event model.EventLibraryItem

	query := `
        SELECT id, name, description, category, requires_exposure, status, created_at, updated_at 
        FROM event_library 
        WHERE name = $1
    `

	err := r.db.QueryRow(ctx, query, name).Scan(
		&event.Id, &event.Name, &event.Description, &event.Category,
		&event.RequiresExposure, &event.Status, &event.CreatedAt, &event.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, serviceModel.ErrEventNotFound
		}
		return nil, err
	}

	return &event, nil
}
