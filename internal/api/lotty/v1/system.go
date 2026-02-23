package v1

import (
	"context"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/utils"
)

func (a *api) GetSystemStats(ctx context.Context) (lottyV1.GetSystemStatsRes, error) {
	stats, err := a.systemService.GetStats(ctx)
	if err != nil {
		return nil, err
	}

	return &lottyV1.SystemStats{
		FeaturesCount: lottyV1.NewOptInt(stats.FeaturesCount),
		Experiments: lottyV1.NewOptSystemStatsExperiments(lottyV1.SystemStatsExperiments{
			Total:  lottyV1.NewOptInt(stats.ExperimentsTotal),
			Active: lottyV1.NewOptInt(stats.ExperimentsActive),
		}),
		Events24h: lottyV1.NewOptInt(stats.Events24h),
	}, nil
}

func (a *api) GetAuditLog(ctx context.Context, params lottyV1.GetAuditLogParams) (lottyV1.GetAuditLogRes, error) {
	hours := 24
	if params.Hours.IsSet() {
		hours = params.Hours.Value
	}

	entries, err := a.systemService.GetAuditLog(
		ctx,
		utils.Opt(params.ExperimentID.IsSet(), params.ExperimentID.Value),
		utils.Opt(params.Action.IsSet(), params.Action.Value),
		hours,
	)
	if err != nil {
		return nil, err
	}

	items := make([]lottyV1.AuditLogDataItem, 0, len(entries))
	for _, e := range entries {
		items = append(items, lottyV1.AuditLogDataItem{
			Timestamp:    lottyV1.NewOptDateTime(e.Timestamp),
			ExperimentID: lottyV1.NewOptString(e.ExperimentId),
			Action:       lottyV1.NewOptString(e.Action),
			UserID:       lottyV1.NewOptString(e.UserId),
		})
	}

	return &lottyV1.AuditLog{Data: items}, nil
}

func (a *api) GetEventStats(ctx context.Context, params lottyV1.GetEventStatsParams) (lottyV1.GetEventStatsRes, error) {
	panic("implement me")
}
