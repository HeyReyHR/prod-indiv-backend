package convert

import (
	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

// ToServiceExample converts repository model to service model
func ToServiceExample(repoExample *repoModel.Example) *model.Example {
	if repoExample == nil {
		return nil
	}

	return &model.Example{
		ID:        repoExample.ID,
		Name:      repoExample.Name,
		CreatedAt: repoExample.CreatedAt,
		UpdatedAt: repoExample.UpdatedAt,
	}
}

// ToRepoExample converts service model to repository model
func ToRepoExample(serviceExample *model.Example) *repoModel.Example {
	if serviceExample == nil {
		return nil
	}

	return &repoModel.Example{
		ID:        serviceExample.ID,
		Name:      serviceExample.Name,
		CreatedAt: serviceExample.CreatedAt,
		UpdatedAt: serviceExample.UpdatedAt,
	}
}
