package guardrails

import (
	"context"
	"time"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) GetGuardrailStatus(ctx context.Context, experimentId string) (*model.GuardrailStatus, error) {
	exp, err := s.experimentsRepository.GetExperiment(ctx, experimentId)
	if err != nil {
		return nil, err
	}

	latestBreach, err := s.repository.GetLatestBreach(ctx, experimentId)
	if err != nil {
		return nil, err
	}

	status := &model.GuardrailStatus{
		ExperimentId:     experimentId,
		ExperimentStatus: exp.Status,
		Status:           "passing",
	}

	if len(exp.Guardrails) > 0 {
		status.DslExpression = exp.Guardrails[0].DslExpression
	}

	if latestBreach == nil {
		return status, nil
	}

	status.DslExpression = latestBreach.DslExpression
	triggeredAt := latestBreach.TriggeredAt
	status.LastCheckAt = &triggeredAt
	action := latestBreach.Action
	status.ActionTaken = &action

	if exp.Status == model.ExperimentStatusPaused {
		status.Status = "breached"
		status.BreachedAt = &triggeredAt
	}

	checks := make([]model.GuardrailCheck, 0, len(latestBreach.ActualValues))
	for metricKey, value := range latestBreach.ActualValues {
		checkStatus := "passing"
		if status.Status == "breached" {
			checkStatus = "breached"
		}
		checks = append(checks, model.GuardrailCheck{
			MetricKey:    metricKey,
			CurrentValue: value,
			Status:       checkStatus,
		})
	}
	status.Checks = checks

	nextCheck := triggeredAt.Add(s.interval)
	if nextCheck.Before(time.Now().UTC()) {
		nextCheck = time.Now().UTC().Add(s.interval)
	}
	status.NextCheckAt = &nextCheck

	return status, nil
}
