package events

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/platform/tracing"
	"github.com/google/uuid"
)

func (s *service) SendEvent(ctx context.Context, event *model.IncomingEvent) (*model.EventAccepted, error) {
	traceCtx, mainSpan := tracing.StartSpan(ctx, "ab.event")
	defer mainSpan.End()

	stepCtx, stepSpan := tracing.StartSpan(traceCtx, "event.prepare_row")
	row, err := s.prepareRow(stepCtx, event)
	stepSpan.End()

	if err != nil {
		stepCtx, stepSpan = tracing.StartSpan(traceCtx, "event.log_rejection")
		s.logRejection(stepCtx, event, err)
		stepSpan.End()

		return nil, err
	}
	stepCtx, stepSpan = tracing.StartSpan(traceCtx, "event.insert_events")
	if err := s.eventsRepo.InsertEvents(stepCtx, []*repoModel.ClickhouseEvent{row}); err != nil {
		return nil, err
	}
	stepSpan.End()

	return &model.EventAccepted{EventId: row.EventId}, nil
}

func (s *service) resolveEventId(ctx context.Context, idempotencyKey string) (string, error) {
	if idempotencyKey == "" {
		return uuid.NewString(), nil
	}

	duplicate, err := s.idempotencyRepo.Exists(ctx, idempotencyKey)
	if err != nil {
		return "", err
	}
	if duplicate {
		return "", model.ErrEventAlreadyExists
	}

	if err := s.idempotencyRepo.Mark(ctx, idempotencyKey); err != nil {
		return "", err
	}

	return idempotencyKey, nil
}

func boolToUint8(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

func propsToStringMap(props map[string]interface{}) map[string]string {
	result := make(map[string]string, len(props))
	for k, v := range props {
		result[k] = fmt.Sprintf("%v", v)
	}
	return result
}

func rejectionReason(err error) string {
	switch {
	case errors.Is(err, model.ErrEventNotFound):
		return "unknown_event"
	case errors.Is(err, model.ErrEventArchived):
		return "event_archived"
	case errors.Is(err, model.ErrEventAlreadyExists):
		return "duplicate"
	default:
		return ""
	}
}

func (s *service) logRejection(ctx context.Context, event *model.IncomingEvent, cause error) {
	reason := rejectionReason(cause)
	if reason == "" {
		return
	}

	row := &repoModel.RejectedEvent{
		EventName:    event.EventName,
		ExperimentId: event.ExperimentId,
		Reason:       reason,
		ReceivedAt:   time.Now().UTC(),
	}
	_ = s.eventsRepo.InsertRejectedEvents(ctx, []*repoModel.RejectedEvent{row}) //nolint:gosec
}
