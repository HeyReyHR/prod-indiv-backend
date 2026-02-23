package metrics

import (
	"context"
	"fmt"
	"strings"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) Update(ctx context.Context, key string, description *string, direction *model.MetricDirection) error {
	var setClauses []string
	var args []interface{}
	argCount := 1

	if description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argCount))
		args = append(args, *description)
		argCount++
	}
	if direction != nil {
		setClauses = append(setClauses, fmt.Sprintf("direction = $%d", argCount))
		args = append(args, *direction)
		argCount++
	}

	if len(setClauses) == 0 {
		return nil
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	query := fmt.Sprintf(
		"UPDATE metrics SET %s WHERE key = $%d",
		strings.Join(setClauses, ", "),
		argCount,
	)
	args = append(args, key)

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return serviceModel.ErrMetricNotFound
	}

	return nil
}
