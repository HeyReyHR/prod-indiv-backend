package experiments

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/HeyReyHR/app/internal/model"
	repoConvert "github.com/HeyReyHR/app/internal/repository/convert"
)

func (s *service) UpdateExperiment(
	ctx context.Context,
	id string,
	name *string,
	description *string,
	featureKey *string,
	hypothesis *string,
	variants []*model.ExperimentVariant,
	allocationPercentage *int,
	targetingExpression *string,
	conflictDomain *string,
	durationDays *int,
	metrics []*model.ExperimentMetric,
	guardrails []*model.ExperimentGuardrail,
) (*model.Experiment, error) {
	if err := s.validateExperimentInput(ctx, variants, metrics, featureKey, targetingExpression, guardrails); err != nil {
		return nil, err
	}

	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrExperimentNotFound
		}
		return nil, err
	}
	if exp.Status != model.ExperimentStatusDraft {
		return nil, model.ErrExperimentNotDraft
	}

	repoVariants := repoConvert.ServiceToRepoVariants(id, variants)
	repoMetrics := repoConvert.ServiceToRepoMetrics(id, metrics)
	repoGuardrails := repoConvert.ServiceToRepoGuardrails(id, guardrails)

	if err = s.repository.UpdateExperiment(
		ctx,
		id,
		name,
		description,
		featureKey,
		hypothesis,
		allocationPercentage,
		targetingExpression,
		conflictDomain,
		durationDays,
		repoVariants,
		repoMetrics,
		repoGuardrails,
	); err != nil {
		return nil, err
	}

	newExp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return nil, err
	}

	return newExp, nil
}
