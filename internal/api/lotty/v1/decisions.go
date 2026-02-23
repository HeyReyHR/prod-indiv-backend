package v1

import (
	"context"
	"encoding/json"

	"github.com/go-faster/errors"
	"golang.org/x/sync/errgroup"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/convert"
	"github.com/HeyReyHR/app/internal/model"
)

func (a *api) Decide(ctx context.Context, req *lottyV1.DecideRequest) (lottyV1.DecideRes, error) {
	decisionReq, err := convert.ApiToServiceDecisionRequest(req)
	if err != nil {
		if errors.Is(err, model.ErrFeatureFlagNotFound) {
			return &lottyV1.NotFoundError{
				Error:   "feature_flag_not_found",
				Message: "Cant extract default value for decide without feature flag",
			}, nil
		}
		return nil, err
	}

	decision, err := a.decisionsService.Decide(ctx, decisionReq)
	if err != nil {
		return nil, err
	}

	return convert.ServiceToApiDecision(decision), nil
}

func (a *api) DecideBulk(ctx context.Context, req *lottyV1.BulkDecideRequest) (lottyV1.DecideBulkRes, error) {
	subjectAttributes := make(map[string]interface{})
	if req.SubjectAttributes.Set {
		for key, rawValue := range req.SubjectAttributes.Value {
			var value interface{}
			if err := json.Unmarshal(rawValue, &value); err != nil {
				return nil, err
			}
			subjectAttributes[key] = value
		}
	}

	results := make([]*model.Decision, len(req.FeatureKeys))

	g, gCtx := errgroup.WithContext(ctx)
	for i, featureKey := range req.FeatureKeys {
		i, featureKey := i, featureKey
		g.Go(func() error {
			decision, err := a.decisionsService.Decide(gCtx, &model.DecisionRequest{
				FeatureKey:        featureKey,
				SubjectId:         req.SubjectID,
				SubjectAttributes: subjectAttributes,
			})
			if err != nil {
				if errors.Is(err, model.ErrFeatureFlagNotFound) {
					return nil
				}
				return err
			}
			results[i] = decision
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	decisions := make([]lottyV1.DecisionResponse, 0, len(results))
	for _, d := range results {
		if d != nil {
			decisions = append(decisions, *convert.ServiceToApiDecision(d))
		}
	}

	return &lottyV1.BulkDecisionResponse{
		SubjectID: req.SubjectID,
		Decisions: decisions,
	}, nil
}
