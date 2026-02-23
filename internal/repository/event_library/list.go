package event_library

import (
	"context"
	"fmt"
	"strings"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/convert"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) List(ctx context.Context, page, limit int, status *model.EventStatus, category *model.EventCategory) ([]*serviceModel.EventLibraryItem, error) {
	var args []interface{}
	var whereClauses []string
	argCount := 1

	if status != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *status)
		argCount++
	}
	if category != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("category = $%d", argCount))
		args = append(args, *category)
		argCount++
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	offset := (page - 1) * limit
	query := fmt.Sprintf(`
		SELECT id, name, description, category, requires_exposure, status, created_at, updated_at
		FROM event_library
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argCount, argCount+1)
	args = append(args, limit, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*serviceModel.EventLibraryItem
	var ids []string
	var repoItems []*model.EventLibraryItem

	for rows.Next() {
		var item model.EventLibraryItem
		if err = rows.Scan(
			&item.Id, &item.Name, &item.Description, &item.Category,
			&item.RequiresExposure, &item.Status, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		repoItems = append(repoItems, &item)
		ids = append(ids, item.Id)
	}

	if len(ids) == 0 {
		return items, nil
	}

	propsRows, err := r.db.Query(ctx, `
		SELECT id, event_id, name, type, created_at
		FROM event_properties
		WHERE event_id = ANY($1)
	`, ids)
	if err != nil {
		return nil, err
	}
	defer propsRows.Close()

	propsByEvent := make(map[string][]model.EventProperty)
	for propsRows.Next() {
		var p model.EventProperty
		if err = propsRows.Scan(&p.Id, &p.EventId, &p.Name, &p.Type, &p.CreatedAt); err != nil {
			return nil, err
		}
		propsByEvent[p.EventId] = append(propsByEvent[p.EventId], p)
	}

	for _, item := range repoItems {
		items = append(items, convert.RepoToServiceEvent(item, propsByEvent[item.Id]))
	}

	return items, nil
}
