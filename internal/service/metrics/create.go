package metrics

import (
	"context"
	"regexp"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

var snakeCaseRegexp = regexp.MustCompile(`^[a-z0-9_]+$`)

func (s *service) Create(ctx context.Context, key, name string, description *string, metricType model.MetricType, eventName, propertyId, valueField string, direction model.MetricDirection) (*model.Metric, error) {
	if !snakeCaseRegexp.MatchString(key) {
		return nil, model.ErrSnakeCaseOnly
	}

	event, err := s.eventRepository.GetByName(ctx, eventName)
	if err != nil {
		return nil, err
	}

	if model.EventStatus(event.Status) == model.EventStatusArchived {
		return nil, model.ErrEventArchived
	}

	prop, err := s.eventRepository.GetPropertyById(ctx, propertyId)
	if err != nil {
		return nil, err
	}
	if prop.Name != valueField {
		return nil, model.ErrValueFieldPropertyDoesntMatch
	}
	if !isCompatible(metricType, model.PropertyType(prop.Type)) {
		return nil, model.ErrIncompatiblePropAndMetricTypes
	}

	if prop.EventId != event.Id {
		return nil, model.ErrPropAndEventIdMismatch
	}

	id, err := s.repository.Create(ctx, key, name, description, repoModel.MetricType(metricType), eventName, propertyId, valueField, repoModel.MetricDirection(direction))
	if err != nil {
		return nil, err
	}

	return s.repository.Get(ctx, id)
}

func isCompatible(mType model.MetricType, pType model.PropertyType) bool {
	switch mType {
	case model.MetricTypeSumValue, model.MetricTypeAvgValue, model.MetricTypeP95Value:
		return pType == model.PropertyTypeNumber
	case model.MetricTypeErrorRate, model.MetricTypeConversionRate:
		return true
	default:
		return true
	}
}
