package decisions

import (
	"errors"

	"github.com/stretchr/testify/mock"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	celPkg "github.com/HeyReyHR/app/platform/dsl/cel"
	"github.com/HeyReyHR/app/platform/hash"
)

const (
	featureKey = "my_feature"
	subjectId  = "user-123"
	expId      = "exp-1"
	variantId  = "variant-control"
	expName    = "My Experiment"
)

func ptr[T any](v T) *T { return &v }

func baseFeature() *repoModel.FeatureFlag {
	return &repoModel.FeatureFlag{
		Id:           "ff-1",
		Key:          featureKey,
		DefaultValue: "off",
	}
}

func baseExperiment() *model.Experiment {
	return &model.Experiment{
		Id:                   expId,
		Name:                 expName,
		FeatureKey:           featureKey,
		AllocationPercentage: 100,
		Variants: []*model.ExperimentVariant{
			{VariantId: variantId, Name: "control", Value: "on", Weight: 100, IsControl: true},
		},
	}
}

// ─── B8-2: critical path ──────────────────────────────────────────────────────

// TestDecide_CacheHit verifies that a cached decision is returned immediately
// without hitting any downstream repository.
func (s *ServiceSuite) TestDecide_CacheHit() {
	cached := &repoModel.Decision{
		DecisionId:   "d-cached",
		FeatureKey:   featureKey,
		Value:        "off",
		InExperiment: false,
		Reason:       string(model.DecisionReasonNoActiveExperiment),
	}

	s.decisionsRepo.On("GetDecision", s.ctx, subjectId, featureKey).Return(cached, nil)

	decision, err := s.service.Decide(s.ctx, &model.DecisionRequest{
		FeatureKey: featureKey,
		SubjectId:  subjectId,
	})

	s.Require().NoError(err)
	s.Require().Equal("d-cached", decision.DecisionId)
	s.Require().False(decision.InExperiment)
}

// TestDecide_AssignedToExperiment is the contract test for the full decision
// critical path: cache miss → feature lookup → active experiment → fatigue check
// → targeting skipped → allocation passed → variant selected → decision stored.
func (s *ServiceSuite) TestDecide_AssignedToExperiment() {
	intervals := []hash.VariantInterval{{VariantId: variantId, Start: 0, End: 100}}
	weights := []hash.VariantWeight{{VariantId: variantId, Weight: 100}}

	s.decisionsRepo.On("GetDecision", s.ctx, subjectId, featureKey).
		Return(nil, model.ErrDecisionNotFound)
	s.featuresRepo.On("GetFeatureByKey", s.ctx, featureKey).
		Return(baseFeature(), nil)
	s.experimentsRepo.On("GetActiveExperimentIdByFeatureFlag", s.ctx, featureKey).
		Return(expId, nil)
	s.experimentsRepo.On("GetExperiment", s.ctx, expId).
		Return(baseExperiment(), nil)
	s.decisionsRepo.On("GetUserActiveExperiments", s.ctx, subjectId).
		Return([]string{}, nil)
	s.hasher.On("Hash", subjectId+expId).Return(42) // 42 < 100 → in allocation
	s.hasher.On("BuildVariantIntervals", weights).Return(intervals)
	s.hasher.On("HashWithSeed", subjectId, expId).Return(10)
	s.hasher.On("SelectVariant", 10, intervals).Return(variantId)
	s.decisionsRepo.On("StoreDecision", s.ctx, subjectId, featureKey, mock.Anything).
		Return(nil)
	s.decisionsRepo.On("AddUserActiveExperiment", s.ctx, subjectId, expId).
		Return(nil)

	decision, err := s.service.Decide(s.ctx, &model.DecisionRequest{
		FeatureKey: featureKey,
		SubjectId:  subjectId,
	})

	s.Require().NoError(err)
	s.Require().True(decision.InExperiment)
	s.Require().Equal(model.DecisionReasonAssignedToExperiment, decision.Reason)
	s.Require().Equal(variantId, *decision.VariantId)
	s.Require().Equal(expId, *decision.ExperimentId)
	s.Require().Equal("on", decision.Value)
}

// ─── B8-1: negative tests ─────────────────────────────────────────────────────

// TestDecide_Negatives covers all branches where Decide returns a default
// decision or propagates an error without assigning the subject to an experiment.
func (s *ServiceSuite) TestDecide_Negatives() {
	type setupFn func()

	tests := []struct {
		name       string
		setup      setupFn
		wantErr    error
		wantReason model.DecisionReason
		wantInExp  bool
	}{
		{
			name: "feature flag not found",
			setup: func() {
				s.decisionsRepo.On("GetDecision", s.ctx, subjectId, featureKey).
					Return(nil, model.ErrDecisionNotFound)
				s.featuresRepo.On("GetFeatureByKey", s.ctx, featureKey).
					Return(nil, model.ErrFeatureFlagNotFound)
			},
			wantErr: model.ErrFeatureFlagNotFound,
		},
		{
			name: "experiments repo unexpected error",
			setup: func() {
				dbErr := errors.New("connection refused")
				s.decisionsRepo.On("GetDecision", s.ctx, subjectId, featureKey).
					Return(nil, model.ErrDecisionNotFound)
				s.featuresRepo.On("GetFeatureByKey", s.ctx, featureKey).
					Return(baseFeature(), nil)
				s.experimentsRepo.On("GetActiveExperimentIdByFeatureFlag", s.ctx, featureKey).
					Return("", dbErr)
			},
			wantErr: errors.New("connection refused"),
		},
		{
			name: "no active experiment",
			setup: func() {
				s.decisionsRepo.On("GetDecision", s.ctx, subjectId, featureKey).
					Return(nil, model.ErrDecisionNotFound)
				s.featuresRepo.On("GetFeatureByKey", s.ctx, featureKey).
					Return(baseFeature(), nil)
				s.experimentsRepo.On("GetActiveExperimentIdByFeatureFlag", s.ctx, featureKey).
					Return("", model.ErrExperimentNotFound)
				s.decisionsRepo.On("StoreDecision", s.ctx, subjectId, featureKey, mock.Anything).
					Return(nil)
			},
			wantReason: model.DecisionReasonNoActiveExperiment,
		},
		{
			name: "fatigue protection cap exceeded",
			setup: func() {
				s.service.fatigueProtectionCap = 2
				s.decisionsRepo.On("GetDecision", s.ctx, subjectId, featureKey).
					Return(nil, model.ErrDecisionNotFound)
				s.featuresRepo.On("GetFeatureByKey", s.ctx, featureKey).
					Return(baseFeature(), nil)
				s.experimentsRepo.On("GetActiveExperimentIdByFeatureFlag", s.ctx, featureKey).
					Return(expId, nil)
				s.experimentsRepo.On("GetExperiment", s.ctx, expId).
					Return(baseExperiment(), nil)
				s.decisionsRepo.On("GetUserActiveExperiments", s.ctx, subjectId).
					Return([]string{"exp-a", "exp-b"}, nil)
				s.decisionsRepo.On("StoreDecision", s.ctx, subjectId, featureKey, mock.Anything).
					Return(nil)
			},
			wantReason: model.DecisionReasonCapExceeded,
		},
		{
			name: "targeting expression not matched",
			setup: func() {
				exp := baseExperiment()
				exp.TargetingExpression = ptr("country == 'US'")
				attrs := map[string]interface{}{"country": "DE"}

				s.decisionsRepo.On("GetDecision", s.ctx, subjectId, featureKey).
					Return(nil, model.ErrDecisionNotFound)
				s.featuresRepo.On("GetFeatureByKey", s.ctx, featureKey).
					Return(baseFeature(), nil)
				s.experimentsRepo.On("GetActiveExperimentIdByFeatureFlag", s.ctx, featureKey).
					Return(expId, nil)
				s.experimentsRepo.On("GetExperiment", s.ctx, expId).
					Return(exp, nil)
				s.decisionsRepo.On("GetUserActiveExperiments", s.ctx, subjectId).
					Return([]string{}, nil)
				s.dsl.On("Evaluate", s.ctx, celPkg.EnvType("targeting"), "country == 'US'", attrs).
					Return(false, nil)
				s.decisionsRepo.On("StoreDecision", s.ctx, subjectId, featureKey, mock.Anything).
					Return(nil)

				// override request for this sub-test via closure capture
			},
			wantReason: model.DecisionReasonTargetingNotMatched,
		},
		{
			name: "not in allocation sample",
			setup: func() {
				exp := baseExperiment()
				exp.AllocationPercentage = 10

				s.decisionsRepo.On("GetDecision", s.ctx, subjectId, featureKey).
					Return(nil, model.ErrDecisionNotFound)
				s.featuresRepo.On("GetFeatureByKey", s.ctx, featureKey).
					Return(baseFeature(), nil)
				s.experimentsRepo.On("GetActiveExperimentIdByFeatureFlag", s.ctx, featureKey).
					Return(expId, nil)
				s.experimentsRepo.On("GetExperiment", s.ctx, expId).
					Return(exp, nil)
				s.decisionsRepo.On("GetUserActiveExperiments", s.ctx, subjectId).
					Return([]string{}, nil)
				s.hasher.On("Hash", subjectId+expId).Return(50) // 50 >= 10 → not in sample
				s.decisionsRepo.On("StoreDecision", s.ctx, subjectId, featureKey, mock.Anything).
					Return(nil)
			},
			wantReason: model.DecisionReasonNotInAllocationSample,
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			// fresh mocks per sub-test
			s.SetupTest()
			tc.setup()

			attrs := map[string]interface{}{}
			if tc.name == "targeting expression not matched" {
				attrs = map[string]interface{}{"country": "DE"}
			}

			decision, err := s.service.Decide(s.ctx, &model.DecisionRequest{
				FeatureKey:        featureKey,
				SubjectId:         subjectId,
				SubjectAttributes: attrs,
			})

			if tc.wantErr != nil {
				s.Require().Error(err)
				s.Require().EqualError(err, tc.wantErr.Error())
				return
			}

			s.Require().NoError(err)
			s.Require().False(decision.InExperiment)
			s.Require().Equal(tc.wantReason, decision.Reason)
		})
	}
}
