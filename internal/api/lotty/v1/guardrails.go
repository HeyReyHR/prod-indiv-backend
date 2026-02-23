package v1

import (
	"context"
	"errors"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (a *api) GetGuardrailStatus(ctx context.Context, params lottyV1.GetGuardrailStatusParams) (lottyV1.GetGuardrailStatusRes, error) {
	status, err := a.guardrailsService.GetGuardrailStatus(ctx, params.ExperimentID.String())
	if err != nil {
		if errors.Is(err, model.ErrExperimentNotFound) {
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		}
		return nil, err
	}

	resp := &lottyV1.GuardrailStatus{
		ExperimentID:        lottyV1.NewOptString(status.ExperimentId),
		GuardrailExpression: lottyV1.NewOptString(status.DslExpression),
		Status:              lottyV1.NewOptGuardrailStatusStatus(lottyV1.GuardrailStatusStatus(status.Status)),
		ExperimentStatus:    lottyV1.NewOptNilString(string(status.ExperimentStatus)),
	}

	if status.LastCheckAt != nil {
		resp.LastCheckAt = lottyV1.NewOptDateTime(*status.LastCheckAt)
	}
	if status.NextCheckAt != nil {
		resp.NextCheckAt = lottyV1.NewOptDateTime(*status.NextCheckAt)
	}
	if status.BreachedAt != nil {
		resp.BreachedAt = lottyV1.NewOptNilDateTime(*status.BreachedAt)
	}
	if status.ActionTaken != nil {
		resp.ActionTaken = lottyV1.NewOptNilString(*status.ActionTaken)
	}

	checks := make([]lottyV1.GuardrailStatusChecksItem, 0, len(status.Checks))
	for _, c := range status.Checks {
		checks = append(checks, lottyV1.GuardrailStatusChecksItem{
			MetricKey:    lottyV1.NewOptString(c.MetricKey),
			CurrentValue: lottyV1.NewOptFloat64(c.CurrentValue),
			Status:       lottyV1.NewOptGuardrailStatusChecksItemStatus(lottyV1.GuardrailStatusChecksItemStatus(c.Status)),
		})
	}
	resp.Checks = checks

	return resp, nil
}

func (a *api) GetGuardrailBreaches(ctx context.Context, params lottyV1.GetGuardrailBreachesParams) (lottyV1.GetGuardrailBreachesRes, error) {
	hours := 168
	if params.Hours.IsSet() {
		hours = params.Hours.Value
	}

	history, err := a.guardrailsService.GetBreaches(ctx, utils.Opt(params.ExperimentID.IsSet(), params.ExperimentID.Value), hours)
	if err != nil {
		return nil, err
	}

	items := make([]lottyV1.BreachHistoryBreachesItem, 0, len(history.Breaches))
	for _, b := range history.Breaches {
		item := lottyV1.BreachHistoryBreachesItem{
			BreachID:            lottyV1.NewOptString(b.BreachId),
			ExperimentID:        lottyV1.NewOptString(b.ExperimentId),
			ExperimentName:      lottyV1.NewOptString(b.ExperimentName),
			DetectedAt:          lottyV1.NewOptDateTime(b.TriggeredAt),
			GuardrailExpression: lottyV1.NewOptString(b.DslExpression),
			BreachedCondition:   lottyV1.NewOptString(b.DslExpression),
			ActionTaken:         lottyV1.NewOptString(b.Action),
		}
		for _, v := range b.ActualValues {
			item.MetricValue = lottyV1.NewOptFloat64(v)
			break
		}
		items = append(items, item)
	}

	return &lottyV1.BreachHistory{
		TotalBreaches: lottyV1.NewOptInt(history.TotalBreaches),
		Breaches:      items,
	}, nil
}
