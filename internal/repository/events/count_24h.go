package events

import "context"

func (r *repository) CountEvents24h(ctx context.Context) (int, error) {
	var count uint64
	row := r.db.QueryRow(ctx, `
		SELECT count()
		FROM events
		WHERE occurred_at >= now() - toIntervalHour(24)
	`)
	if err := row.Scan(&count); err != nil {
		return 0, err
	}
	return int(count), nil //nolint:gosec
}
