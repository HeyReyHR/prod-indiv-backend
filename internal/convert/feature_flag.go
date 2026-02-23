package convert

import (
	"github.com/google/uuid"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/model"
)

func ServiceToApiValueType(valueType model.ValueType) string {
	return string(valueType)
}

func ServiceToApiFeatureStatus(status model.FeatureStatus) lottyV1.FeatureFlagStatus {
	switch status {
	case model.FeatureStatusActive:
		return lottyV1.FeatureFlagStatusActive
	case model.FeatureStatusArchived:
		return lottyV1.FeatureFlagStatusArchived
	default:
		return lottyV1.FeatureFlagStatusActive
	}
}

func ServiceToApiDefaultValue(value interface{}, valueType model.ValueType) lottyV1.FeatureFlagDefaultValue {
	switch valueType {
	case model.ValueTypeString:
		if str, ok := value.(string); ok {
			return lottyV1.FeatureFlagDefaultValue{
				Type:   lottyV1.StringFeatureFlagDefaultValue,
				String: str,
			}
		}
	case model.ValueTypeNumber:
		if num, ok := value.(float64); ok {
			return lottyV1.FeatureFlagDefaultValue{
				Type:    lottyV1.Float64FeatureFlagDefaultValue,
				Float64: num,
			}
		}
	case model.ValueTypeBoolean:
		if b, ok := value.(bool); ok {
			return lottyV1.FeatureFlagDefaultValue{
				Type: lottyV1.BoolFeatureFlagDefaultValue,
				Bool: b,
			}
		}
	case model.ValueTypeJSON:
		return lottyV1.FeatureFlagDefaultValue{
			Type:                     lottyV1.FeatureFlagDefaultValue3FeatureFlagDefaultValue,
			FeatureFlagDefaultValue3: lottyV1.FeatureFlagDefaultValue3{},
		}
	}

	return lottyV1.FeatureFlagDefaultValue{
		Type:   lottyV1.StringFeatureFlagDefaultValue,
		String: "",
	}
}

func ServiceToApiFeatureFlag(feature *model.FeatureFlag) lottyV1.FeatureFlag {
	id, _ := uuid.Parse(feature.Id) //nolint:gosec

	apiFeature := lottyV1.FeatureFlag{
		ID:           id,
		Key:          feature.Key,
		Name:         feature.Name,
		ValueType:    ServiceToApiValueType(feature.ValueType),
		DefaultValue: ServiceToApiDefaultValue(feature.DefaultValue, feature.ValueType),
		Tags:         feature.Tags,
		CreatedAt:    feature.CreatedAt,
		UpdatedAt:    feature.UpdatedAt,
		Status:       ServiceToApiFeatureStatus(feature.Status),
	}

	if feature.Description != nil {
		apiFeature.Description = lottyV1.OptString{
			Value: *feature.Description,
			Set:   true,
		}
	}

	if feature.OwnerTeam != nil {
		apiFeature.OwnerTeam = lottyV1.OptString{
			Value: *feature.OwnerTeam,
			Set:   true,
		}
	}

	return apiFeature
}

func ServiceToApiFeatureFlags(features []*model.FeatureFlag) []lottyV1.FeatureFlag {
	apiFeatures := make([]lottyV1.FeatureFlag, 0, len(features))
	for _, feature := range features {
		apiFeatures = append(apiFeatures, ServiceToApiFeatureFlag(feature))
	}
	return apiFeatures
}
