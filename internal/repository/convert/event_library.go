package convert

import (
	serviceModel "github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func RepoToServiceEvent(dbEvent *repoModel.EventLibraryItem, props []repoModel.EventProperty) *serviceModel.EventLibraryItem {
	if dbEvent == nil {
		return nil
	}

	serviceProps := make([]serviceModel.EventProperty, 0, len(props))
	for _, p := range props {
		serviceProps = append(serviceProps, serviceModel.EventProperty{
			Id:   p.Id,
			Name: p.Name,
			Type: serviceModel.PropertyType(p.Type),
		})
	}

	return &serviceModel.EventLibraryItem{
		Id:               dbEvent.Id,
		Name:             dbEvent.Name,
		Description:      dbEvent.Description,
		Category:         serviceModel.EventCategory(dbEvent.Category),
		RequiresExposure: dbEvent.RequiresExposure,
		Status:           serviceModel.EventStatus(dbEvent.Status),
		CreatedAt:        dbEvent.CreatedAt,
		UpdatedAt:        dbEvent.UpdatedAt,
		Properties:       serviceProps,
	}
}

func ServiceToRepoEvent(sEvent *serviceModel.EventLibraryItem) (*repoModel.EventLibraryItem, []*repoModel.EventProperty) {
	if sEvent == nil {
		return nil, nil
	}

	repoEvent := &repoModel.EventLibraryItem{
		Id:               sEvent.Id,
		Name:             sEvent.Name,
		Description:      sEvent.Description,
		Category:         repoModel.EventCategory(sEvent.Category),
		RequiresExposure: sEvent.RequiresExposure,
		Status:           repoModel.EventStatus(sEvent.Status),
		CreatedAt:        sEvent.CreatedAt,
		UpdatedAt:        sEvent.UpdatedAt,
	}

	var repoProps []*repoModel.EventProperty
	if len(sEvent.Properties) > 0 {
		repoProps = make([]*repoModel.EventProperty, 0, len(sEvent.Properties))
		for _, p := range sEvent.Properties {
			repoProps = append(repoProps, &repoModel.EventProperty{
				Name: p.Name,
				Type: repoModel.PropertyType(p.Type),
			})
		}
	}

	return repoEvent, repoProps
}
