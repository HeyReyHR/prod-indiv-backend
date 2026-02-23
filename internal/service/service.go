package service

import (
	"context"
	"time"

	"github.com/HeyReyHR/app/internal/model"
)

type FeaturesService interface {
	CreateFeature(ctx context.Context, key, name string, description *string, valueType model.ValueType, defaultValue interface{}, ownerTeam *string, tags []string) (*model.FeatureFlag, error)
	GetFeatureByKey(ctx context.Context, key string) (*model.FeatureFlag, string, error)
	GetFeatures(ctx context.Context, page, limit int, team *string, tags []string, status *model.FeatureStatus) ([]*model.FeatureFlag, int, error)
	UpdateFeature(ctx context.Context, key string, defaultValue interface{}, description *string, tags []string) (*model.FeatureFlag, error)
	ArchiveFeature(ctx context.Context, key string) (time.Time, error)
}

type ExperimentsService interface {
	CreateExperiment(ctx context.Context, name string, description *string, featureKey string, hypothesis *string, variants []*model.ExperimentVariant, allocationPercentage int, targetingExpression, conflictDomain *string, createdBy string, durationDays int, metrics []*model.ExperimentMetric, guardrails []*model.ExperimentGuardrail) (*model.Experiment, error)
	GetExperiment(ctx context.Context, id string) (*model.Experiment, error)
	GetExperiments(ctx context.Context, page, limit int, status *model.ExperimentStatus, featureKey, createdBy *string) ([]*model.Experiment, int, error)
	UpdateExperiment(ctx context.Context, id string, name, description, featureKey, hypothesis *string, variants []*model.ExperimentVariant, allocationPercentage *int, targetingExpression, conflictDomain *string, durationDays *int, metrics []*model.ExperimentMetric, guardrails []*model.ExperimentGuardrail) (*model.Experiment, error)
	SubmitExperiment(ctx context.Context, id, submittedBy string) error
	ApproveExperiment(ctx context.Context, id, approverId string, comment *string) (model.ExperimentStatus, int, int, error)
	RejectExperiment(ctx context.Context, id, rejectedBy, reason string) error
	ReopenExperiment(ctx context.Context, id, reopenedBy string) error
	RequestChanges(ctx context.Context, id, reviewerId, reason string) error
	GetApprovalStatus(ctx context.Context, id string) (*model.ApprovalStatusDetails, error)

	StartExperiment(ctx context.Context, id, startedBy string) error
	PauseExperiment(ctx context.Context, id string, reason *string) error
	ResumeExperiment(ctx context.Context, id string, reason *string) error
	StopExperiment(ctx context.Context, id, reason string) error
	ConcludeExperiment(ctx context.Context, id, concludedBy string, outcome model.ExperimentOutcome, winningVariantId *string, reasoning string) error
}

type EventLibraryService interface {
	Archive(ctx context.Context, id string) error
	Create(ctx context.Context, event *model.EventLibraryItem) (*model.EventLibraryItem, error)
	Get(ctx context.Context, id string) (*model.EventLibraryItem, error)
	List(ctx context.Context, page, size int, status *model.EventStatus, category *model.EventCategory) ([]*model.EventLibraryItem, int, error)
}

type IdempotencyService interface{}

type DecisionsService interface {
	Decide(ctx context.Context, req *model.DecisionRequest) (*model.Decision, error)
}

type EventsService interface {
	SendEvent(ctx context.Context, event *model.IncomingEvent) (*model.EventAccepted, error)
	SendEventsBatch(ctx context.Context, events []*model.IncomingEvent) (*model.BatchEventResult, error)
}

type GuardrailsService interface {
	Run(ctx context.Context)
	Guardrail(ctx context.Context) error
	GetGuardrailStatus(ctx context.Context, experimentId string) (*model.GuardrailStatus, error)
	GetBreaches(ctx context.Context, experimentId *string, hours int) (*model.GuardrailBreachHistory, error)
}

type MetricsService interface {
	Create(ctx context.Context, key, name string, description *string, metricType model.MetricType, eventName, propertyId, valueField string, direction model.MetricDirection) (*model.Metric, error)
	GetByKey(ctx context.Context, key string) (*model.Metric, error)
	List(ctx context.Context, page, limit int, status *model.MetricStatus, metricType *model.MetricType, eventName *string) ([]*model.Metric, int, error)
	UpdateMetric(ctx context.Context, key string, description *string, direction *model.MetricDirection) (*model.Metric, error)
	ArchiveMetric(ctx context.Context, key string) error
}

type SystemService interface {
	GetStats(ctx context.Context) (*model.SystemStats, error)
	GetAuditLog(ctx context.Context, experimentId, action *string, hours int) ([]*model.AuditEntry, error)
}

type ReportingService interface {
	GetReport(ctx context.Context, experimentId string, start, end *time.Time) (*model.ExperimentReport, error)
	GetTimeline(ctx context.Context, experimentId, metricKey, granularity string, start, end *time.Time) (*model.TimelineData, error)
	GetAttribution(ctx context.Context, experimentId string) (*model.AttributionResult, error)
}

type UserService interface {
	ValidateAccessToken(token string) (*model.Claims, error)
	GetUsers(ctx context.Context, page, size int) ([]*model.User, int64, error)
	CreateUser(ctx context.Context, username, password string, role model.Role) (*model.User, error)
	GetUserByID(ctx context.Context, id string) (*model.User, error)
	UpdateRole(ctx context.Context, id string, role model.Role) (*model.User, error)
	DeleteUser(ctx context.Context, id string) error
	SetApproverGroup(ctx context.Context, experimenterId string, approverIds []string, threshold int) (*model.ApproverGroup, error)
	GetApproverGroup(ctx context.Context, experimenterId string) (*model.ApproverGroup, error)
	Login(ctx context.Context, username, password string) (string, error)
}
