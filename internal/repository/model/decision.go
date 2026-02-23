package model

type Decision struct {
	DecisionId     string        `json:"decision_id"`
	FeatureKey     string        `json:"feature_key"`
	Value          interface{}   `json:"value"`
	VariantId      *string       `json:"variant_id,omitempty"`
	ExperimentId   *string       `json:"experiment_id,omitempty"`
	ExperimentName *string       `json:"experiment_name,omitempty"`
	InExperiment   bool          `json:"in_experiment"`
	Reason         string        `json:"reason"`
	ConflictInfo   *ConflictInfo `json:"conflict_info,omitempty"`
}

type ConflictInfo struct {
	ConflictDomain      string `json:"conflict_domain"`
	WinningExperimentId string `json:"winning_experiment_id"`
}
