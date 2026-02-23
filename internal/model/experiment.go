package model

import "time"

type Experiment struct {
	Id                   string
	Version              int
	Name                 string
	Description          *string
	FeatureKey           string
	Hypothesis           *string
	Status               ExperimentStatus
	AllocationPercentage int
	TargetingExpression  *string
	ConflictDomain       *string
	DurationDays         *int
	EndDate              *time.Time
	Outcome              *ExperimentOutcome
	WinningVariantId     *string
	Reasoning            *string
	CreatedAt            time.Time
	CreatedBy            string
	UpdatedAt            time.Time

	Variants      []*ExperimentVariant
	Metrics       []*ExperimentMetric
	Guardrails    []*ExperimentGuardrail
	StatusHistory []*ExperimentStatusHistory
}

type ExperimentStatusHistory struct {
	Id           string
	ExperimentId string
	FromStatus   *ExperimentStatus
	ToStatus     ExperimentStatus
	ChangedBy    string
	Reason       *string
	ChangedAt    time.Time
}

type ExperimentMetric struct {
	Id           string
	ExperimentId string
	MetricKey    string
	Role         ExperimentMetricRole
	CreatedAt    time.Time
}

type ExperimentGuardrail struct {
	Id              string
	ExperimentId    string
	InvolvedMetrics []string
	DslExpression   string
	WindowMinutes   int
	CreatedAt       time.Time
}

type ExperimentVersion struct {
	Id           string
	ExperimentId string
	Version      int
	Snapshot     map[string]interface{}
	CreatedBy    string
	CreatedAt    time.Time
}

type ExperimentVariant struct {
	VariantId string
	Name      string
	Value     interface{}
	Weight    int
	IsControl bool
}

type ExperimentReview struct {
	Id                string
	ExperimentId      string
	ReviewerId        string
	Status            ReviewStatus
	ExperimentVersion int
	Comment           *string
	ReviewedAt        time.Time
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

type ReviewStatus string

const (
	ReviewStatusChangesRequested ReviewStatus = "changes_requested"
	ReviewStatusApproved         ReviewStatus = "approved"
	ReviewStatusRejected         ReviewStatus = "rejected"
)

type ReviewerStatus struct {
	ApproverId string
	Status     string
	Comment    *string
	ReviewedAt *time.Time
}

type ReviewHistoryItem struct {
	Action     string
	ApproverId string
	Comment    *string
	Timestamp  time.Time
}

type ApprovalStatusDetails struct {
	ExperimentId       string
	ExperimentVersion  int
	Status             ExperimentStatus
	ApprovalThreshold  int
	ApprovalsCount     int
	ApprovalsRemaining int
	Reviews            []*ExperimentReview
}
