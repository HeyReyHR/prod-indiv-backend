package event_library

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) Create(ctx context.Context, event *model.EventLibraryItem, props []*model.EventProperty) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var eventID string
	query := `
		INSERT INTO event_library (name, description, category, requires_exposure) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id
	`

	err = tx.QueryRow(ctx, query, event.Name, event.Description, event.Category, event.RequiresExposure).Scan(&eventID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", serviceModel.ErrEventAlreadyExists
		}
		return "", err
	}
	if len(props) > 0 {
		batch := &pgx.Batch{}
		for _, p := range props {
			batch.Queue(
				`INSERT INTO event_properties (event_id, name, type) VALUES ($1, $2, $3)`,
				eventID, p.Name, p.Type,
			)
		}

		br := tx.SendBatch(ctx, batch)

		for range props {
			if _, execErr := br.Exec(); execErr != nil {
				br.Close() //nolint:errcheck,gosec
				err = execErr
				return "", err
			}
		}

		if closeErr := br.Close(); closeErr != nil {
			err = closeErr
			return "", err
		}
	}

	return eventID, tx.Commit(ctx)
}
