package events

import (
	"context"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) InsertEvents(ctx context.Context, events []*repoModel.ClickhouseEvent) error {
	batch, err := r.db.PrepareBatch(ctx, "INSERT INTO events")
	if err != nil {
		return err
	}

	for _, e := range events {
		if err := batch.Append(
			e.EventId,
			e.EventName,
			e.Category,
			e.RequiresExposure,
			e.SubjectId,
			e.DecisionId,
			e.ExperimentId,
			e.VariantId,
			e.OccurredAt,
			e.ReceivedAt,
			e.Properties,
		); err != nil {
			return err
		}
	}

	return batch.Send()
}
