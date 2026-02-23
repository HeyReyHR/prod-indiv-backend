package events

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) SendEventsBatch(ctx context.Context, events []*model.IncomingEvent) (*model.BatchEventResult, error) {
	batchId := uuid.NewString()
	accepted := 0
	rejected := 0

	rows := make([]*repoModel.ClickhouseEvent, 0, len(events))
	rejections := make([]*repoModel.RejectedEvent, 0)

	for _, event := range events {
		row, err := s.prepareRow(ctx, event)
		if err != nil {
			rejected++
			if reason := rejectionReason(err); reason != "" {
				rejections = append(rejections, &repoModel.RejectedEvent{
					EventName:    event.EventName,
					ExperimentId: event.ExperimentId,
					Reason:       reason,
					ReceivedAt:   time.Now().UTC(),
				})
			}
			continue
		}
		rows = append(rows, row)
		accepted++
	}

	if len(rows) > 0 {
		if err := s.eventsRepo.InsertEvents(ctx, rows); err != nil {
			return nil, err
		}
	}

	if len(rejections) > 0 {
		_ = s.eventsRepo.InsertRejectedEvents(ctx, rejections) //nolint:gosec
	}

	return &model.BatchEventResult{
		BatchId:  batchId,
		Accepted: accepted,
		Rejected: rejected,
	}, nil
}

func (s *service) prepareRow(ctx context.Context, event *model.IncomingEvent) (*repoModel.ClickhouseEvent, error) {
	libraryItem, err := s.eventLibraryRepo.GetByName(ctx, event.EventName)
	if err != nil {
		return nil, model.ErrEventNotFound
	}

	if libraryItem.Status == repoModel.EventStatusArchived {
		return nil, model.ErrEventArchived
	}

	eventId, err := s.resolveEventId(ctx, event.IdempotencyKey)
	if err != nil {
		return nil, err
	}

	return &repoModel.ClickhouseEvent{
		EventId:          eventId,
		EventName:        libraryItem.Name,
		Category:         string(libraryItem.Category),
		RequiresExposure: boolToUint8(libraryItem.RequiresExposure),
		SubjectId:        event.SubjectId,
		DecisionId:       event.DecisionId,
		ExperimentId:     event.ExperimentId,
		VariantId:        event.VariantId,
		OccurredAt:       event.OccurredAt,
		ReceivedAt:       time.Now().UTC(),
		Properties:       propsToStringMap(event.Properties),
	}, nil
}
