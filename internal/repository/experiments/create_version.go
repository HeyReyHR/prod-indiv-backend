package experiments

import "context"

func (r *repository) CreateVersion(ctx context.Context, id string, version int, snapshot any, createdBy string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO experiment_versions (
			id, experiment_version, snapshot, createdBy
		) VALUES ($1, $2, $3, $4)
	`, id, version, snapshot, createdBy)
	return err
}
