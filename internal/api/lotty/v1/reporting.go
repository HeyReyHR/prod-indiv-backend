package v1

import (
	"context"
	"errors"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (a *api) GetExperimentReport(ctx context.Context, params lottyV1.GetExperimentReportParams) (lottyV1.GetExperimentReportRes, error) {
	start := utils.Opt(params.StartDate.IsSet(), params.StartDate.Value)
	end := utils.Opt(params.EndDate.IsSet(), params.EndDate.Value)

	report, err := a.reportingService.GetReport(ctx, params.ExperimentID.String(), start, end)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrReportUnavailable):
			return &lottyV1.NotFoundError{
				Error:   "report_unavailable",
				Message: err.Error(),
			}, nil
		}
		return nil, err
	}

	variantsSummary := make([]lottyV1.ExperimentReportVariantsSummaryItem, 0, len(report.VariantsSummary))
	for _, v := range report.VariantsSummary {
		variantsSummary = append(variantsSummary, lottyV1.ExperimentReportVariantsSummaryItem{
			VariantID:       lottyV1.NewOptString(v.VariantId),
			VariantName:     lottyV1.NewOptString(v.VariantName),
			IsControl:       lottyV1.NewOptBool(v.IsControl),
			SubjectsExposed: lottyV1.NewOptInt(v.SubjectsExposed),
			ExposuresCount:  lottyV1.NewOptInt(v.ExposuresCount),
		})
	}

	primaryMetrics := toAPIMetricResults(report.PrimaryMetrics)
	secondaryMetrics := toAPIMetricResults(report.SecondaryMetrics)

	return &lottyV1.ExperimentReport{
		ExperimentID:   lottyV1.NewOptString(report.ExperimentId),
		ExperimentName: lottyV1.NewOptString(report.ExperimentName),
		Status:         lottyV1.NewOptExperimentStatus(lottyV1.ExperimentStatus(report.Status)),
		ReportPeriod: lottyV1.NewOptExperimentReportReportPeriod(lottyV1.ExperimentReportReportPeriod{
			Start: lottyV1.NewOptDateTime(report.ReportPeriodStart),
			End:   lottyV1.NewOptDateTime(report.ReportPeriodEnd),
		}),
		VariantsSummary:  variantsSummary,
		PrimaryMetrics:   primaryMetrics,
		SecondaryMetrics: secondaryMetrics,
	}, nil
}

func (a *api) GetExperimentTimeline(ctx context.Context, params lottyV1.GetExperimentTimelineParams) (lottyV1.GetExperimentTimelineRes, error) {
	granularity := "day"
	if params.Granularity.IsSet() {
		granularity = string(params.Granularity.Value)
	}

	timeline, err := a.reportingService.GetTimeline(ctx, params.ExperimentID.String(), params.MetricKey, granularity, nil, nil)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		case errors.Is(err, model.ErrReportUnavailable):
			return &lottyV1.NotFoundError{
				Error:   "report_unavailable",
				Message: err.Error(),
			}, nil
		case errors.Is(err, model.ErrMetricNotFound):
			return &lottyV1.NotFoundError{
				Error:   "metric_not_found",
				Message: "metric not found",
			}, nil
		}
		return nil, err
	}

	points := make([]lottyV1.TimelineDataDataPointsItem, 0, len(timeline.DataPoints))
	for _, p := range timeline.DataPoints {
		points = append(points, lottyV1.TimelineDataDataPointsItem{
			Timestamp:  lottyV1.NewOptDateTime(p.Timestamp),
			VariantID:  lottyV1.NewOptString(p.VariantId),
			Value:      lottyV1.NewOptFloat64(p.Value),
			SampleSize: lottyV1.NewOptInt(p.SampleSize),
		})
	}

	return &lottyV1.TimelineData{
		MetricKey:    lottyV1.NewOptString(timeline.MetricKey),
		ExperimentID: lottyV1.NewOptString(timeline.ExperimentId),
		Granularity:  lottyV1.NewOptTimelineDataGranularity(lottyV1.TimelineDataGranularity(timeline.Granularity)),
		DataPoints:   points,
	}, nil
}

func (a *api) GetAttributionDetails(ctx context.Context, params lottyV1.GetAttributionDetailsParams) (lottyV1.GetAttributionDetailsRes, error) {
	result, err := a.reportingService.GetAttribution(ctx, params.ExperimentID.String())
	if err != nil {
		switch { //nolint:gocritic
		case errors.Is(err, model.ErrExperimentNotFound):
			return &lottyV1.NotFoundError{
				Error:   "experiment_not_found",
				Message: "experiment not found",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.AttributionDetails{
		TotalDecisions:              lottyV1.NewOptInt(result.TotalDecisions),
		DecisionsWithAttribution:    lottyV1.NewOptInt(result.DecisionsWithAttribution),
		DecisionsWithoutAttribution: lottyV1.NewOptInt(result.DecisionsWithoutAttribution),
	}, nil
}

func toAPIMetricResults(results []*model.MetricResult) []lottyV1.MetricResult {
	out := make([]lottyV1.MetricResult, 0, len(results))
	for _, r := range results {
		variantResults := make([]lottyV1.MetricResultResultsItem, 0, len(r.Results))
		for _, vr := range r.Results {
			variantResults = append(variantResults, lottyV1.MetricResultResultsItem{
				VariantID:     lottyV1.NewOptString(vr.VariantId),
				Value:         lottyV1.NewOptFloat64(vr.Value),
				SampleSize:    lottyV1.NewOptInt(vr.SampleSize),
				LiftVsControl: lottyV1.NewOptFloat64(vr.LiftVsControl),
				IsSignificant: lottyV1.NewOptBool(vr.IsSignificant),
			})
		}
		out = append(out, lottyV1.MetricResult{
			MetricKey:  lottyV1.NewOptString(r.MetricKey),
			MetricName: lottyV1.NewOptString(r.MetricName),
			MetricType: lottyV1.NewOptMetricType(lottyV1.MetricType(r.MetricType)),
			Results:    variantResults,
		})
	}
	return out
}
