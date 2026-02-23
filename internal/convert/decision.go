package convert

import (
	"encoding/json"
	"fmt"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func DecisionFromRepo(d *repoModel.Decision) *model.Decision {
	if d == nil {
		return nil
	}

	var conflictInfo *model.ConflictInfo
	if d.ConflictInfo != nil {
		conflictInfo = &model.ConflictInfo{
			ConflictDomain:      d.ConflictInfo.ConflictDomain,
			WinningExperimentId: d.ConflictInfo.WinningExperimentId,
		}
	}

	return &model.Decision{
		DecisionId:     d.DecisionId,
		FeatureKey:     d.FeatureKey,
		Value:          d.Value,
		VariantId:      d.VariantId,
		ExperimentId:   d.ExperimentId,
		ExperimentName: d.ExperimentName,
		InExperiment:   d.InExperiment,
		Reason:         model.DecisionReason(d.Reason),
		ConflictInfo:   conflictInfo,
	}
}

func DecisionToRepo(d *model.Decision) *repoModel.Decision {
	if d == nil {
		return nil
	}

	var conflictInfo *repoModel.ConflictInfo
	if d.ConflictInfo != nil {
		conflictInfo = &repoModel.ConflictInfo{
			ConflictDomain:      d.ConflictInfo.ConflictDomain,
			WinningExperimentId: d.ConflictInfo.WinningExperimentId,
		}
	}

	return &repoModel.Decision{
		DecisionId:     d.DecisionId,
		FeatureKey:     d.FeatureKey,
		Value:          d.Value,
		VariantId:      d.VariantId,
		ExperimentId:   d.ExperimentId,
		ExperimentName: d.ExperimentName,
		InExperiment:   d.InExperiment,
		Reason:         string(d.Reason),
		ConflictInfo:   conflictInfo,
	}
}

func ApiToServiceDecisionRequest(req *lottyV1.DecideRequest) (*model.DecisionRequest, error) {
	subjectAttributes := make(map[string]interface{})
	if req.SubjectAttributes.Set {
		for key, rawValue := range req.SubjectAttributes.Value {
			var value interface{}
			if err := json.Unmarshal(rawValue, &value); err != nil {
				return nil, fmt.Errorf("failed to parse attribute %s: %w", key, err)
			}
			subjectAttributes[key] = value
		}
	}

	return &model.DecisionRequest{
		FeatureKey:        req.FeatureKey,
		SubjectId:         req.SubjectID,
		SubjectAttributes: subjectAttributes,
	}, nil
}

func ServiceToApiDecision(d *model.Decision) *lottyV1.DecisionResponse {
	resp := &lottyV1.DecisionResponse{
		DecisionID:   d.DecisionId,
		FeatureKey:   d.FeatureKey,
		Value:        ServiceToApiDecisionValue(d.Value),
		InExperiment: d.InExperiment,
		Reason:       lottyV1.DecisionResponseReason(d.Reason),
	}

	if d.VariantId != nil {
		resp.VariantID = lottyV1.NewOptNilString(*d.VariantId)
	}

	if d.ExperimentId != nil {
		resp.ExperimentID = lottyV1.NewOptNilString(*d.ExperimentId)
	}

	if d.ExperimentName != nil {
		resp.ExperimentName = lottyV1.NewOptNilString(*d.ExperimentName)
	}

	if d.ConflictInfo != nil {
		resp.ConflictInfo = lottyV1.NewOptNilDecisionResponseConflictInfo(lottyV1.DecisionResponseConflictInfo{
			ConflictDomain:      lottyV1.NewOptString(d.ConflictInfo.ConflictDomain),
			WinningExperimentID: lottyV1.NewOptString(d.ConflictInfo.WinningExperimentId),
		})
	}

	return resp
}

func ServiceToApiDecisionValue(v interface{}) lottyV1.DecisionResponseValue {
	if v == nil {
		return lottyV1.DecisionResponseValue{}
	}

	switch val := v.(type) {
	case string:
		return lottyV1.DecisionResponseValue{
			Type:   lottyV1.StringDecisionResponseValue,
			String: val,
		}
	case float64:
		return lottyV1.DecisionResponseValue{
			Type:    lottyV1.Float64DecisionResponseValue,
			Float64: val,
		}
	case int:
		return lottyV1.DecisionResponseValue{
			Type:    lottyV1.Float64DecisionResponseValue,
			Float64: float64(val),
		}
	case bool:
		return lottyV1.DecisionResponseValue{
			Type: lottyV1.BoolDecisionResponseValue,
			Bool: val,
		}
	default:
		return lottyV1.DecisionResponseValue{
			Type:                   lottyV1.DecisionResponseValue3DecisionResponseValue,
			DecisionResponseValue3: lottyV1.DecisionResponseValue3{},
		}
	}
}
