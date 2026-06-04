package model

import (
	"encoding/json"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

type DecisionRequest struct {
	FeatureKey        string
	SubjectId         string
	SubjectAttributes map[string]interface{}
}

type Decision struct {
	DecisionId     string
	FeatureKey     string
	Value          interface{}
	VariantId      *string
	ExperimentId   *string
	ExperimentName *string
	InExperiment   bool
	Reason         DecisionReason
	ConflictInfo   *ConflictInfo
}

type ConflictInfo struct {
	ConflictDomain      string
	WinningExperimentId string
}

type DecisionReason string

const (
	DecisionReasonAssignedToExperiment  DecisionReason = "assigned_to_experiment"
	DecisionReasonNoActiveExperiment    DecisionReason = "no_active_experiment"
	DecisionReasonTargetingNotMatched   DecisionReason = "targeting_not_matched"
	DecisionReasonNotInAllocationSample DecisionReason = "not_in_allocation_sample"
	DecisionReasonConflictLost          DecisionReason = "conflict_lost"
	DecisionReasonCapExceeded           DecisionReason = "maximum_experiments_per_user_reached"
)

type EvaluationContext struct {
	FeatureKey             string
	FeatureDefaultValue    json.RawMessage
	ExperimentId           *string
	ExperimentName         *string
	AllocationPercentage   *int
	TargetingExpression    *string
	ConflictDomain         *string
	Variants               []*repoModel.Variant
	ActiveExperimentsCount int
	ConflictDomainIds      []string
}
