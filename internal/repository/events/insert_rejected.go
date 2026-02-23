package events

import (
	"context"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) InsertRejectedEvents(ctx context.Context, events []*repoModel.RejectedEvent) error {
	batch, err := r.db.PrepareBatch(ctx, "INSERT INTO rejected_events")
	if err != nil {
		return err
	}

	for _, e := range events {
		if err := batch.Append(
			e.EventName,
			e.ExperimentId,
			e.Reason,
			e.ReceivedAt,
		); err != nil {
			return err
		}
	}

	return batch.Send()
}
