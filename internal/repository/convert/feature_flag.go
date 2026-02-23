package convert

import (
	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func RepoToServiceFeatureFlag(feature *repoModel.FeatureFlag) *model.FeatureFlag {
	return &model.FeatureFlag{
		Id:           feature.Id,
		Key:          feature.Key,
		Name:         feature.Name,
		Description:  feature.Description,
		ValueType:    model.ValueType(feature.ValueType),
		DefaultValue: feature.DefaultValue,
		OwnerTeam:    feature.OwnerTeam,
		Tags:         feature.Tags,
		Status:       model.FeatureStatus(feature.Status),
		CreatedAt:    feature.CreatedAt,
		UpdatedAt:    feature.UpdatedAt,
	}
}
