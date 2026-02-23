package guardrails

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/platform/logger"
)

func (s *service) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			logger.Info(ctx, "starting guardrail check")
			if err := s.Guardrail(ctx); err != nil {
				logger.Error(ctx, "guardrail check failed", zap.Error(err))
			}
		}
	}
}

func (s *service) Guardrail(ctx context.Context) error {
	experimentIds, guardrails, err := s.experimentsRepository.GetActiveGuardrails(ctx)
	if err != nil {
		return err
	}

	guardrailsByExp := make(map[string][]*serviceModel.ExperimentGuardrail)
	for _, g := range guardrails {
		guardrailsByExp[g.ExperimentId] = append(guardrailsByExp[g.ExperimentId], g)
	}

	for _, experimentId := range experimentIds {
		for _, guardrail := range guardrailsByExp[experimentId] {
			if err := s.evaluateGuardrail(ctx, experimentId, guardrail); err != nil {
				logger.Error(ctx, "guardrail evaluation failed",
					zap.String("experiment_id", experimentId),
					zap.String("guardrail_id", guardrail.Id),
					zap.Error(err),
				)
			}
		}
	}

	return nil
}

func (s *service) evaluateGuardrail(ctx context.Context, experimentId string, guardrail *serviceModel.ExperimentGuardrail) error {
	metrics, err := s.metricsRepository.GetByKeys(ctx, guardrail.InvolvedMetrics)
	if err != nil {
		return err
	}

	actualValues := make(map[string]float64)
	for _, metric := range metrics {
		value, sampleSize, err := s.repository.GetMetricValue(
			ctx,
			experimentId,
			metric.EventName,
			metric.ValueField,
			repoModel.MetricType(metric.MetricType),
			guardrail.WindowMinutes,
		)
		if err != nil {
			return err
		}
		if int(sampleSize) < s.minEventAmount { //nolint:gosec
			continue
		}
		actualValues[metric.Key] = value
	}

	if len(actualValues) == 0 {
		return nil
	}

	metricsVars := make(map[string]interface{}, len(actualValues))
	for k, v := range actualValues {
		metricsVars[k] = v
	}

	triggered, err := s.dsl.Evaluate(ctx, "guardrail", guardrail.DslExpression, map[string]interface{}{
		"metrics": metricsVars,
	})
	if err != nil {
		return err
	}

	if !triggered {
		return nil
	}

	exp, err := s.experimentsRepository.GetExperiment(ctx, experimentId)
	if err != nil {
		return err
	}

	reason := "guardrail breach"
	if err := s.experimentsRepository.UpdateStatus(
		ctx,
		experimentId,
		s.systemUserId,
		repoModel.ExperimentStatusActive,
		repoModel.ExperimentStatusPaused,
		&reason,
	); err != nil {
		return err
	}

	if err := s.decisionsRepository.InvalidateFeatureDecisions(ctx, exp.FeatureKey); err != nil {
		return err
	}

	now := time.Now().UTC()
	if err := s.repository.InsertBreach(ctx, &repoModel.GuardrailBreach{
		BreachId:        uuid.New().String(),
		ExperimentId:    experimentId,
		GuardrailId:     guardrail.Id,
		DslExpression:   guardrail.DslExpression,
		InvolvedMetrics: guardrail.InvolvedMetrics,
		WindowMinutes:   guardrail.WindowMinutes,
		Action:          "pause",
		ActualValues:    actualValues,
		TriggeredAt:     now,
		ReceivedAt:      now,
	}); err != nil {
		return err
	}

	logger.Info(ctx, "guardrail breach: experiment paused",
		zap.String("experiment_id", experimentId),
		zap.String("guardrail_id", guardrail.Id),
		zap.Any("actual_values", actualValues),
	)

	return nil
}
