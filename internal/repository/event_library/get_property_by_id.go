package event_library

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetPropertyById(ctx context.Context, id string) (*model.EventProperty, error) {
	var prop model.EventProperty

	query := `
        SELECT id, event_id, name, type, created_at
        FROM event_properties
        WHERE id = $1
    `

	err := r.db.QueryRow(ctx, query, id).Scan(
		&prop.Id,
		&prop.EventId,
		&prop.Name,
		&prop.Type,
		&prop.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, serviceModel.ErrPropertyNotFound
		}
		return nil, err
	}

	return &prop, nil
}
