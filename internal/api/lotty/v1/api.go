package v1

import (
	"context"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/service"
)

type api struct {
	exampleService service.ExampleService
}

func NewApi(exampleService service.ExampleService) *api {
	return &api{
		exampleService: exampleService,
	}
}

func (a *api) ApproveExperiment(ctx context.Context, req *lottyV1.ApprovalRequest, params lottyV1.ApproveExperimentParams) (lottyV1.ApproveExperimentRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) ArchiveFeature(ctx context.Context, params lottyV1.ArchiveFeatureParams) (lottyV1.ArchiveFeatureRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) ConcludeExperiment(ctx context.Context, req *lottyV1.ConcludeExperimentRequest, params lottyV1.ConcludeExperimentParams) (lottyV1.ConcludeExperimentRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) CreateExperiment(ctx context.Context, req *lottyV1.CreateExperimentRequest) (lottyV1.CreateExperimentRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) CreateFeature(ctx context.Context, req *lottyV1.CreateFeatureRequest) (lottyV1.CreateFeatureRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) CreateMetric(ctx context.Context, req *lottyV1.CreateMetricRequest) (lottyV1.CreateMetricRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) Decide(ctx context.Context, req *lottyV1.DecideRequest) (lottyV1.DecideRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) DecideBulk(ctx context.Context, req *lottyV1.BulkDecideRequest) (lottyV1.DecideBulkRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetApprovalStatus(ctx context.Context, params lottyV1.GetApprovalStatusParams) (lottyV1.GetApprovalStatusRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetAttributionDetails(ctx context.Context, params lottyV1.GetAttributionDetailsParams) (lottyV1.GetAttributionDetailsRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetAuditLog(ctx context.Context, params lottyV1.GetAuditLogParams) (*lottyV1.AuditLog, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetEventStats(ctx context.Context, params lottyV1.GetEventStatsParams) (*lottyV1.EventStats, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetExperiment(ctx context.Context, params lottyV1.GetExperimentParams) (lottyV1.GetExperimentRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetExperimentReport(ctx context.Context, params lottyV1.GetExperimentReportParams) (lottyV1.GetExperimentReportRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetExperimentTimeline(ctx context.Context, params lottyV1.GetExperimentTimelineParams) (lottyV1.GetExperimentTimelineRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetFeature(ctx context.Context, params lottyV1.GetFeatureParams) (lottyV1.GetFeatureRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetGuardrailBreaches(ctx context.Context, params lottyV1.GetGuardrailBreachesParams) (*lottyV1.BreachHistory, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetGuardrailStatus(ctx context.Context, params lottyV1.GetGuardrailStatusParams) (lottyV1.GetGuardrailStatusRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetMetric(ctx context.Context, params lottyV1.GetMetricParams) (lottyV1.GetMetricRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetMetrics(ctx context.Context) (lottyV1.GetMetricsOK, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) GetSystemStats(ctx context.Context) (*lottyV1.SystemStats, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) HealthCheck(ctx context.Context) (lottyV1.HealthCheckRes, error) {
	return &lottyV1.HealthCheckOK{}, nil
}

func (a *api) ListExperiments(ctx context.Context, params lottyV1.ListExperimentsParams) (*lottyV1.ExperimentList, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) ListFeatures(ctx context.Context, params lottyV1.ListFeaturesParams) (*lottyV1.FeatureFlagList, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) ListMetrics(ctx context.Context, params lottyV1.ListMetricsParams) (*lottyV1.MetricList, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) PauseExperiment(ctx context.Context, req *lottyV1.PauseExperimentReq, params lottyV1.PauseExperimentParams) (lottyV1.PauseExperimentRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) ReadinessCheck(ctx context.Context) error {
	//TODO implement me
	panic("implement me")
}

func (a *api) RejectExperiment(ctx context.Context, req *lottyV1.RejectExperimentReq, params lottyV1.RejectExperimentParams) (lottyV1.RejectExperimentRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) RequestChanges(ctx context.Context, req *lottyV1.RequestChangesReq, params lottyV1.RequestChangesParams) (lottyV1.RequestChangesRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) ResumeExperiment(ctx context.Context, params lottyV1.ResumeExperimentParams) (lottyV1.ResumeExperimentRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) SendEvent(ctx context.Context, req *lottyV1.Event) (lottyV1.SendEventRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) SendEventsBatch(ctx context.Context, req *lottyV1.SendEventsBatchReq) (*lottyV1.BatchEventResponse, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) StartExperiment(ctx context.Context, req *lottyV1.StartExperimentReq, params lottyV1.StartExperimentParams) (lottyV1.StartExperimentRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) StopExperiment(ctx context.Context, req *lottyV1.StopExperimentReq, params lottyV1.StopExperimentParams) (lottyV1.StopExperimentRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) SubmitExperiment(ctx context.Context, req *lottyV1.SubmitExperimentReq, params lottyV1.SubmitExperimentParams) (lottyV1.SubmitExperimentRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) UpdateExperiment(ctx context.Context, req *lottyV1.UpdateExperimentRequest, params lottyV1.UpdateExperimentParams) (lottyV1.UpdateExperimentRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) UpdateFeature(ctx context.Context, req *lottyV1.UpdateFeatureRequest, params lottyV1.UpdateFeatureParams) (lottyV1.UpdateFeatureRes, error) {
	//TODO implement me
	panic("implement me")
}

func (a *api) UpdateMetric(ctx context.Context, req *lottyV1.UpdateMetricReq, params lottyV1.UpdateMetricParams) (lottyV1.UpdateMetricRes, error) {
	//TODO implement me
	panic("implement me")
}
