package v1

import (
	"context"
	"errors"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/convert"
	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (a *api) CreateExperiment(ctx context.Context, req *lottyV1.CreateExperimentRequest) (lottyV1.CreateExperimentRes, error) {
	description := utils.Opt(req.Description.IsSet(), req.Description.Value)
	hypothesis := utils.Opt(req.Hypothesis.IsSet(), req.Hypothesis.Value)
	targetingExpression := utils.Opt(req.TargetingExpression.IsSet(), req.TargetingExpression.Value)
	conflictDomain := utils.Opt(req.ConflictDomain.IsSet(), req.ConflictDomain.Value)

	variants := convert.ApiToServiceVariants(req.Variants)

	claims := model.ClaimsFromContext(ctx)

	var metrics []*model.ExperimentMetric
	if len(req.Metrics) > 0 {
		metrics = convert.ApiToServiceMetrics(req.Metrics)
	}
	var guardrails []*model.ExperimentGuardrail
	if len(req.Guardrails) > 0 {
		guardrails = convert.ApiToServiceGuardrails(req.Guardrails) // TODO VALIDATE GUARDRAILS AND METRICS
	}
	experiment, err := a.experimentsService.CreateExperiment(
		ctx,
		req.Name,
		description,
		req.FeatureKey,
		hypothesis,
		variants,
		req.AllocationPercentage,
		targetingExpression,
		conflictDomain,
		claims.Id,
		req.DurationDays,
		metrics,
		guardrails,
	)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrWeightSumExceeded):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "variants",
						Error:   "weight_sum_exceeded",
						Message: "sum of variant weights must be <= 100",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNoControlVariant), errors.Is(err, model.ErrMultipleControlVariants):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "variants",
						Error:   "invalid_control_count",
						Message: "experiment must have exactly one control variant",
					},
				},
			}, nil
		case errors.Is(err, model.ErrDuplicateVariantId):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "variants",
						Error:   "duplicate_variant_id",
						Message: "variant ids must be unique",
					},
				},
			}, nil
		case errors.Is(err, model.ErrInvalidTargetingExpression):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "targeting_expression",
						Error:   "invalid_expression",
						Message: "invalid targeting expression",
					},
				},
			}, nil
		case errors.Is(err, model.ErrInvalidGuardrailExpression):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "guardrail_expression",
						Error:   "invalid_expression",
						Message: "invalid guardrail expression",
					},
				},
			}, nil
		case errors.Is(err, model.ErrMetricNotFound), errors.Is(err, model.ErrMetricArchived):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "metrics",
						Error:   "metric_not_found",
						Message: "metrics reference to metric key(s) that do(es) not exist",
					},
				},
			}, nil
		case errors.Is(err, model.ErrGuardrailMetricNotFound), errors.Is(err, model.ErrGuardrailArchived):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "guardrails.involved_metrics",
						Error:   "metric_not_found",
						Message: "guardrail references a metric key that does not exist",
					},
				},
			}, nil
		case errors.Is(err, model.ErrVariantTypeMismatch):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "variants",
						Error:   "type_mismatch",
						Message: "variant value type does not match feature flag value type",
					},
				},
			}, nil
		case errors.Is(err, model.ErrFeatureFlagNotFound):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "feature_key",
						Error:   "not_found",
						Message: "feature flag not found",
					},
				},
			}, nil
		}
		return nil, err
	}

	apiExperiment := convert.ServiceToApiExperiment(experiment)
	return &apiExperiment, nil
}

func (a *api) GetExperiment(ctx context.Context, params lottyV1.GetExperimentParams) (lottyV1.GetExperimentRes, error) {
	experiment, err := a.experimentsService.GetExperiment(ctx, params.ExperimentID.String())
	if err != nil {
		switch { //nolint:gocritic
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		}
		return nil, err
	}

	apiExperiment := convert.ServiceToApiExperiment(experiment)
	return &apiExperiment, nil
}

func (a *api) ListExperiments(ctx context.Context, params lottyV1.ListExperimentsParams) (lottyV1.ListExperimentsRes, error) {
	var status *model.ExperimentStatus
	if params.Status.IsSet() {
		s := model.ExperimentStatus(params.Status.Value)
		status = &s
	}

	featureKey := utils.Opt(params.FeatureKey.IsSet(), params.FeatureKey.Value)
	var createdBy *string
	if params.CreatedBy.IsSet() {
		s := params.CreatedBy.Value.String()
		createdBy = &s
	}
	experiments, total, err := a.experimentsService.GetExperiments(
		ctx,
		params.Page.Value,
		params.Limit.Value,
		status,
		featureKey,
		createdBy,
	)
	if err != nil {
		return nil, err
	}

	apiExperiments := make([]lottyV1.Experiment, 0, len(experiments))
	for _, exp := range experiments {
		apiExperiments = append(apiExperiments, convert.ServiceToApiExperiment(exp))
	}

	return &lottyV1.ExperimentList{
		Data:  apiExperiments,
		Page:  params.Page.Value,
		Limit: params.Limit.Value,
		Total: total,
	}, nil
}

func (a *api) UpdateExperiment(ctx context.Context, req *lottyV1.UpdateExperimentRequest, params lottyV1.UpdateExperimentParams) (lottyV1.UpdateExperimentRes, error) {
	name := utils.Opt(req.Name.IsSet(), req.Name.Value)
	description := utils.Opt(req.Description.IsSet(), req.Description.Value)
	featureKey := utils.Opt(req.FeatureKey.IsSet(), req.FeatureKey.Value)
	hypothesis := utils.Opt(req.Hypothesis.IsSet(), req.Hypothesis.Value)
	allocationPercentage := utils.Opt(req.AllocationPercentage.IsSet(), req.AllocationPercentage.Value)
	targetingExpression := utils.Opt(req.TargetingExpression.IsSet(), req.TargetingExpression.Value)
	conflictDomain := utils.Opt(req.ConflictDomain.IsSet(), req.ConflictDomain.Value)
	durationDays := utils.Opt(req.DurationDays.IsSet(), req.DurationDays.Value)

	var variants []*model.ExperimentVariant
	if len(req.Variants) > 0 {
		variants = convert.ApiToServiceVariants(req.Variants)
	}

	var metrics []*model.ExperimentMetric
	if len(req.Metrics) > 0 {
		metrics = convert.ApiToServiceMetrics(req.Metrics)
	}
	var guardrails []*model.ExperimentGuardrail
	if len(req.Guardrails) > 0 {
		guardrails = convert.ApiToServiceGuardrails(req.Guardrails)
	}

	experiment, err := a.experimentsService.UpdateExperiment(
		ctx,
		params.ExperimentID.String(),
		name,
		description,
		featureKey,
		hypothesis,
		variants,
		allocationPercentage,
		targetingExpression,
		conflictDomain,
		durationDays,
		metrics,
		guardrails,
	)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrWeightSumExceeded):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "variants",
						Error:   "weight_sum_exceeded",
						Message: "sum of variant weights must be <= 100",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNoControlVariant), errors.Is(err, model.ErrMultipleControlVariants):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "variants",
						Error:   "invalid_control_count",
						Message: "experiment must have exactly one control variant",
					},
				},
			}, nil
		case errors.Is(err, model.ErrDuplicateVariantId):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "variants",
						Error:   "duplicate_variant_id",
						Message: "variant ids must be unique",
					},
				},
			}, nil
		case errors.Is(err, model.ErrInvalidTargetingExpression):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "targeting_expression",
						Error:   "invalid_expression",
						Message: "invalid targeting expression",
					},
				},
			}, nil
		case errors.Is(err, model.ErrInvalidGuardrailExpression):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "guardrail_expression",
						Error:   "invalid_expression",
						Message: "invalid guardrail expression",
					},
				},
			}, nil
		case errors.Is(err, model.ErrGuardrailMetricNotFound):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "guardrails.involved_metrics",
						Error:   "metric_not_found",
						Message: "guardrail references a metric key that does not exist",
					},
				},
			}, nil
		case errors.Is(err, model.ErrVariantTypeMismatch):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "variants",
						Error:   "type_mismatch",
						Message: "variant value type does not match feature flag value type",
					},
				},
			}, nil
		case errors.Is(err, model.ErrFeatureFlagNotFound):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "feature_key",
						Error:   "not_found",
						Message: "feature flag not found",
					},
				},
			}, nil
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrExperimentNotDraft):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "status",
						Error:   "not_draft",
						Message: "only draft experiments can be updated",
					},
				},
			}, nil
		}
		return nil, err
	}

	apiExperiment := convert.ServiceToApiExperiment(experiment)
	return &apiExperiment, nil
}

func (a *api) SubmitExperiment(ctx context.Context, params lottyV1.SubmitExperimentParams) (lottyV1.SubmitExperimentRes, error) {
	claims := model.ClaimsFromContext(ctx)

	err := a.experimentsService.SubmitExperiment(ctx, params.ExperimentID.String(), claims.Id)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrExperimentNotDraft):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "status",
						Error:   "not_draft",
						Message: "only draft experiments can be submitted",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNotExperimentOwner):
			return &lottyV1.Forbidden{
				Error:   "forbidden",
				Message: "only experiment owner or admin can submit",
			}, nil
		case errors.Is(err, model.ErrNoApproverGroup):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "approver_group",
						Error:   "not_configured",
						Message: "no approver group configured for this experimenter",
					},
				},
			}, nil
		}
		return nil, err
	}

	return &lottyV1.SubmitExperimentOK{}, nil
}

func (a *api) ApproveExperiment(ctx context.Context, req *lottyV1.ApproveExperimentReq, params lottyV1.ApproveExperimentParams) (lottyV1.ApproveExperimentRes, error) {
	comment := utils.Opt(req.Comment.IsSet(), req.Comment.Value)
	claims := model.ClaimsFromContext(ctx)

	status, approvalsCount, threshold, err := a.experimentsService.ApproveExperiment(ctx, params.ExperimentID.String(), claims.Id, comment)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrExperimentNotPendingReview):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "status",
						Error:   "not_pending_review",
						Message: "only pending_review experiments can be approved",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNotInApproverGroup):
			return &lottyV1.Forbidden{
				Error:   "forbidden",
				Message: "not in approver group for this experiment",
			}, nil
		case errors.Is(err, model.ErrAlreadyApproved):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "approver_id",
						Error:   "already_approved",
						Message: "already approved this experiment",
					},
				},
			}, nil
		}
		return nil, err
	}

	apiStatus := lottyV1.ExperimentStatus(status)

	return &lottyV1.ApproveExperimentOK{
		Status:             lottyV1.NewOptExperimentStatus(apiStatus),
		ApprovalsCount:     lottyV1.NewOptInt(approvalsCount),
		ApprovalsRemaining: lottyV1.NewOptInt(threshold - approvalsCount),
	}, nil
}

func (a *api) RejectExperiment(ctx context.Context, req *lottyV1.RejectExperimentReq, params lottyV1.RejectExperimentParams) (lottyV1.RejectExperimentRes, error) {
	claims := model.ClaimsFromContext(ctx)
	err := a.experimentsService.RejectExperiment(ctx, params.ExperimentID.String(), claims.Id, req.Reason)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrExperimentNotPendingReview):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "status",
						Error:   "not_pending_review",
						Message: "only pending_review experiments can be rejected",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNotInApproverGroup):
			return &lottyV1.Forbidden{
				Error:   "forbidden",
				Message: "not in approver group for this experiment",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.RejectExperimentOK{}, nil
}

func (a *api) RequestChanges(ctx context.Context, req *lottyV1.RequestChangesReq, params lottyV1.RequestChangesParams) (lottyV1.RequestChangesRes, error) {
	claims := model.ClaimsFromContext(ctx)
	err := a.experimentsService.RequestChanges(ctx, params.ExperimentID.String(), claims.Id, req.Reason)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrExperimentNotPendingReview):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "status",
						Error:   "not_pending_review",
						Message: "only pending_review experiments can request changes",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNotInApproverGroup):
			return &lottyV1.Forbidden{
				Error:   "forbidden",
				Message: "not in approver group for this experiment",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.RequestChangesOK{}, nil
}

func (a *api) StartExperiment(ctx context.Context, params lottyV1.StartExperimentParams) (lottyV1.StartExperimentRes, error) {
	claims := model.ClaimsFromContext(ctx)

	err := a.experimentsService.StartExperiment(ctx, params.ExperimentID.String(), claims.Id)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrDurationDaysIsNotSet):
			return &lottyV1.ConflictError{
				Error:   "duration_days_is_not_set",
				Message: "cannot create end date without duration days",
			}, nil
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrExperimentNotApproved):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "status",
						Error:   "not_approved",
						Message: "only approved experiments can be started",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNotExperimentOwner):
			return &lottyV1.Forbidden{
				Error:   "forbidden",
				Message: "only experiment owner or admin can start",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.StartExperimentOK{}, nil
}

func (a *api) PauseExperiment(ctx context.Context, req lottyV1.OptPauseExperimentReq, params lottyV1.PauseExperimentParams) (lottyV1.PauseExperimentRes, error) {
	var reason *string
	if req.IsSet() {
		reason = utils.Opt(req.Value.Reason.IsSet(), req.Value.Reason.Value)
	}

	err := a.experimentsService.PauseExperiment(ctx, params.ExperimentID.String(), reason)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrExperimentNotActive):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "status",
						Error:   "not_active",
						Message: "only active experiments can be paused",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNotExperimentOwner):
			return &lottyV1.Forbidden{
				Error:   "forbidden",
				Message: "only experiment owner or admin can pause",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.PauseExperimentOK{}, nil
}

func (a *api) ResumeExperiment(ctx context.Context, req lottyV1.OptResumeExperimentReq, params lottyV1.ResumeExperimentParams) (lottyV1.ResumeExperimentRes, error) {
	var reason *string
	if req.IsSet() {
		reason = utils.Opt(req.Value.Reason.IsSet(), req.Value.Reason.Value)
	}

	err := a.experimentsService.ResumeExperiment(ctx, params.ExperimentID.String(), reason)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrExperimentNotPaused):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "status",
						Error:   "not_paused",
						Message: "only paused experiments can be resumed",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNotExperimentOwner):
			return &lottyV1.Forbidden{
				Error:   "forbidden",
				Message: "only experiment owner or admin can resume",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.ResumeExperimentOK{}, nil
}

func (a *api) StopExperiment(ctx context.Context, req *lottyV1.StopExperimentReq, params lottyV1.StopExperimentParams) (lottyV1.StopExperimentRes, error) {
	err := a.experimentsService.StopExperiment(ctx, params.ExperimentID.String(), req.Reason)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrExperimentNotActive):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "status",
						Error:   "not_active",
						Message: "only active experiments can be stopped",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNotExperimentOwner):
			return &lottyV1.Forbidden{
				Error:   "forbidden",
				Message: "only experiment owner or admin can stop",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.StopExperimentOK{}, nil
}

func (a *api) ConcludeExperiment(ctx context.Context, req *lottyV1.ConcludeExperimentRequest, params lottyV1.ConcludeExperimentParams) (lottyV1.ConcludeExperimentRes, error) {
	winningVariantId := utils.Opt(req.WinningVariantID.IsSet(), req.WinningVariantID.Value)
	claims := model.ClaimsFromContext(ctx)
	outcome := model.ExperimentOutcome(req.Outcome)

	err := a.experimentsService.ConcludeExperiment(
		ctx,
		params.ExperimentID.String(),
		claims.Id,
		outcome,
		winningVariantId,
		req.Reasoning,
	)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrExperimentNotStopped):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "status",
						Error:   "not_stopped",
						Message: "only stopped experiments can be concluded",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNotExperimentOwner):
			return &lottyV1.Forbidden{
				Error:   "forbidden",
				Message: "only experiment owner or admin can conclude",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.ConcludeExperimentOK{}, nil
}

func (a *api) ReopenExperiment(ctx context.Context, params lottyV1.ReopenExperimentParams) (lottyV1.ReopenExperimentRes, error) {
	claims := model.ClaimsFromContext(ctx)

	err := a.experimentsService.ReopenExperiment(ctx, params.ExperimentID.String(), claims.Id)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrExperimentNotRejected):
			return &lottyV1.ValidationError{
				Error: "validation_failed",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "status",
						Error:   "not_rejected",
						Message: "only rejected experiments can be reopened",
					},
				},
			}, nil
		case errors.Is(err, model.ErrNotExperimentOwner):
			return &lottyV1.Forbidden{
				Error:   "forbidden",
				Message: "only experiment owner or admin can reopen",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.ReopenExperimentOK{}, nil
}

func (a *api) GetApprovalStatus(ctx context.Context, params lottyV1.GetApprovalStatusParams) (lottyV1.GetApprovalStatusRes, error) {
	approvalStatus, err := a.experimentsService.GetApprovalStatus(ctx, params.ExperimentID.String())
	if err != nil {
		if errors.Is(err, model.ErrExperimentNotFound) {
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		}
		return nil, err
	}

	apiApprovalStatus := convert.ServiceToApiApprovalStatusDetails(approvalStatus)
	return &apiApprovalStatus, nil
}
