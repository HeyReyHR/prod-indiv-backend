package experiments

import (
	"context"

	"github.com/google/uuid"

	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/convert"
)

func (s *service) CreateExperiment(
	ctx context.Context,
	name string,
	description *string,
	featureKey string,
	hypothesis *string,
	variants []*model.ExperimentVariant,
	allocationPercentage int,
	targetingExpression *string,
	conflictDomain *string,
	createdBy string,
	durationDays int,
	metrics []*model.ExperimentMetric,
	guardrails []*model.ExperimentGuardrail,
) (*model.Experiment, error) {
	if err := s.validateExperimentInput(ctx, variants, metrics, &featureKey, targetingExpression, guardrails); err != nil {
		return nil, err
	}

	experimentId := uuid.New().String()

	repoVariants := convert.ServiceToRepoVariants(experimentId, variants)
	repoMetrics := convert.ServiceToRepoMetrics(experimentId, metrics)
	repoGuardrails := convert.ServiceToRepoGuardrails(experimentId, guardrails)

	err := s.repository.CreateExperiment(
		ctx,
		experimentId,
		name,
		description,
		featureKey,
		hypothesis,
		repoVariants,
		allocationPercentage,
		targetingExpression,
		conflictDomain,
		createdBy,
		durationDays,
		repoMetrics,
		repoGuardrails,
	)
	if err != nil {
		return nil, err
	}

	return &model.Experiment{
		Id:                   experimentId,
		Version:              1,
		Name:                 name,
		Description:          description,
		FeatureKey:           featureKey,
		Hypothesis:           hypothesis,
		Status:               model.ExperimentStatusDraft,
		AllocationPercentage: allocationPercentage,
		TargetingExpression:  targetingExpression,
		Variants:             variants,
		Metrics:              metrics,
		Guardrails:           guardrails,
		ConflictDomain:       conflictDomain,
		CreatedBy:            createdBy,
		DurationDays:         &durationDays,
	}, nil
}
