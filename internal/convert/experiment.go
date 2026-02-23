package convert

import (
	"time"

	"github.com/google/uuid"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/model"
)

func ApiToServiceVariants(apiVariants []lottyV1.Variant) []*model.ExperimentVariant {
	variants := make([]*model.ExperimentVariant, 0, len(apiVariants))
	for _, v := range apiVariants {
		var value interface{}
		switch v.Value.Type {
		case lottyV1.StringVariantValue:
			value = v.Value.String
		case lottyV1.Float64VariantValue:
			value = v.Value.Float64
		case lottyV1.BoolVariantValue:
			value = v.Value.Bool
		case lottyV1.VariantValue3VariantValue:
			value = v.Value.VariantValue3
		}

		variants = append(variants, &model.ExperimentVariant{
			VariantId: v.ID,
			Name:      v.Name,
			Value:     value,
			Weight:    v.Weight,
			IsControl: v.IsControl,
		})
	}
	return variants
}

func ApiToServiceMetrics(apiMetrics []lottyV1.ExperimentMetric) []*model.ExperimentMetric {
	metrics := make([]*model.ExperimentMetric, 0, len(apiMetrics))
	for _, m := range apiMetrics {
		metrics = append(metrics, &model.ExperimentMetric{
			MetricKey: m.MetricKey,
			Role:      model.ExperimentMetricRole(m.Role),
		})
	}
	return metrics
}

func ApiToServiceGuardrails(apiGuardrails []lottyV1.ExperimentGuardrail) []*model.ExperimentGuardrail {
	guardrails := make([]*model.ExperimentGuardrail, 0, len(apiGuardrails))
	for _, g := range apiGuardrails {
		guardrails = append(guardrails, &model.ExperimentGuardrail{
			InvolvedMetrics: g.InvolvedMetrics,
			DslExpression:   g.DslExpression,
			WindowMinutes:   g.WindowMinutes,
		})
	}
	return guardrails
}

func ApiToServiceExperiment(apiExp lottyV1.Experiment) *model.Experiment {
	var outcome *model.ExperimentOutcome
	if o, ok := apiExp.Outcome.Get(); ok {
		v := model.ExperimentOutcome(o)
		outcome = &v
	}

	var endDate *time.Time
	if d, ok := apiExp.EndDate.Get(); ok {
		endDate = &d
	}

	var description *string
	if v, ok := apiExp.Description.Get(); ok {
		description = &v
	}

	var hypothesis *string
	if v, ok := apiExp.Hypothesis.Get(); ok {
		hypothesis = &v
	}

	var targetingExpression *string
	if v, ok := apiExp.TargetingExpression.Get(); ok {
		targetingExpression = &v
	}

	var conflictDomain *string
	if v, ok := apiExp.ConflictDomain.Get(); ok {
		conflictDomain = &v
	}

	var durationDays *int
	if v, ok := apiExp.DurationDays.Get(); ok {
		durationDays = &v
	}

	var winningVariantId *string
	if v, ok := apiExp.WinningVariantID.Get(); ok {
		winningVariantId = &v
	}

	var reasoning *string
	if v, ok := apiExp.Reasoning.Get(); ok {
		reasoning = &v
	}

	return &model.Experiment{
		Id:                   apiExp.GetID().String(),
		Version:              apiExp.Version,
		Name:                 apiExp.Name,
		Description:          description,
		FeatureKey:           apiExp.FeatureKey,
		Hypothesis:           hypothesis,
		Status:               model.ExperimentStatus(apiExp.Status),
		AllocationPercentage: apiExp.AllocationPercentage,
		TargetingExpression:  targetingExpression,
		ConflictDomain:       conflictDomain,
		DurationDays:         durationDays,
		EndDate:              endDate,

		Outcome:          outcome,
		WinningVariantId: winningVariantId,
		Reasoning:        reasoning,
		CreatedAt:        apiExp.CreatedAt,
		CreatedBy:        apiExp.CreatedBy.String(),
		UpdatedAt:        apiExp.UpdatedAt.Value,

		Variants:      ApiToServiceVariants(apiExp.Variants),
		Metrics:       ApiToServiceMetrics(apiExp.Metrics),
		Guardrails:    ApiToServiceGuardrails(apiExp.Guardrails),
		StatusHistory: ApiToServiceHistory(apiExp.StatusHistory),
	}
}

func ApiToServiceHistory(apiHistory []lottyV1.ExperimentStatusHistory) []*model.ExperimentStatusHistory {
	history := make([]*model.ExperimentStatusHistory, 0, len(apiHistory))
	for _, h := range apiHistory {
		var fromStatus *model.ExperimentStatus
		if s, ok := h.FromStatus.Get(); ok {
			v := model.ExperimentStatus(s)
			fromStatus = &v
		}

		var reason *string
		if r, ok := h.Reason.Get(); ok {
			reason = &r
		}

		history = append(history, &model.ExperimentStatusHistory{
			Id:         h.GetID().Value.String(),
			FromStatus: fromStatus,
			ToStatus:   model.ExperimentStatus(h.ToStatus.Value),
			ChangedBy:  h.ChangedBy.Value.String(),
			Reason:     reason,
			ChangedAt:  h.ChangedAt.Value,
		})
	}
	return history
}

func ServiceToApiMetrics(serviceMetrics []*model.ExperimentMetric) []lottyV1.ExperimentMetric {
	apiMetrics := make([]lottyV1.ExperimentMetric, 0, len(serviceMetrics))
	for _, m := range serviceMetrics {
		metric := lottyV1.ExperimentMetric{
			MetricKey: m.MetricKey,
			Role:      lottyV1.ExperimentMetricRole(m.Role),
			CreatedAt: optDateTime(m.CreatedAt),
		}
		if id, err := uuid.Parse(m.Id); err == nil {
			metric.ID = lottyV1.NewOptUUID(id)
		}
		apiMetrics = append(apiMetrics, metric)
	}
	return apiMetrics
}

func ServiceToApiGuardrails(serviceGuardrails []*model.ExperimentGuardrail) []lottyV1.ExperimentGuardrail {
	apiGuardrails := make([]lottyV1.ExperimentGuardrail, 0, len(serviceGuardrails))
	for _, g := range serviceGuardrails {
		guardrail := lottyV1.ExperimentGuardrail{
			InvolvedMetrics: g.InvolvedMetrics,
			DslExpression:   g.DslExpression,
			WindowMinutes:   g.WindowMinutes,
			CreatedAt:       optDateTime(g.CreatedAt),
		}
		if id, err := uuid.Parse(g.Id); err == nil {
			guardrail.ID = lottyV1.NewOptUUID(id)
		}
		apiGuardrails = append(apiGuardrails, guardrail)
	}
	return apiGuardrails
}

func ServiceToApiHistory(history []*model.ExperimentStatusHistory) []lottyV1.ExperimentStatusHistory {
	apiHistory := make([]lottyV1.ExperimentStatusHistory, 0, len(history))
	for _, h := range history {
		var fromStatus lottyV1.OptExperimentStatus
		if h.FromStatus != nil {
			fromStatus = lottyV1.NewOptExperimentStatus(lottyV1.ExperimentStatus(*h.FromStatus))
		}
		apiHistory = append(apiHistory, lottyV1.ExperimentStatusHistory{
			ID:         lottyV1.NewOptUUID(uuid.MustParse(h.Id)),
			FromStatus: fromStatus,
			ToStatus:   lottyV1.NewOptExperimentStatus(lottyV1.ExperimentStatus(h.ToStatus)),
			ChangedBy:  lottyV1.NewOptUUID(uuid.MustParse(h.ChangedBy)),
			Reason:     lottyV1.NewOptNilString(ptrToVal(h.Reason)),
			ChangedAt:  lottyV1.NewOptDateTime(h.ChangedAt),
		})
	}
	return apiHistory
}

func ServiceToApiVariants(serviceVariants []*model.ExperimentVariant) []lottyV1.Variant {
	variants := make([]lottyV1.Variant, 0, len(serviceVariants))
	for _, v := range serviceVariants {
		variantValue := lottyV1.VariantValue{}
		switch val := v.Value.(type) {
		case string:
			variantValue.Type = lottyV1.StringVariantValue
			variantValue.String = val
		case float64:
			variantValue.Type = lottyV1.Float64VariantValue
			variantValue.Float64 = val
		case bool:
			variantValue.Type = lottyV1.BoolVariantValue
			variantValue.Bool = val
		default:
			variantValue.Type = lottyV1.VariantValue3VariantValue
			variantValue.VariantValue3 = lottyV1.VariantValue3{}
		}

		variants = append(variants, lottyV1.Variant{
			ID:        v.VariantId,
			Name:      v.Name,
			Value:     variantValue,
			Weight:    v.Weight,
			IsControl: v.IsControl,
		})
	}
	return variants
}

func ServiceToApiExperiment(exp *model.Experiment) lottyV1.Experiment {
	createdByUUID, _ := uuid.Parse(exp.CreatedBy) //nolint:gosec
	expId, _ := uuid.Parse(exp.Id)                //nolint:gosec

	var outcome lottyV1.OptExperimentOutcome
	if exp.Outcome != nil {
		outcome = lottyV1.NewOptExperimentOutcome(lottyV1.ExperimentOutcome(*exp.Outcome))
	}

	return lottyV1.Experiment{
		ID:                   expId,
		Version:              exp.Version,
		Name:                 exp.Name,
		Description:          lottyV1.NewOptNilString(ptrToVal(exp.Description)),
		Status:               lottyV1.ExperimentStatus(exp.Status),
		FeatureKey:           exp.FeatureKey,
		Hypothesis:           lottyV1.NewOptNilString(ptrToVal(exp.Hypothesis)),
		Variants:             ServiceToApiVariants(exp.Variants),
		AllocationPercentage: exp.AllocationPercentage,
		TargetingExpression:  lottyV1.NewOptNilString(ptrToVal(exp.TargetingExpression)),
		ConflictDomain:       lottyV1.NewOptNilString(ptrToVal(exp.ConflictDomain)),
		DurationDays:         lottyV1.NewOptNilInt(ptrToVal(exp.DurationDays)),
		EndDate:              optNilDateTime(exp.EndDate),
		Outcome:              outcome,
		WinningVariantID:     lottyV1.NewOptNilString(ptrToVal(exp.WinningVariantId)),
		Reasoning:            lottyV1.NewOptNilString(ptrToVal(exp.Reasoning)),
		CreatedAt:            exp.CreatedAt,
		CreatedBy:            createdByUUID,
		UpdatedAt:            lottyV1.NewOptDateTime(exp.UpdatedAt),
		Metrics:              ServiceToApiMetrics(exp.Metrics),
		Guardrails:           ServiceToApiGuardrails(exp.Guardrails),
		StatusHistory:        ServiceToApiHistory(exp.StatusHistory),
	}
}

func optDateTime(t time.Time) lottyV1.OptDateTime {
	if t.IsZero() {
		return lottyV1.OptDateTime{}
	}
	return lottyV1.NewOptDateTime(t)
}

func optNilDateTime(t *time.Time) lottyV1.OptNilDateTime {
	if t == nil {
		return lottyV1.OptNilDateTime{Set: true, Null: true}
	}
	return lottyV1.OptNilDateTime{Value: *t, Set: true, Null: false}
}

func ptrToVal[T any](s *T) T {
	if s == nil {
		var zero T
		return zero
	}
	return *s
}

func ServiceToApiApprovalStatusDetails(approvalStatus *model.ApprovalStatusDetails) lottyV1.ApprovalStatusDetails {
	reviews := make([]lottyV1.ExperimentReview, 0, len(approvalStatus.Reviews))
	for _, r := range approvalStatus.Reviews {
		reviews = append(reviews, lottyV1.ExperimentReview{
			ID:                lottyV1.NewOptUUID(uuid.MustParse(r.Id)),
			ReviewerID:        lottyV1.NewOptUUID(uuid.MustParse(r.ReviewerId)),
			Status:            lottyV1.NewOptReviewStatus(lottyV1.ReviewStatus(r.Status)),
			ExperimentVersion: lottyV1.NewOptInt(r.ExperimentVersion),
			Comment:           lottyV1.NewOptNilString(ptrToVal(r.Comment)),
			ReviewedAt:        lottyV1.NewOptDateTime(r.ReviewedAt),
		})
	}

	return lottyV1.ApprovalStatusDetails{
		ExperimentID:       lottyV1.NewOptUUID(uuid.MustParse(approvalStatus.ExperimentId)),
		ExperimentVersion:  lottyV1.NewOptInt(approvalStatus.ExperimentVersion),
		Status:             lottyV1.NewOptExperimentStatus(lottyV1.ExperimentStatus(approvalStatus.Status)),
		ApprovalThreshold:  lottyV1.NewOptInt(approvalStatus.ApprovalThreshold),
		ApprovalsCount:     lottyV1.NewOptInt(approvalStatus.ApprovalsCount),
		ApprovalsRemaining: lottyV1.NewOptInt(approvalStatus.ApprovalsRemaining),
		Reviews:            reviews,
	}
}
