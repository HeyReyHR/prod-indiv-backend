package experiments

import (
	"context"
	"errors"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/platform/dsl/cel"
)

const (
	targetingEnvType = cel.EnvType("targeting")
	guardrailEnvType = cel.EnvType("guardrail")
)

//nolint:cyclop
func (s *service) validateExperimentInput(
	ctx context.Context,
	variants []*model.ExperimentVariant,
	metrics []*model.ExperimentMetric,
	featureKey *string,
	targetingExpression *string,
	guardrails []*model.ExperimentGuardrail,
) error {
	if variants != nil {
		totalWeight := 0
		controlCount := 0
		variantIds := make(map[string]bool)

		for _, v := range variants {
			if variantIds[v.VariantId] {
				return model.ErrDuplicateVariantId
			}
			variantIds[v.VariantId] = true

			totalWeight += v.Weight
			if v.IsControl {
				controlCount++
			}
		}

		if totalWeight > 100 {
			return model.ErrWeightSumExceeded
		}

		if controlCount == 0 {
			return model.ErrNoControlVariant
		}

		if controlCount > 1 {
			return model.ErrMultipleControlVariants
		}
	}

	if len(metrics) > 0 {
		primaryCount := 0
		for _, m := range metrics {
			if m.Role == model.ExperimentMetricRolePrimary {
				primaryCount++
			}
		}
		if primaryCount == 0 {
			return model.ErrNoPrimaryMetric
		}
		if primaryCount > 1 {
			return model.ErrMultiplePrimaryMetrics
		}
		for _, m := range metrics {
			metric, err := s.metricsRepository.GetByKey(ctx, m.MetricKey)
			if err != nil {
				return err
			}
			if metric.Status == model.MetricStatusArchived {
				return model.ErrMetricArchived
			}
		}
	}

	if featureKey != nil && variants != nil {
		featureFlag, _, err := s.featuresService.GetFeatureByKey(ctx, *featureKey)
		if err != nil {
			return err
		}
		if featureFlag.Status == model.FeatureStatusArchived {
			return model.ErrFlagArchived
		}
		for _, v := range variants {
			if !validateVariantValueType(v.Value, featureFlag.ValueType) {
				return model.ErrVariantTypeMismatch
			}
		}
	}

	if targetingExpression != nil && *targetingExpression != "" {
		if err := s.dslValidator.Validate(ctx, targetingEnvType, *targetingExpression); err != nil {
			return model.ErrInvalidTargetingExpression
		}
	}
	if len(guardrails) > 0 {
		for _, guardrail := range guardrails {
			for _, key := range guardrail.InvolvedMetrics {
				metric, err := s.metricsRepository.GetByKey(ctx, key)
				if err != nil {
					if errors.Is(err, model.ErrMetricNotFound) {
						return model.ErrGuardrailMetricNotFound
					}
					return err
				}
				if metric.Status == model.MetricStatusArchived {
					return model.ErrGuardrailArchived
				}
			}
			if err := s.dslValidator.Validate(ctx, guardrailEnvType, guardrail.DslExpression); err != nil {
				return model.ErrInvalidGuardrailExpression
			}
		}
	}

	return nil
}

func validateVariantValueType(value interface{}, valueType model.ValueType) bool {
	switch valueType {
	case model.ValueTypeString:
		_, ok := value.(string)
		return ok
	case model.ValueTypeNumber:
		_, ok := value.(float64)
		return ok
	case model.ValueTypeBoolean:
		_, ok := value.(bool)
		return ok
	case model.ValueTypeJSON:
		return true
	}
	return false
}

func (s *service) validateApproverGroup(ctx context.Context, experimenterId, approverId string) (*repoModel.ApproverGroup, error) {
	approverGroup, err := s.userRepository.GetApproverGroup(ctx, experimenterId)
	if err != nil {
		return nil, err
	}

	if approverGroup == nil {
		return nil, model.ErrNoApproverGroup
	}

	isInGroup := false
	for _, id := range approverGroup.Approvers {
		if id == approverId {
			isInGroup = true
			break
		}
	}

	if !isInGroup {
		return nil, model.ErrNotInApproverGroup
	}

	return approverGroup, nil
}
