package v1

import (
	"context"
	"errors"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/convert"
	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (a *api) CreateMetric(ctx context.Context, req *lottyV1.CreateMetricRequest) (lottyV1.CreateMetricRes, error) {
	description := utils.Opt(req.Description.IsSet(), req.Description.Value)

	metric, err := a.metricsService.Create(
		ctx,
		req.Key,
		req.Name,
		description,
		model.MetricType(req.MetricType),
		req.EventName,
		req.PropertyID.String(),
		req.ValueField.Or(""),
		model.MetricDirection(req.Direction),
	)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrMetricAlreadyExists):
			return &lottyV1.ConflictError{
				Error:   "metric_already_exists",
				Message: "metric with this key already exists",
			}, nil
		case errors.Is(err, model.ErrEventNotFound):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{Field: "event_name", Error: "not_found", Message: "event not found"},
				},
			}, nil
		case errors.Is(err, model.ErrEventArchived):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{Field: "event_name", Error: "archived", Message: "event is archived"},
				},
			}, nil
		case errors.Is(err, model.ErrValueFieldPropertyDoesntMatch):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "value_field",
						Error:   "value_field_and_property_match",
						Message: "Value field you entered does not exist in selected property",
					},
				},
			}, nil
		case errors.Is(err, model.ErrPropertyNotFound):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{Field: "property_id", Error: "not_found", Message: "event property not found"},
				},
			}, nil
		case errors.Is(err, model.ErrIncompatiblePropAndMetricTypes):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{Field: "property_id", Error: "incompatible_type", Message: "property type is incompatible with metric type"},
				},
			}, nil
		case errors.Is(err, model.ErrPropAndEventIdMismatch):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{Field: "property_id", Error: "event_mismatch", Message: "property does not belong to the specified event"},
				},
			}, nil
		case errors.Is(err, model.ErrSnakeCaseOnly):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{Field: "key", Error: "invalid_format", Message: "key must be snake_case (a-z, 0-9, underscore)"},
				},
			}, nil
		}
		return nil, err
	}

	apiMetric := convert.ServiceToApiMetric(metric)
	return &apiMetric, nil
}

func (a *api) ListMetrics(ctx context.Context, params lottyV1.ListMetricsParams) (lottyV1.ListMetricsRes, error) {
	var metricType *model.MetricType
	if params.MetricType.IsSet() {
		mt := model.MetricType(params.MetricType.Value)
		metricType = &mt
	}
	var status *model.MetricStatus
	if params.Status.IsSet() {
		ms := model.MetricStatus(params.MetricType.Value)
		status = &ms
	}
	eventName := utils.Opt(params.EventName.IsSet(), params.EventName.Value)
	metrics, total, err := a.metricsService.List(ctx, params.Page.Value, params.Limit.Value, status, metricType, eventName)
	if err != nil {
		return nil, err
	}

	return &lottyV1.MetricList{
		Data:  convert.ServiceToApiMetricList(metrics),
		Page:  params.Page.Value,
		Limit: params.Limit.Value,
		Total: total,
	}, nil
}

func (a *api) GetMetric(ctx context.Context, params lottyV1.GetMetricParams) (lottyV1.GetMetricRes, error) {
	metric, err := a.metricsService.GetByKey(ctx, params.MetricKey)
	if err != nil {
		if errors.Is(err, model.ErrMetricNotFound) {
			return &lottyV1.NotFoundError{
				Error:   "metric_not_found",
				Message: "metric not found",
			}, nil
		}
		return nil, err
	}

	apiMetric := convert.ServiceToApiMetric(metric)
	return &apiMetric, nil
}

func (a *api) UpdateMetric(ctx context.Context, req *lottyV1.UpdateMetricReq, params lottyV1.UpdateMetricParams) (lottyV1.UpdateMetricRes, error) {
	var description *string
	if req.Description.IsSet() {
		description = &req.Description.Value
	}

	var direction *model.MetricDirection
	if req.Direction.IsSet() {
		d := model.MetricDirection(req.Direction.Value)
		direction = &d
	}

	metric, err := a.metricsService.UpdateMetric(ctx, params.MetricKey, description, direction)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrMetricNotFound):
			return &lottyV1.NotFoundError{
				Error:   "metric_not_found",
				Message: "metric not found",
			}, nil
		case errors.Is(err, model.ErrMetricArchived):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{Field: "metric_key", Error: "archived", Message: "metric is archived"},
				},
			}, nil
		}
		return nil, err
	}

	apiMetric := convert.ServiceToApiMetric(metric)
	return &apiMetric, nil
}

func (a *api) ArchiveMetric(ctx context.Context, params lottyV1.ArchiveMetricParams) (lottyV1.ArchiveMetricRes, error) {
	err := a.metricsService.ArchiveMetric(ctx, params.MetricKey)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrMetricNotFound):
			return &lottyV1.NotFoundError{
				Error:   "metric_not_found",
				Message: "metric not found",
			}, nil
		case errors.Is(err, model.ErrMetricArchived):
			return &lottyV1.NotFoundError{
				Error:   "metric_archived",
				Message: "metric is already archived",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.ArchiveMetricNoContent{}, nil
}
