package event_library

import (
	"context"
	"fmt"
	"strings"

	"github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (r *repository) CountEvents(ctx context.Context, status *model.EventStatus, category *model.EventCategory) (int, error) {
	var args []interface{}
	var whereClauses []string
	argCount := 1

	utils.AddWhere(&whereClauses, &args, &argCount, "status", status)
	utils.AddWhere(&whereClauses, &args, &argCount, "category", category)

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	query := fmt.Sprintf("SELECT COUNT(*) FROM event_library %s", whereClause)

	var count int
	err := r.db.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
