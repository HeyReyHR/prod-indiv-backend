package convert

import (
	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func RepoToServiceExperiment(exp *repoModel.Experiment,
	variants []*repoModel.Variant,
	history []*repoModel.ExperimentStatusHistory,
	metrics []*repoModel.ExperimentMetric,
	guardrails []*repoModel.ExperimentGuardrail,
) *model.Experiment {
	if exp == nil {
		return nil
	}
	return &model.Experiment{
		Id:                   exp.Id,
		Version:              exp.Version,
		Name:                 exp.Name,
		Description:          exp.Description,
		FeatureKey:           exp.FeatureKey,
		Hypothesis:           exp.Hypothesis,
		Status:               model.ExperimentStatus(exp.Status),
		AllocationPercentage: exp.AllocationPercentage,
		TargetingExpression:  exp.TargetingExpression,
		ConflictDomain:       exp.ConflictDomain,
		DurationDays:         exp.DurationDays,
		EndDate:              exp.EndDate,
		Outcome:              outcomeFromRepo(exp.Outcome),
		WinningVariantId:     exp.WinningVariantId,
		Reasoning:            exp.Reasoning,
		CreatedAt:            exp.CreatedAt,
		CreatedBy:            exp.CreatedBy,
		UpdatedAt:            exp.UpdatedAt,

		Variants:      RepoToServiceVariants(variants),
		Metrics:       RepoToServiceExperimentMetrics(metrics),
		Guardrails:    RepoToServiceExperimentGuardrails(guardrails),
		StatusHistory: RepoToServiceStatusHistory(history),
	}
}

func RepoToServiceVariants(items []*repoModel.Variant) []*model.ExperimentVariant {
	if len(items) == 0 {
		return nil
	}

	out := make([]*model.ExperimentVariant, 0, len(items))
	for _, v := range items {
		if v == nil {
			continue
		}

		out = append(out, &model.ExperimentVariant{
			VariantId: v.VariantId,
			Name:      v.Name,
			Value:     v.Value,
			Weight:    v.Weight,
			IsControl: v.IsControl,
		})
	}

	return out
}

func RepoToServiceExperimentGuardrails(
	items []*repoModel.ExperimentGuardrail,
) []*model.ExperimentGuardrail {
	if len(items) == 0 {
		return nil
	}

	out := make([]*model.ExperimentGuardrail, 0, len(items))
	for _, g := range items {
		if g == nil {
			continue
		}

		out = append(out, &model.ExperimentGuardrail{
			Id:              g.Id,
			ExperimentId:    g.ExperimentId,
			InvolvedMetrics: g.InvolvedMetrics,
			DslExpression:   g.DslExpression,
			WindowMinutes:   g.WindowMinutes,
			CreatedAt:       g.CreatedAt,
		})
	}

	return out
}

func RepoToServiceExperimentMetrics(items []*repoModel.ExperimentMetric) []*model.ExperimentMetric {
	if len(items) == 0 {
		return nil
	}

	out := make([]*model.ExperimentMetric, 0, len(items))
	for _, m := range items {
		if m == nil {
			continue
		}

		out = append(out, &model.ExperimentMetric{
			Id:           m.Id,
			ExperimentId: m.ExperimentId,
			MetricKey:    m.MetricKey,
			Role:         model.ExperimentMetricRole(m.Role),
			CreatedAt:    m.CreatedAt,
		})
	}

	return out
}

func RepoToServiceStatusHistory(
	items []*repoModel.ExperimentStatusHistory,
) []*model.ExperimentStatusHistory {
	if len(items) == 0 {
		return nil
	}

	out := make([]*model.ExperimentStatusHistory, 0, len(items))
	for _, h := range items {
		if h == nil {
			continue
		}

		out = append(out, &model.ExperimentStatusHistory{
			Id:           h.Id,
			ExperimentId: h.ExperimentId,
			FromStatus:   statusFromRepo(h.FromStatus),
			ToStatus:     model.ExperimentStatus(h.ToStatus),
			ChangedBy:    h.ChangedBy,
			Reason:       h.Reason,
			ChangedAt:    h.ChangedAt,
		})
	}

	return out
}

func RepoToServiceExperimentReview(
	r *repoModel.ExperimentReview,
) *model.ExperimentReview {
	if r == nil {
		return nil
	}

	return &model.ExperimentReview{
		Id:                r.Id,
		ExperimentId:      r.ExperimentId,
		ReviewerId:        r.ReviewerId,
		Status:            model.ReviewStatus(r.Status),
		ExperimentVersion: r.ExperimentVersion,
		Comment:           r.Comment,
		ReviewedAt:        r.ReviewedAt,
	}
}

func ServiceToRepoExperiment(e *model.Experiment) *repoModel.Experiment {
	return &repoModel.Experiment{
		Id:                   e.Id,
		Version:              e.Version,
		Name:                 e.Name,
		Description:          e.Description,
		FeatureKey:           e.FeatureKey,
		Hypothesis:           e.Hypothesis,
		Status:               repoModel.ExperimentStatus(e.Status),
		AllocationPercentage: e.AllocationPercentage,
		TargetingExpression:  e.TargetingExpression,
		ConflictDomain:       e.ConflictDomain,
		DurationDays:         e.DurationDays,
		EndDate:              e.EndDate,
		Outcome:              outcomeToRepo(e.Outcome),
		WinningVariantId:     e.WinningVariantId,
		Reasoning:            e.Reasoning,
		CreatedAt:            e.CreatedAt,
		CreatedBy:            e.CreatedBy,
		UpdatedAt:            e.UpdatedAt,
	}
}

func ServiceToRepoVariants(experimentId string, variants []*model.ExperimentVariant) []*repoModel.Variant {
	if len(variants) == 0 {
		return nil
	}

	out := make([]*repoModel.Variant, 0, len(variants))
	for _, v := range variants {
		if v == nil {
			continue
		}
		out = append(out, &repoModel.Variant{
			ExperimentId: experimentId,
			VariantId:    v.VariantId,
			Name:         v.Name,
			Value:        v.Value,
			Weight:       v.Weight,
			IsControl:    v.IsControl,
		})
	}
	return out
}

func ServiceToRepoMetrics(experimentId string, metrics []*model.ExperimentMetric) []*repoModel.ExperimentMetric {
	if len(metrics) == 0 {
		return nil
	}

	out := make([]*repoModel.ExperimentMetric, 0, len(metrics))
	for _, m := range metrics {
		if m == nil {
			continue
		}
		out = append(out, &repoModel.ExperimentMetric{
			Id:           m.Id,
			ExperimentId: experimentId,
			MetricKey:    m.MetricKey,
			Role:         repoModel.ExperimentMetricRole(m.Role),
			CreatedAt:    m.CreatedAt,
		})
	}
	return out
}

func ServiceToRepoGuardrails(experimentId string, guardrails []*model.ExperimentGuardrail) []*repoModel.ExperimentGuardrail {
	if len(guardrails) == 0 {
		return nil
	}

	out := make([]*repoModel.ExperimentGuardrail, 0, len(guardrails))
	for _, g := range guardrails {
		if g == nil {
			continue
		}
		out = append(out, &repoModel.ExperimentGuardrail{
			Id:              g.Id,
			ExperimentId:    experimentId,
			InvolvedMetrics: g.InvolvedMetrics,
			DslExpression:   g.DslExpression,
			WindowMinutes:   g.WindowMinutes,
			CreatedAt:       g.CreatedAt,
		})
	}
	return out
}

func statusFromRepo(s *repoModel.ExperimentStatus) *model.ExperimentStatus {
	if s == nil {
		return nil
	}
	v := model.ExperimentStatus(*s)
	return &v
}

func outcomeFromRepo(o *repoModel.ExperimentOutcome) *model.ExperimentOutcome {
	if o == nil {
		return nil
	}
	v := model.ExperimentOutcome(*o)
	return &v
}

func outcomeToRepo(o *model.ExperimentOutcome) *repoModel.ExperimentOutcome {
	if o == nil {
		return nil
	}
	v := repoModel.ExperimentOutcome(*o)
	return &v
}
