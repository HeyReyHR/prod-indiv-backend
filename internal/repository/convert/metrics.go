package convert

import (
	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func RepoToServiceMetric(dbMetric model.Metric, dbProp model.EventProperty) *serviceModel.Metric {
	return &serviceModel.Metric{
		Id:          dbMetric.Id,
		Key:         dbMetric.Key,
		Name:        dbMetric.Name,
		Description: dbMetric.Description,
		MetricType:  serviceModel.MetricType(dbMetric.MetricType),
		EventName:   dbMetric.EventName,
		Property:    toServiceProperty(dbProp),
		ValueField:  dbMetric.ValueField,
		Direction:   serviceModel.MetricDirection(dbMetric.Direction),
		Status:      serviceModel.MetricStatus(dbMetric.Status),
		CreatedAt:   dbMetric.CreatedAt,
		UpdatedAt:   dbMetric.UpdatedAt,
	}
}

func toServiceProperty(dbProp model.EventProperty) serviceModel.EventProperty {
	return serviceModel.EventProperty{
		Name: dbProp.Name,
		Type: serviceModel.PropertyType(dbProp.Type),
	}
}
