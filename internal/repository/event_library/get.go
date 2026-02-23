package event_library

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/convert"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) Get(ctx context.Context, id string) (*serviceModel.EventLibraryItem, error) {
	var item model.EventLibraryItem
	query := `
        SELECT id, name, description, category, requires_exposure, status, created_at, updated_at 
        FROM event_library 
        WHERE id = $1
    `

	err := r.db.QueryRow(ctx, query, id).Scan(
		&item.Id,
		&item.Name,
		&item.Description,
		&item.Category,
		&item.RequiresExposure,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, serviceModel.ErrEventNotFound
		}
		return nil, err
	}

	rows, err := r.db.Query(ctx, `
        SELECT id, event_id, name, type, created_at
        FROM event_properties
        WHERE event_id = $1
    `, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []model.EventProperty
	for rows.Next() {
		var e model.EventProperty
		if err = rows.Scan(&e.Id, &e.EventId, &e.Name, &e.Type, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	return convert.RepoToServiceEvent(&item, events), nil
}
