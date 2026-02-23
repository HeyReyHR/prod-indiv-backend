package convert

import (
	"github.com/google/uuid"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/model"
)

func ServiceToApiEventLibraryItem(m *model.EventLibraryItem) lottyV1.EventLibraryItem {
	apiProps := make([]lottyV1.EventProperty, len(m.Properties))
	for i, p := range m.Properties {
		propId, _ := uuid.Parse(p.Id) //nolint:gosec
		apiProps[i] = lottyV1.EventProperty{
			ID: lottyV1.OptUUID{
				Value: propId,
				Set:   true,
			},
			Name: p.Name,
			Type: lottyV1.EventPropertyType(p.Type),
		}
	}
	id, _ := uuid.Parse(m.Id) //nolint:gosec
	return lottyV1.EventLibraryItem{
		ID:               id,
		Name:             m.Name,
		Description:      lottyV1.NewOptString(m.Description),
		Category:         lottyV1.EventCategory(m.Category),
		RequiresExposure: m.RequiresExposure,
		Status:           lottyV1.EventStatus(m.Status),
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
		Properties:       apiProps,
	}
}

func ServiceToApiEventLibraryItems(items []*model.EventLibraryItem) []lottyV1.EventLibraryItem {
	res := make([]lottyV1.EventLibraryItem, len(items))
	for i, item := range items {
		res[i] = ServiceToApiEventLibraryItem(item)
	}
	return res
}

func ApiToServiceEventLibraryItem(apiEvent *lottyV1.EventCreate) *model.EventLibraryItem {
	if apiEvent == nil {
		return nil
	}

	return &model.EventLibraryItem{
		Name:             apiEvent.Name,
		Description:      apiEvent.Description.Or(""),
		Category:         model.EventCategory(apiEvent.Category),
		RequiresExposure: apiEvent.RequiresExposure.Or(true),
		Properties:       ApiToServiceEventProperties(apiEvent.Properties),
	}
}

func ApiToServiceEventProperties(apiProps []lottyV1.EventProperty) []model.EventProperty {
	if len(apiProps) == 0 {
		return nil
	}
	res := make([]model.EventProperty, len(apiProps))
	for i, p := range apiProps {
		res[i] = model.EventProperty{
			Name: p.Name,
			Type: model.PropertyType(p.Type),
		}
	}
	return res
}

func ToStatusPtr(opt lottyV1.OptEventStatus) *model.EventStatus {
	if v, ok := opt.Get(); ok {
		res := model.EventStatus(v)
		return &res
	}
	return nil
}

func ToCategoryPtr(opt lottyV1.OptEventCategory) *model.EventCategory {
	if v, ok := opt.Get(); ok {
		res := model.EventCategory(v)
		return &res
	}
	return nil
}
