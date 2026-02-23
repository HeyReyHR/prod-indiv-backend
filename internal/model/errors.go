package model

import (
	"errors"
	"fmt"
)

var (
	ErrUserAlreadyExists                = errors.New("user already exists")
	ErrUserNotFound                     = errors.New("user not found")
	ErrInvalidCredentials               = errors.New("invalid credentials")
	ErrMalformedToken                   = errors.New("token's malformed")
	ErrGenerateTokenFailed              = errors.New("generate token failed")
	ErrPasswordHashFailed               = errors.New("password hash failed")
	ErrInvalidThreshold                 = errors.New("threshold must be >= 1")
	ErrThresholdExceedsApprovers        = errors.New("threshold exceeds approvers")
	ErrInvalidPage                      = errors.New("page must be >=1")
	ErrInvalidLimit                     = errors.New("limit must be >=1")
	ErrFeatureFlagAlreadyExists         = errors.New("feature flag already exists")
	ErrFeatureFlagNotFound              = errors.New("feature flag not found")
	ErrExperimentNotFound               = errors.New("experiment not found")
	ErrExperimentNotDraft               = errors.New("only draft experiments can be updated")
	ErrExperimentNotPendingReview       = errors.New("only pending_review experiments can be approved/rejected")
	ErrExperimentNotApproved            = errors.New("only approved experiments can be started")
	ErrExperimentNotActive              = errors.New("only active experiments can be paused/stopped")
	ErrExperimentNotPaused              = errors.New("only paused experiments can be resumed")
	ErrExperimentNotStopped             = errors.New("only stopped experiments can be concluded")
	ErrExperimentNotRejected            = errors.New("only rejected experiments can be reopened")
	ErrAlreadyApproved                  = errors.New("already approved this experiment")
	ErrCannotApproveOwnExperiment       = errors.New("cannot approve own experiment")
	ErrNotExperimentOwner               = errors.New("only experiment owner or admin can perform this action")
	ErrNoApproverGroup                  = errors.New("no approver group configured for this experimenter")
	ErrNotInApproverGroup               = errors.New("not in approver group for this experiment")
	ErrApprovalThresholdNotReached      = errors.New("approval threshold not reached")
	ErrWeightSumExceeded                = errors.New("sum of variant weights must be <= 100")
	ErrNoControlVariant                 = errors.New("experiment must have exactly one control variant")
	ErrMultipleControlVariants          = errors.New("experiment must have exactly one control variant")
	ErrDuplicateVariantId               = errors.New("variant ids must be unique")
	ErrDurationDaysIsNotSet             = errors.New("duration days is not set")
	ErrInvalidTargetingExpression       = errors.New("invalid targeting expression")
	ErrInvalidGuardrailExpression       = errors.New("invalid guardrail expression")
	ErrOneActiveExperimentForFeatureKey = errors.New("only 1 active experiment for feature key")
	ErrVariantTypeMismatch              = errors.New("variant value type does not match feature flag value type")
	ErrDecisionNotFound                 = errors.New("decision not found in cache")
	ErrFatigueProtectionExceeded        = errors.New("user exceeded maximum concurrent experiments limit")
	ErrVariantNotFound                  = errors.New("selected variant not found")
	ErrEventAlreadyExists               = errors.New("event already exists")
	ErrEventNotFound                    = errors.New("event not found")
	ErrEventPropUnsupportedType         = errors.New("unsupported type for props")
	ErrExposureCantRequireExposure      = errors.New("exposure category cant require exposure")
	ErrMetricAlreadyExists              = errors.New("metric already exists")
	ErrMetricNotFound                   = errors.New("metric not found")
	ErrPropertyNotFound                 = errors.New("property not found")
	ErrIncompatiblePropAndMetricTypes   = errors.New("incompatible metric and prop types")
	ErrPropAndEventIdMismatch           = errors.New("property event_id != if of the event")
	ErrEventArchived                    = errors.New("event archived")
	ErrFlagArchived                     = errors.New("flag archived")
	ErrMetricArchived                   = errors.New("metric archived")
	ErrGuardrailArchived                = errors.New("guardrail metric archived")
	ErrSnakeCaseOnly                    = errors.New("snake case only")
	ErrNoPrimaryMetric                  = errors.New("experiment must have exactly one primary metric")
	ErrMultiplePrimaryMetrics           = errors.New("experiment must have exactly one primary metric")
	ErrGuardrailMetricNotFound          = errors.New("guardrail references a metric key that does not exist")
	ErrValueFieldPropertyDoesntMatch    = errors.New("value field does not match name in property with selected id")
	ErrReportUnavailable                = errors.New("report is only available for active, paused, stopped or concluded experiments")
)

type ApproverValidationError struct {
	MissingIds     []string
	InvalidRoleIds map[string]string
}

func (e *ApproverValidationError) Error() string {
	if len(e.MissingIds) > 0 {
		return fmt.Sprintf("users not found: %v", e.MissingIds)
	}
	if len(e.InvalidRoleIds) > 0 {
		return fmt.Sprintf("users have invalid roles: %v", e.InvalidRoleIds)
	}
	return "approver validation failed"
}

type OneActivePerFeatureError struct {
	AlreadyId string
}

func (e *OneActivePerFeatureError) Error() string {
	return fmt.Sprintf("Only 1 active/paused experiment per feature key: %s", e.AlreadyId)
}
