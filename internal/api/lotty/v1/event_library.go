package v1

import (
	"context"
	"errors"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/convert"
	"github.com/HeyReyHR/app/internal/model"
)

func (a *api) EventLibraryGet(ctx context.Context, params lottyV1.EventLibraryGetParams) (lottyV1.EventLibraryGetRes, error) {
	status := convert.ToStatusPtr(params.Status)
	category := convert.ToCategoryPtr(params.Category)

	events, count, err := a.eventLibraryService.List(ctx, params.Page.Value, params.Size.Value, status, category)
	if err != nil {
		return nil, err
	}
	return &lottyV1.EventListResponse{
		Items: convert.ServiceToApiEventLibraryItems(events),
		Total: count,
		Page:  params.Page.Value,
		Size:  params.Size.Value,
	}, nil
}

func (a *api) EventLibraryPost(ctx context.Context, req *lottyV1.EventCreate) (lottyV1.EventLibraryPostRes, error) {
	eventModel := convert.ApiToServiceEventLibraryItem(req)
	createdEvent, err := a.eventLibraryService.Create(ctx, eventModel)
	if err != nil {
		if errors.Is(err, model.ErrEventAlreadyExists) {
			return &lottyV1.ConflictError{
				Error:   "event_already_exists",
				Message: "Even with this name already exists",
			}, nil
		}
		if errors.Is(err, model.ErrEventPropUnsupportedType) {
			return &lottyV1.ValidationError{
				Error: "prop_type_validation",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "properties.type",
						Error:   "unsupported_prop_type",
						Message: "either string boolean number",
					},
				},
			}, nil
		}
		if errors.Is(err, model.ErrExposureCantRequireExposure) {
			return &lottyV1.ValidationError{
				Error: "exposure_validation",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "exposure",
						Error:   "exposure_for_exposure	",
						Message: "Category 'exposure' cant have 'requires_exposure': true",
					},
				},
			}, nil
		}
		return nil, err
	}

	res := convert.ServiceToApiEventLibraryItem(createdEvent)
	return &res, nil
}

func (a *api) EventLibraryIDDelete(ctx context.Context, params lottyV1.EventLibraryIDDeleteParams) (lottyV1.EventLibraryIDDeleteRes, error) {
	err := a.eventLibraryService.Archive(ctx, params.ID.String())
	if err != nil {
		switch {
		case errors.Is(err, model.ErrEventNotFound):
			return &lottyV1.NotFoundError{
				Error:   "event_not_found",
				Message: "Event with this id is not found",
			}, nil
		case errors.Is(err, model.ErrEventArchived):
			return &lottyV1.NotFoundError{
				Error:   "event_archived",
				Message: "Event is already archived",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.EventLibraryIDDeleteNoContent{}, nil
}

func (a *api) EventLibraryIDGet(ctx context.Context, params lottyV1.EventLibraryIDGetParams) (lottyV1.EventLibraryIDGetRes, error) {
	event, err := a.eventLibraryService.Get(ctx, params.ID.String())
	if err != nil {
		if errors.Is(err, model.ErrEventNotFound) {
			return &lottyV1.NotFoundError{
				Error:   "event_not_found",
				Message: "Event with this id is not found",
			}, nil
		}
		return nil, err

	}

	res := convert.ServiceToApiEventLibraryItem(event)
	return &res, nil
}
