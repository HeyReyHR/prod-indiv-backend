package decisions

import (
	"context"
	"errors"
	"time"

	"github.com/HeyReyHR/app/internal/convert"
	"github.com/HeyReyHR/app/internal/metrics"
	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/platform/dsl/cel"
	"github.com/HeyReyHR/app/platform/hash"
	"github.com/HeyReyHR/app/platform/logger"
	"github.com/HeyReyHR/app/platform/tracing"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

//nolint:cyclop
func (s *service) Decide(ctx context.Context, req *model.DecisionRequest) (*model.Decision, error) {
	traceCtx, mainSpan := tracing.StartSpan(ctx, "ab.decide",
		trace.WithAttributes(
			attribute.String("user.id", req.SubjectId),
			attribute.String("feature.key", req.FeatureKey)))
	defer mainSpan.End()

	// step 1: check cache for existing decision
	stepCtx, stepSpan := tracing.StartSpan(traceCtx, "decide.check_cache")
	cachedDecision, subjectExperiments, err := s.decisionsRepo.GetDecisionAndActiveExperiments(stepCtx, req.SubjectId, req.FeatureKey)
	stepSpan.SetAttributes(attribute.Bool("cache.hit", cachedDecision != nil))
	stepSpan.End()
	if err != nil {
		if !errors.Is(err, model.ErrDecisionNotFound) {
			mainSpan.RecordError(err)
			return nil, err
		}
		metrics.CacheNoHitTotal.Add(ctx, 1)
	}

	if cachedDecision != nil {
		metrics.CacheHitTotal.Add(ctx, 1)
		mainSpan.SetAttributes(attribute.String("decision.source", "cache"))
		return convert.DecisionFromRepo(cachedDecision), nil
	}

	// step 2: get evaluation context
	stepCtx, stepSpan = tracing.StartSpan(traceCtx, "decide.fetch_config")
	evalCtx, err := s.decisionsRepo.GetEvaluationContext(ctx, req.FeatureKey)
	if err != nil {
		stepSpan.RecordError(err)
		stepSpan.End()
		return nil, err
	}
	if evalCtx.ExperimentId == nil {
		stepSpan.End()
		return s.createDefaultDecision(traceCtx, req, model.DecisionReasonNoActiveExperiment, evalCtx.FeatureDefaultValue, nil)
	}

	stepSpan.SetAttributes(attribute.String("experiment.id", *evalCtx.ExperimentId))
	stepSpan.End()

	// step 3: fatigue protection - check if user exceeded max concurrent experiments
	stepCtx, stepSpan = tracing.StartSpan(traceCtx, "decide.fatigue_protection")
	stepSpan.SetAttributes(attribute.Int("active_experiments.count", len(subjectExperiments)))
	stepSpan.End()
	if len(subjectExperiments) >= s.fatigueProtectionCap {
		return s.createDefaultDecision(traceCtx, req, model.DecisionReasonCapExceeded, evalCtx.FeatureDefaultValue, nil)
	}

	// step 4: conflict resolution via jump hash
	if evalCtx.ConflictDomain != nil && *evalCtx.ConflictDomain != "" {
		stepCtx, stepSpan = tracing.StartSpan(traceCtx, "decide.conflict_resolution")
		if len(evalCtx.ConflictDomainIds) > 1 {
			winnerIndex := s.hasher.JumpHash(*evalCtx.ConflictDomain+req.SubjectId, len(evalCtx.ConflictDomainIds))
			winnerId := evalCtx.ConflictDomainIds[winnerIndex]

			if winnerId != *evalCtx.ExperimentId {
				conflictInfo := &model.ConflictInfo{
					ConflictDomain:      *evalCtx.ConflictDomain,
					WinningExperimentId: winnerId,
				}
				return s.createDefaultDecision(traceCtx, req, model.DecisionReasonConflictLost, evalCtx.FeatureDefaultValue, conflictInfo)
			}
		}
		stepSpan.End()
	}

	// step 5: targeting - evaluate targeting expression
	if evalCtx.TargetingExpression != nil && *evalCtx.TargetingExpression != "" {
		stepCtx, stepSpan = tracing.StartSpan(traceCtx, "decide.targeting_evaluation")
		matched, err := s.dsl.Evaluate(stepCtx, cel.EnvType("targeting"), *evalCtx.TargetingExpression, req.SubjectAttributes)
		stepSpan.SetAttributes(attribute.Bool("targeting.matched", matched))
		stepSpan.End()

		if err != nil {
			return nil, err
		}

		if !matched {
			return s.createDefaultDecision(traceCtx, req, model.DecisionReasonTargetingNotMatched, evalCtx.FeatureDefaultValue, nil)
		}
	}

	// step 6: allocation - check if a user falls into allocation percentage
	stepCtx, stepSpan = tracing.StartSpan(traceCtx, "decide.selection_logic")
	allocationHash := s.hasher.Hash(req.SubjectId + *evalCtx.ExperimentId)
	if allocationHash >= *evalCtx.AllocationPercentage {
		stepSpan.End()
		return s.createDefaultDecision(traceCtx, req, model.DecisionReasonNotInAllocationSample, evalCtx.FeatureDefaultValue, nil)
	}

	// step 7: variant selection
	variantWeights := make([]hash.VariantWeight, 0, len(evalCtx.Variants))
	for _, v := range evalCtx.Variants {
		variantWeights = append(variantWeights, hash.VariantWeight{
			VariantId: v.VariantId,
			Weight:    v.Weight,
		})
	}

	intervals := s.hasher.BuildVariantIntervals(variantWeights)
	variantHash := s.hasher.HashWithSeed(req.SubjectId, *evalCtx.ExperimentId)
	selectedVariantId := s.hasher.SelectVariant(variantHash, intervals)

	stepSpan.SetAttributes(attribute.String("variant.id", selectedVariantId))
	stepSpan.End()

	// find the selected variant
	var selectedVariant *model.ExperimentVariant
	for _, v := range evalCtx.Variants {
		if v.VariantId == selectedVariantId {
			selectedVariant = &model.ExperimentVariant{
				VariantId: v.VariantId,
				Name:      v.Name,
				Value:     v.Value,
				Weight:    v.Weight,
				IsControl: v.IsControl,
			}
			break
		}
	}

	if selectedVariant == nil {
		return nil, model.ErrVariantNotFound
	}

	// step 9: create and store decision async
	_, stepSpan = tracing.StartSpan(traceCtx, "decide.store_results")
	defer stepSpan.End()
	decision := &model.Decision{
		DecisionId:     uuid.NewString(),
		FeatureKey:     req.FeatureKey,
		Value:          selectedVariant.Value,
		VariantId:      &selectedVariant.VariantId,
		ExperimentId:   evalCtx.ExperimentId,
		ExperimentName: evalCtx.ExperimentName,
		InExperiment:   true,
		Reason:         model.DecisionReasonAssignedToExperiment,
		ConflictInfo:   nil,
	}
	mainSpan.SetAttributes(attribute.String("selected.variant", selectedVariantId))
	// store in cache
	go func() {
		repoDecision := convert.DecisionToRepo(decision)
		storeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		// stores both active experiments and decision result
		if err := s.decisionsRepo.StoreDecisionResult(storeCtx, req.SubjectId, req.FeatureKey, *evalCtx.ExperimentId, repoDecision, true); err != nil {
			logger.Error(storeCtx, "failed to store decision", zap.Error(err))
		}

	}()

	return decision, nil
}

func (s *service) createDefaultDecision(ctx context.Context, req *model.DecisionRequest, reason model.DecisionReason, defaultValue interface{}, conflictInfo *model.ConflictInfo) (*model.Decision, error) {
	_, stepSpan := tracing.StartSpan(ctx, "decide.store_results")
	defer stepSpan.End()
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
	go func() {
		repoDecision := convert.DecisionToRepo(decision)
		storeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.decisionsRepo.StoreDecision(storeCtx, req.SubjectId, req.FeatureKey, repoDecision); err != nil {
			logger.Error(storeCtx, "failed to store decision", zap.Error(err))
		}
	}()

	return decision, nil
}
