package event_library

import (
	"context"
	"regexp"

	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/convert"
)

var snakeCaseRegexp = regexp.MustCompile(`^[a-z0-9_]+$`)

func (s *service) Create(ctx context.Context, event *model.EventLibraryItem) (*model.EventLibraryItem, error) {
	if !snakeCaseRegexp.MatchString(event.Name) {
		return nil, model.ErrSnakeCaseOnly
	}

	if len(event.Properties) > 0 {
		for _, prop := range event.Properties {
			if !validateEventPropsValueType(prop.Type) {
				return nil, model.ErrEventPropUnsupportedType
			}
		}
	}

	if event.RequiresExposure && event.Category == model.EventCategoryExposure {
		return nil, model.ErrExposureCantRequireExposure
	}

	repoEvent, repoProps := convert.ServiceToRepoEvent(event)

	id, err := s.repository.Create(ctx, repoEvent, repoProps)
	if err != nil {
		return nil, err
	}

	createdEvent, err := s.repository.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return createdEvent, nil
}

func validateEventPropsValueType(propType model.PropertyType) bool {
	switch propType {
	case model.PropertyTypeString:
		return true
	case model.PropertyTypeBoolean:
		return true
	case model.PropertyTypeNumber:
		return true
	}
	return false
}
