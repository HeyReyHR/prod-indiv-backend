package guardrails

import (
	"context"
	"errors"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) GetBreaches(ctx context.Context, experimentId *string, hours int) (*model.GuardrailBreachHistory, error) {
	breaches, err := s.repository.GetBreaches(ctx, experimentId, hours)
	if err != nil {
		return nil, err
	}

	expIdSet := make(map[string]struct{}, len(breaches))
	for _, b := range breaches {
		expIdSet[b.ExperimentId] = struct{}{}
	}

	expNames := make(map[string]string, len(expIdSet))
	for expId := range expIdSet {
		exp, err := s.experimentsRepository.GetExperiment(ctx, expId)
		if err != nil {
			if errors.Is(err, model.ErrExperimentNotFound) {
				expNames[expId] = ""
				continue
			}
			return nil, err
		}
		expNames[expId] = exp.Name
	}

	items := make([]*model.GuardrailBreachItem, 0, len(breaches))
	for _, b := range breaches {
		items = append(items, &model.GuardrailBreachItem{
			BreachId:       b.BreachId,
			ExperimentId:   b.ExperimentId,
			ExperimentName: expNames[b.ExperimentId],
			DslExpression:  b.DslExpression,
			ActualValues:   b.ActualValues,
			Action:         b.Action,
			TriggeredAt:    b.TriggeredAt,
		})
	}

	return &model.GuardrailBreachHistory{
		TotalBreaches: len(items),
		Breaches:      items,
	}, nil
}
