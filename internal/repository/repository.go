package repository

import (
	"context"
	"time"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/model"
)

type FeaturesRepository interface {
	CreateFeature(ctx context.Context, id, key, name string, description *string, valueType model.ValueType, defaultValue interface{}, ownerTeam *string, tags []string) error
	GetFeatureByKey(ctx context.Context, key string) (*model.FeatureFlag, error)
	GetFeatures(ctx context.Context, page, limit int, team *string, tags []string, status *model.FeatureStatus) ([]*model.FeatureFlag, error)
	CountFeatureFlags(ctx context.Context, team *string, tags []string, status *model.FeatureStatus) (int, error)
	UpdateFeature(ctx context.Context, key string, defaultValue interface{}, description *string, tags []string) error
	ArchiveFeature(ctx context.Context, key string) (time.Time, error)
}

type ExperimentsRepository interface {
	CreateExperiment(ctx context.Context, id, name string, description *string, featureKey string, hypothesis *string, variants []*model.Variant, allocationPercentage int, targetingExpression, conflictDomain *string, createdBy string, durationDays int, metrics []*model.ExperimentMetric, guardrails []*model.ExperimentGuardrail) error
	GetExperiment(ctx context.Context, id string) (*serviceModel.Experiment, error)
	GetExperiments(ctx context.Context, page, limit int, status *model.ExperimentStatus, featureKey, createdBy *string) ([]*serviceModel.Experiment, error)
	CountExperiments(ctx context.Context, status *model.ExperimentStatus, featureKey, createdBy *string) (int, error)
	GetVariantsByExperimentIds(ctx context.Context, experimentIds []string) (map[string][]*model.Variant, error)
	UpdateExperiment(ctx context.Context, id string, name, description, featureKey, hypothesis *string, allocationPercentage *int, targetingExpression, conflictDomain *string, durationDays *int, variants []*model.Variant, metrics []*model.ExperimentMetric, guardrails []*model.ExperimentGuardrail) error

	GetActiveGuardrails(ctx context.Context) ([]string, []*serviceModel.ExperimentGuardrail, error)
	GetActiveExperimentIdByFeatureFlag(ctx context.Context, featureFlag string) (string, error)
	GetActiveOrPausedExperimentIdByFeatureFlag(ctx context.Context, featureFlag string) (string, error)
	GetActiveExperimentIdsByConflictDomain(ctx context.Context, conflictDomain string) ([]string, error)

	GetAuditEntries(ctx context.Context, experimentId, action *string, hours int) ([]*serviceModel.AuditEntry, error)
	CreateVersion(ctx context.Context, id string, version int, snapshot any, createdBy string) error
	SetEndDate(ctx context.Context, id string, endDate time.Time) error
	UpdateStatus(ctx context.Context, id, changedBy string, prev, new model.ExperimentStatus, reason *string) error
	CreateReview(ctx context.Context, experimentId string, version int, reviewerId string, status model.ReviewStatus, comment *string) error
	GetReviews(ctx context.Context, experimentId string, version int) ([]*serviceModel.ExperimentReview, error)
	ConcludeExperiment(ctx context.Context, id string, outcome model.ExperimentOutcome, winningVariantId *string, reasoning string) error
}

type IdempotencyRepository interface { // redis
	Exists(ctx context.Context, key string) (bool, error)
	Mark(ctx context.Context, key string) error
}

type DecisionsRepository interface { // redis
	GetDecision(ctx context.Context, subjectId, featureKey string) (*model.Decision, error)
	GetDecisionAndActiveExperiments(ctx context.Context, subjectId, featureKey string) (*model.Decision, []string, error)
	StoreDecision(ctx context.Context, subjectId, featureKey string, decision *model.Decision) error
	StoreDecisionResult(ctx context.Context, subjectId, featureKey, experimentId string, decision *model.Decision, inExperiment bool) error
	GetUserActiveExperiments(ctx context.Context, subjectId string) ([]string, error)
	AddUserActiveExperiment(ctx context.Context, subjectId, experimentId string) error
	InvalidateFeatureDecisions(ctx context.Context, key string) error

	GetEvaluationContext(ctx context.Context, featureKey string) (*serviceModel.EvaluationContext, error)
}

type EventLibraryRepository interface {
	Get(ctx context.Context, id string) (*serviceModel.EventLibraryItem, error)
	Archive(ctx context.Context, id string) error
	GetPropertyById(ctx context.Context, id string) (*model.EventProperty, error)
	GetByName(ctx context.Context, name string) (*model.EventLibraryItem, error)
	Create(ctx context.Context, event *model.EventLibraryItem, props []*model.EventProperty) (string, error)
	CountEvents(ctx context.Context, status *model.EventStatus, category *model.EventCategory) (int, error)
	List(ctx context.Context, page, limit int, status *model.EventStatus, category *model.EventCategory) ([]*serviceModel.EventLibraryItem, error)
}

type EventsRepository interface { // clickhouse
	InsertEvents(ctx context.Context, events []*model.ClickhouseEvent) error
	InsertRejectedEvents(ctx context.Context, events []*model.RejectedEvent) error
	CountEvents24h(ctx context.Context) (int, error)
}

type GuardrailsRepository interface { // clickhouse
	GetMetricValue(ctx context.Context, experimentId, eventName, valueField string, metricType model.MetricType, windowMinutes int) (float64, uint64, error)
	InsertBreach(ctx context.Context, breach *model.GuardrailBreach) error
	GetBreaches(ctx context.Context, experimentId *string, hours int) ([]*model.GuardrailBreach, error)
	GetLatestBreach(ctx context.Context, experimentId string) (*model.GuardrailBreach, error)
}

type ReportingRepository interface { // clickhouse
	GetVariantsSummary(ctx context.Context, experimentId string, start, end time.Time) ([]*model.VariantSummaryRow, error)
	GetMetricResults(ctx context.Context, experimentId, eventName, valueField string, metricType model.MetricType, requiresExposure bool, start, end time.Time) ([]*model.MetricVariantRow, error)
	GetTimeline(ctx context.Context, experimentId, eventName, valueField string, metricType model.MetricType, requiresExposure bool, granularity string, start, end time.Time) ([]*model.TimelineRow, error)
	GetAttribution(ctx context.Context, experimentId string) (*model.AttributionRow, error)
}

type MetricsRepository interface {
	Count(ctx context.Context, status *model.MetricStatus, metricType *model.MetricType, eventName *string) (int, error)
	List(ctx context.Context, page, limit int, status *model.MetricStatus, metricType *model.MetricType, eventName *string) ([]*serviceModel.Metric, error)
	Get(ctx context.Context, id string) (*serviceModel.Metric, error)
	GetByKey(ctx context.Context, key string) (*serviceModel.Metric, error)
	GetByKeys(ctx context.Context, keys []string) (map[string]*serviceModel.Metric, error)
	Archive(ctx context.Context, id string) error
	ArchiveByKey(ctx context.Context, key string) error
	Update(ctx context.Context, key string, description *string, direction *model.MetricDirection) error
	Create(ctx context.Context, key, name string, description *string, metricType model.MetricType, eventName, propertyId, valueField string, direction model.MetricDirection) (string, error)
}

type UserRepository interface {
	Create(ctx context.Context, id, username, passwordHash string, role model.Role) error
	UpdateRole(ctx context.Context, id string, role model.Role) error
	GetUser(ctx context.Context, id string) (*model.User, error)
	CountUsers(ctx context.Context) (int64, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	GetUsers(ctx context.Context, page, size int) ([]*model.User, error)
	DeleteUser(ctx context.Context, id string) error
	SetApproverGroup(ctx context.Context, id, experimenterId string, approverIds []string, threshold int) (*model.ApproverGroup, error)
	GetApproverGroup(ctx context.Context, experimenterId string) (*model.ApproverGroup, error)
	GetUsersByIds(ctx context.Context, approverIDs []string) ([]*model.User, error)
}
