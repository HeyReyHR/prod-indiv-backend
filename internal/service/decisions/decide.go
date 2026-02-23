package decisions

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/HeyReyHR/app/internal/convert"
	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/platform/dsl/cel"
	"github.com/HeyReyHR/app/platform/hash"
)

//nolint:cyclop
func (s *service) Decide(ctx context.Context, req *model.DecisionRequest) (*model.Decision, error) {
	// step 1: check cache for existing decision
	cachedDecision, err := s.decisionsRepo.GetDecision(ctx, req.SubjectId, req.FeatureKey)
	if err != nil && !errors.Is(err, model.ErrDecisionNotFound) {
		return nil, err
	}

	if cachedDecision != nil {
		return convert.DecisionFromRepo(cachedDecision), nil
	}

	// step 2: get a feature flag
	featureFlag, err := s.featuresRepo.GetFeatureByKey(ctx, req.FeatureKey)
	if err != nil {
		return nil, err
	}

	// step 3: белсенді эксперименттердің болуын тексеру
	experimentId, err := s.experimentsRepo.GetActiveExperimentIdByFeatureFlag(ctx, req.FeatureKey)
	if err != nil {
		if errors.Is(err, model.ErrExperimentNotFound) {
			return s.createDefaultDecision(ctx, req, model.DecisionReasonNoActiveExperiment, featureFlag.DefaultValue, nil)
		}
		return nil, err
	}

	experiment, err := s.experimentsRepo.GetExperiment(ctx, experimentId)
	if err != nil {
		return nil, err
	}

	// step 4: fatigue protection - check if user exceeded max concurrent experiments
	activeExperiments, err := s.decisionsRepo.GetUserActiveExperiments(ctx, req.SubjectId)
	if err != nil {
		return nil, err
	}

	if len(activeExperiments) >= s.fatigueProtectionCap {
		return s.createDefaultDecision(ctx, req, model.DecisionReasonCapExceeded, featureFlag.DefaultValue, nil)
	}

	// step 5: conflict resolution via jump hash
	if experiment.ConflictDomain != nil && *experiment.ConflictDomain != "" {
		experimentIds, err := s.experimentsRepo.GetActiveExperimentIdsByConflictDomain(ctx, *experiment.ConflictDomain)
		if err != nil {
			return nil, err
		}

		if len(experimentIds) > 1 {
			winnerIndex := s.hasher.JumpHash(*experiment.ConflictDomain+req.SubjectId, len(experimentIds))
			winnerId := experimentIds[winnerIndex]

			if winnerId != experiment.Id {
				conflictInfo := &model.ConflictInfo{
					ConflictDomain:      *experiment.ConflictDomain,
					WinningExperimentId: winnerId,
				}
				return s.createDefaultDecision(ctx, req, model.DecisionReasonConflictLost, featureFlag.DefaultValue, conflictInfo)
			}
		}
	}

	// step 6: targeting - evaluate targeting expression
	if experiment.TargetingExpression != nil && *experiment.TargetingExpression != "" {
		matched, err := s.dsl.Evaluate(ctx, cel.EnvType("targeting"), *experiment.TargetingExpression, req.SubjectAttributes)
		if err != nil {
			return nil, err
		}

		if !matched {
			return s.createDefaultDecision(ctx, req, model.DecisionReasonTargetingNotMatched, featureFlag.DefaultValue, nil)
		}
	}

	// step 7: allocation - check if a user falls into allocation percentage
	allocationHash := s.hasher.Hash(req.SubjectId + experiment.Id)
	if allocationHash >= experiment.AllocationPercentage {
		return s.createDefaultDecision(ctx, req, model.DecisionReasonNotInAllocationSample, featureFlag.DefaultValue, nil)
	}

	// step 8: variant selection
	variantWeights := make([]hash.VariantWeight, 0, len(experiment.Variants))
	for _, v := range experiment.Variants {
		variantWeights = append(variantWeights, hash.VariantWeight{
			VariantId: v.VariantId,
			Weight:    v.Weight,
		})
	}

	intervals := s.hasher.BuildVariantIntervals(variantWeights)
	variantHash := s.hasher.HashWithSeed(req.SubjectId, experiment.Id)
	selectedVariantId := s.hasher.SelectVariant(variantHash, intervals)

	// find the selected variant
	var selectedVariant *model.ExperimentVariant
	for _, v := range experiment.Variants {
		if v.VariantId == selectedVariantId {
			selectedVariant = v
			break
		}
	}

	if selectedVariant == nil {
		return nil, model.ErrVariantNotFound
	}

	// step 9: create and store decision
	decision := &model.Decision{
		DecisionId:     uuid.NewString(),
		FeatureKey:     req.FeatureKey,
		Value:          selectedVariant.Value,
		VariantId:      &selectedVariant.VariantId,
		ExperimentId:   &experiment.Id,
		ExperimentName: &experiment.Name,
		InExperiment:   true,
		Reason:         model.DecisionReasonAssignedToExperiment,
		ConflictInfo:   nil,
	}

	// store in cache
	repoDecision := convert.DecisionToRepo(decision)
	if err := s.decisionsRepo.StoreDecision(ctx, req.SubjectId, req.FeatureKey, repoDecision); err != nil {
		return nil, err
	}

	// add to user's active experiments
	if err := s.decisionsRepo.AddUserActiveExperiment(ctx, req.SubjectId, experiment.Id); err != nil {
		return nil, err
	}

	return decision, nil
}

func (s *service) createDefaultDecision(ctx context.Context, req *model.DecisionRequest, reason model.DecisionReason, defaultValue interface{}, conflictInfo *model.ConflictInfo) (*model.Decision, error) {
	value := defaultValue
	var ci *model.ConflictInfo
	if conflictInfo != nil {
		ci = conflictInfo
	}
	decision := &model.Decision{
		DecisionId:     uuid.NewString(),
		FeatureKey:     req.FeatureKey,
		Value:          value,
		VariantId:      nil,
		ExperimentId:   nil,
		ExperimentName: nil,
		InExperiment:   false,
		Reason:         reason,
		ConflictInfo:   ci,
	}

	repoDecision := convert.DecisionToRepo(decision)
	if err := s.decisionsRepo.StoreDecision(ctx, req.SubjectId, req.FeatureKey, repoDecision); err != nil {
		return nil, err
	}

	return decision, nil
}
