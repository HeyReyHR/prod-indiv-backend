package model

import "time"

type Experiment struct {
	Id                   string             `json:"id"`
	Version              int                `json:"version"`
	Name                 string             `json:"name"`
	Description          *string            `json:"description"`
	FeatureKey           string             `json:"feature_key"`
	Hypothesis           *string            `json:"hypothesis"`
	Status               ExperimentStatus   `json:"status"`
	AllocationPercentage int                `json:"allocation_percentage"`
	TargetingExpression  *string            `json:"targeting_expression"`
	ConflictDomain       *string            `json:"conflict_domain"`
	DurationDays         *int               `json:"duration_days"`
	EndDate              *time.Time         `json:"end_date"`
	Outcome              *ExperimentOutcome `json:"outcome"`
	WinningVariantId     *string            `json:"winning_variant_id"`
	Reasoning            *string            `json:"reasoning"`
	CreatedAt            time.Time          `json:"created_at"`
	CreatedBy            string             `json:"created_by"`
	UpdatedAt            time.Time          `json:"updated_at"`
}

type ExperimentStatusHistory struct {
	Id           string            `json:"id"`
	ExperimentId string            `json:"experiment_id"`
	FromStatus   *ExperimentStatus `json:"from_status"`
	ToStatus     ExperimentStatus  `json:"to_status"`
	ChangedBy    string            `json:"changed_by"`
	Reason       *string           `json:"reason"`
	ChangedAt    time.Time         `json:"changed_at"`
}

type ExperimentMetric struct {
	Id           string               `json:"id"`
	ExperimentId string               `json:"experiment_id"`
	MetricKey    string               `json:"metric_key"`
	Role         ExperimentMetricRole `json:"role"`
	CreatedAt    time.Time            `json:"created_at"`
}

type ExperimentGuardrail struct {
	Id              string    `json:"id"`
	ExperimentId    string    `json:"experiment_id"`
	InvolvedMetrics []string  `json:"involved_metrics"`
	DslExpression   string    `json:"dsl_expression"`
	WindowMinutes   int       `json:"window_minutes"`
	CreatedAt       time.Time `json:"created_at"`
}

type ExperimentVersion struct {
	Id           string                 `json:"id"`
	ExperimentId string                 `json:"experiment_id"`
	Version      int                    `json:"version"`
	Snapshot     map[string]interface{} `json:"snapshot"`
	CreatedBy    string                 `json:"created_by"`
	CreatedAt    time.Time              `json:"created_at"`
}

type ExperimentStatus string

const (
	ExperimentStatusDraft         ExperimentStatus = "draft"
	ExperimentStatusPendingReview ExperimentStatus = "pending_review"
	ExperimentStatusApproved      ExperimentStatus = "approved"
	ExperimentStatusActive        ExperimentStatus = "active"
	ExperimentStatusPaused        ExperimentStatus = "paused"
	ExperimentStatusStopped       ExperimentStatus = "stopped"
	ExperimentStatusConcluded     ExperimentStatus = "concluded"
	ExperimentStatusRejected      ExperimentStatus = "rejected"
	ExperimentStatusArchived      ExperimentStatus = "archived"
)

type ExperimentOutcome string

const (
	ExperimentOutcomeRollout  ExperimentOutcome = "rollout"
	ExperimentOutcomeRollback ExperimentOutcome = "rollback"
	ExperimentOutcomeNoEffect ExperimentOutcome = "no_effect"
)

type ExperimentMetricRole string

const (
	ExperimentMetricRolePrimary   ExperimentMetricRole = "primary"
	ExperimentMetricRoleSecondary ExperimentMetricRole = "secondary"
)

type Variant struct {
	Id           string      `json:"id"`
	ExperimentId string      `json:"experiment_id"`
	VariantId    string      `json:"variant_id"`
	Name         string      `json:"name"`
	Value        interface{} `json:"value"`
	Weight       int         `json:"weight"`
	IsControl    bool        `json:"is_control"`
	CreatedAt    time.Time   `json:"created_at"`
}

type ExperimentReview struct {
	Id                string       `json:"id"`
	ExperimentId      string       `json:"experiment_id"`
	ReviewerId        string       `json:"reviewer_id"`
	Status            ReviewStatus `json:"status"`
	ExperimentVersion int          `json:"experiment_version"`
	Comment           *string      `json:"comment"`
	ReviewedAt        time.Time    `json:"reviewed_at"`
}

type ReviewStatus string

const (
	ReviewStatusChangesRequested ReviewStatus = "changes_requested"
	ReviewStatusApproved         ReviewStatus = "approved"
	ReviewStatusRejected         ReviewStatus = "rejected"
)
