package decisions

import (
	"context"
	"encoding/json"
	"errors"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/platform/cache"
	redigo "github.com/gomodule/redigo/redis"
)

func (r *repository) GetDecisionAndActiveExperiments(ctx context.Context, subjectId, featureKey string) (*repoModel.Decision, []string, error) {
	decisionKey := buildDecisionKey(subjectId, featureKey)
	experimentsKey := buildUserExperimentsKey(subjectId)

	conn, err := r.cache.GetConn(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer conn.Close()

	if err := conn.Send("GET", decisionKey); err != nil {
		return nil, nil, err
	}
	if err := conn.Send("SMEMBERS", experimentsKey); err != nil {
		return nil, nil, err
	}
	if err := conn.Flush(); err != nil {
		return nil, nil, err
	}

	// GET decision
	var decision *repoModel.Decision
	decisionData, err := redigo.Bytes(conn.Receive())
	if err != nil && !errors.Is(err, redigo.ErrNil) {
		return nil, nil, err
	}
	if err == nil {
		var d repoModel.Decision
		if err := json.Unmarshal(decisionData, &d); err != nil {
			return nil, nil, err
		}
		decision = &d
	}

	// SMEMBERS experiments
	experiments, err := redigo.Strings(conn.Receive())
	if err != nil && !errors.Is(err, redigo.ErrNil) {
		return nil, nil, err
	}

	return decision, experiments, nil
}

func (r *repository) StoreDecisionResult(ctx context.Context, subjectId, featureKey, experimentId string, decision *repoModel.Decision, inExperiment bool) error {
	decisionKey := buildDecisionKey(subjectId, featureKey)
	data, err := json.Marshal(decision)
	if err != nil {
		return err
	}

	indexKey := buildFeatureIndexKey(featureKey)
	userKey := buildUserExperimentsKey(subjectId)

	return r.asyncCache.Pipeline(ctx, func(p cache.Pipeliner) error {
		if err := p.SetWithTTL(decisionKey, data, r.decisionTTL); err != nil {
			return err
		}
		if err := p.SAdd(indexKey, decisionKey); err != nil {
			return err
		}
		if err := p.Expire(indexKey, r.decisionTTL); err != nil {
			return err
		}
		if inExperiment {
			if err := p.SAdd(userKey, experimentId); err != nil {
				return err
			}
			if err := p.Expire(userKey, r.userExperimentsTTL); err != nil {
				return err
			}
		}
		return nil
	})
}
