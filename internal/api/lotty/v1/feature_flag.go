package v1

import (
	"context"
	"errors"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/convert"
	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (a *api) CreateFeature(ctx context.Context, req *lottyV1.CreateFeatureRequest) (lottyV1.CreateFeatureRes, error) {
	description := utils.Opt(req.Description.IsSet(), req.Description.Value)
	ownerTeam := utils.Opt(req.OwnerTeam.IsSet(), req.OwnerTeam.Value)

	var defaultValue interface{}
	switch req.DefaultValue.Type {
	case lottyV1.StringCreateFeatureRequestDefaultValue:
		defaultValue = req.DefaultValue.String
	case lottyV1.Float64CreateFeatureRequestDefaultValue:
		defaultValue = req.DefaultValue.Float64
	case lottyV1.BoolCreateFeatureRequestDefaultValue:
		defaultValue = req.DefaultValue.Bool
	case lottyV1.CreateFeatureRequestDefaultValue3CreateFeatureRequestDefaultValue:
		defaultValue = req.DefaultValue.CreateFeatureRequestDefaultValue3
	}

	if !validateValueType(req.ValueType, req.DefaultValue.Type) {
		return &lottyV1.ValidationError{
			Error: "validation_failed",
			Details: []lottyV1.ValidationErrorDetailsItem{
				{
					Field:   "default_value",
					Error:   "type_mismatch",
					Message: "default_value type does not match value_type",
				},
			},
		}, nil
	}

	feature, err := a.featuresService.CreateFeature(ctx, req.Key, req.Name, description, model.ValueType(req.ValueType), defaultValue, ownerTeam, req.Tags)
	if err != nil {
		if errors.Is(err, model.ErrFeatureFlagAlreadyExists) {
			return &lottyV1.ConflictError{
				Error:   "feature_flag_already_exists",
				Message: "Feature flag with this key already exists",
			}, nil
		}
		return nil, err
	}

	apiFeature := convert.ServiceToApiFeatureFlag(feature)
	return &apiFeature, nil
}

func (a *api) GetFeature(ctx context.Context, params lottyV1.GetFeatureParams) (lottyV1.GetFeatureRes, error) {
	feature, activeId, err := a.featuresService.GetFeatureByKey(ctx, params.FeatureKey)
	if err != nil {
		if errors.Is(err, model.ErrFeatureFlagNotFound) {
			return &lottyV1.NotFoundError{
				Error:   "feature_flag_not_found",
				Message: "Feature flag not found",
			}, nil
		}
		return nil, err
	}

	apiFeature := convert.ServiceToApiFeatureFlag(feature)

	defaultValue := lottyV1.FeatureFlagDetailsDefaultValue{
		Type:                            lottyV1.FeatureFlagDetailsDefaultValueType(apiFeature.DefaultValue.Type),
		String:                          apiFeature.DefaultValue.String,
		Float64:                         apiFeature.DefaultValue.Float64,
		Bool:                            apiFeature.DefaultValue.Bool,
		FeatureFlagDetailsDefaultValue3: lottyV1.FeatureFlagDetailsDefaultValue3{},
	}

	return &lottyV1.FeatureFlagDetails{
		ID:               apiFeature.ID,
		Key:              apiFeature.Key,
		Name:             apiFeature.Name,
		Description:      apiFeature.Description,
		ValueType:        apiFeature.ValueType,
		DefaultValue:     defaultValue,
		OwnerTeam:        apiFeature.OwnerTeam,
		Tags:             apiFeature.Tags,
		CreatedAt:        apiFeature.CreatedAt,
		UpdatedAt:        apiFeature.UpdatedAt,
		Status:           lottyV1.FeatureFlagDetailsStatus(apiFeature.Status),
		ActiveExperiment: activeId,
	}, nil
}

func (a *api) ListFeatures(ctx context.Context, params lottyV1.ListFeaturesParams) (lottyV1.ListFeaturesRes, error) {
	team := utils.Opt(params.Team.IsSet(), params.Team.Value)

	var status *model.FeatureStatus
	if params.Status.IsSet() {
		s := model.FeatureStatus(params.Status.Value)
		status = &s
	}

	features, total, err := a.featuresService.GetFeatures(
		ctx,
		params.Page.Value,
		params.Limit.Value,
		team,
		params.Tags,
		status,
	)
	if err != nil {
		return nil, err
	}

	return &lottyV1.FeatureFlagList{
		Data:  convert.ServiceToApiFeatureFlags(features),
		Page:  params.Page.Value,
		Limit: params.Limit.Value,
		Total: total,
	}, nil
}

func (a *api) UpdateFeature(ctx context.Context, req *lottyV1.UpdateFeatureRequest, params lottyV1.UpdateFeatureParams) (lottyV1.UpdateFeatureRes, error) {
	var defaultValue interface{}
	if req.DefaultValue.IsSet() {
		switch req.DefaultValue.Value.Type {
		case lottyV1.StringUpdateFeatureRequestDefaultValue:
			defaultValue = req.DefaultValue.Value.String
		case lottyV1.Float64UpdateFeatureRequestDefaultValue:
			defaultValue = req.DefaultValue.Value.Float64
		case lottyV1.BoolUpdateFeatureRequestDefaultValue:
			defaultValue = req.DefaultValue.Value.Bool
		case lottyV1.UpdateFeatureRequestDefaultValue3UpdateFeatureRequestDefaultValue:
			defaultValue = req.DefaultValue.Value.UpdateFeatureRequestDefaultValue3
		}
	}

	description := utils.Opt(req.Description.IsSet(), req.Description.Value)

	feature, err := a.featuresService.UpdateFeature(
		ctx,
		params.FeatureKey,
		defaultValue,
		description,
		req.Tags,
	)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrFeatureFlagNotFound):
			return &lottyV1.NotFoundError{
				Error:   "feature_flag_not_found",
				Message: "Feature flag not found",
			}, nil
		case errors.Is(err, model.ErrFlagArchived):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{Field: "feature_key", Error: "archived", Message: "feature flag is archived"},
				},
			}, nil
		}
		return nil, err
	}

	apiFeature := convert.ServiceToApiFeatureFlag(feature)
	return &apiFeature, nil
}

func (a *api) ArchiveFeature(ctx context.Context, params lottyV1.ArchiveFeatureParams) (lottyV1.ArchiveFeatureRes, error) {
	archivedAt, err := a.featuresService.ArchiveFeature(ctx, params.FeatureKey)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrFeatureFlagNotFound):
			return &lottyV1.NotFoundError{
				Error:   "feature_flag_not_found",
				Message: "Feature flag not found",
			}, nil
		case errors.Is(err, model.ErrFlagArchived):
			return &lottyV1.NotFoundError{
				Error:   "feature_flag_archived",
				Message: "Feature flag is already archived",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.ArchiveFeatureOK{
		Message:    "Feature flag archived",
		Key:        params.FeatureKey,
		ArchivedAt: archivedAt,
	}, nil
}

func validateValueType(valueType lottyV1.CreateFeatureRequestValueType, defaultValueType lottyV1.CreateFeatureRequestDefaultValueType) bool {
	switch valueType {
	case "string":
		return defaultValueType == lottyV1.StringCreateFeatureRequestDefaultValue
	case "number":
		return defaultValueType == lottyV1.Float64CreateFeatureRequestDefaultValue
	case "boolean":
		return defaultValueType == lottyV1.BoolCreateFeatureRequestDefaultValue
	case "json":
		return defaultValueType == lottyV1.CreateFeatureRequestDefaultValue3CreateFeatureRequestDefaultValue
	}
	return false
}
