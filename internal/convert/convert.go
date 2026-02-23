package convert

import (
	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/model"
)

func ApiToServiceEvent(req *lottyV1.Event) (*model.IncomingEvent, error) {
	props, err := rawPropsToInterface(req.Properties)
	if err != nil {
		return nil, err
	}

	return &model.IncomingEvent{
		EventName:      req.EventName,
		SubjectId:      req.SubjectID,
		DecisionId:     req.DecisionID,
		ExperimentId:   req.ExperimentID,
		VariantId:      req.VariantID,
		OccurredAt:     req.Timestamp,
		Properties:     props,
		IdempotencyKey: req.IdempotencyKey,
	}, nil
}

func rawPropsToInterface(opt lottyV1.OptEventProperties) (map[string]interface{}, error) {
	props, ok := opt.Get()
	if !ok || len(props) == 0 {
		return nil, nil
	}

	result := make(map[string]interface{}, len(props))
	for k, item := range props {
		switch {
		case item.IsString():
			v, _ := item.GetString()
			result[k] = v
		case item.IsFloat64():
			v, _ := item.GetFloat64()
			result[k] = v
		case item.IsBool():
			v, _ := item.GetBool()
			result[k] = v
		default:
			return nil, model.ErrEventPropUnsupportedType
		}
	}
	return result, nil
}
