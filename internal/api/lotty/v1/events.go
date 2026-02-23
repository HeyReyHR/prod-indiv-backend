package v1

import (
	"context"
	"errors"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/convert"
	"github.com/HeyReyHR/app/internal/model"
)

func (a *api) SendEvent(ctx context.Context, req *lottyV1.Event) (lottyV1.SendEventRes, error) {
	event, err := convert.ApiToServiceEvent(req)
	if err != nil {
		return &lottyV1.ValidationError{
			Error: "validation_failed",
			Details: []lottyV1.ValidationErrorDetailsItem{
				{Field: "properties", Error: "invalid_type", Message: err.Error()},
			},
		}, nil
	}

	accepted, err := a.eventsService.SendEvent(ctx, event)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrEventAlreadyExists):
			return &lottyV1.SendEventConflict{
				Error: lottyV1.NewOptString("duplicate_event"),
			}, nil
		case errors.Is(err, model.ErrEventNotFound):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{Field: "event_name", Error: "unknown_event", Message: "event name is not registered in the event library"},
				},
			}, nil
		case errors.Is(err, model.ErrEventArchived):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{Field: "event_name", Error: "event_archived", Message: "event is archived and no longer accepts data"},
				},
			}, nil
		}
		return nil, err
	}

	return &lottyV1.EventAccepted{
		EventID: accepted.EventId,
		Status:  lottyV1.EventAcceptedStatusAccepted,
	}, nil
}

func (a *api) SendEventsBatch(ctx context.Context, req *lottyV1.SendEventsBatchReq) (*lottyV1.BatchEventResponse, error) {
	events := make([]*model.IncomingEvent, 0, len(req.Events))
	for i := range req.Events {
		event, err := convert.ApiToServiceEvent(&req.Events[i])
		if err != nil {
			// skip malformed events; the service will count them as rejected
			continue
		}
		events = append(events, event)
	}

	result, err := a.eventsService.SendEventsBatch(ctx, events)
	if err != nil {
		return nil, err
	}

	return &lottyV1.BatchEventResponse{
		BatchID:  result.BatchId,
		Accepted: result.Accepted,
		Rejected: result.Rejected,
	}, nil
}
