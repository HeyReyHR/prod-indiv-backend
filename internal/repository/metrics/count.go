package metrics

import (
	"context"
	"fmt"
	"strings"

	"github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (r *repository) Count(ctx context.Context, status *model.MetricStatus, metricType *model.MetricType, eventName *string) (int, error) {
	var args []interface{}
	var whereClauses []string
	argCount := 1

	utils.AddWhere(&whereClauses, &args, &argCount, "status", status)
	utils.AddWhere(&whereClauses, &args, &argCount, "metric_type", metricType)
	utils.AddWhere(&whereClauses, &args, &argCount, "event_name", eventName)

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	query := fmt.Sprintf(`SELECT COUNT(*) FROM metrics %s`, whereClause)

	var count int
	err := r.db.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
