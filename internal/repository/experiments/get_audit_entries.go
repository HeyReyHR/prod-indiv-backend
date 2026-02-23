package experiments

import (
	"context"
	"fmt"
	"time"

	serviceModel "github.com/HeyReyHR/app/internal/model"
)

func (r *repository) GetAuditEntries(ctx context.Context, experimentId, action *string, hours int) ([]*serviceModel.AuditEntry, error) {
	since := time.Now().UTC().Add(-time.Duration(hours) * time.Hour)

	whereClauses := []string{"changed_at >= $1"}
	args := []interface{}{since}
	argIdx := 2

	if experimentId != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("experiment_id = $%d", argIdx))
		args = append(args, *experimentId)
		argIdx++
	}
	if action != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("to_status = $%d", argIdx))
		args = append(args, *action)
	}

	query := `
		SELECT experiment_id, to_status, changed_by, changed_at
		FROM experiments_status_history
		WHERE `
	for i, clause := range whereClauses {
		if i > 0 {
			query += " AND "
		}
		query += clause
	}
	query += " ORDER BY changed_at DESC"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*serviceModel.AuditEntry
	for rows.Next() {
		e := &serviceModel.AuditEntry{}
		if err := rows.Scan(&e.ExperimentId, &e.Action, &e.UserId, &e.Timestamp); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
