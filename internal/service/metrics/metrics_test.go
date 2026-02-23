package metrics

import (
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

const (
	metricKey  = "checkout_conversion"
	metricId   = "m-1"
	eventName  = "checkout"
	eventId    = "ev-1"
	propertyId = "prop-1"
	valueField = "amount"
)

func baseEvent(status repoModel.EventStatus) *repoModel.EventLibraryItem {
	return &repoModel.EventLibraryItem{
		Id:     eventId,
		Name:   eventName,
		Status: status,
	}
}

func baseProp(name string) *repoModel.EventProperty {
	return &repoModel.EventProperty{
		Id:      propertyId,
		EventId: eventId,
		Name:    name,
		Type:    repoModel.PropertyTypeNumber,
	}
}

func baseMetric(status model.MetricStatus) *model.Metric {
	return &model.Metric{
		Id:         metricId,
		Key:        metricKey,
		MetricType: model.MetricTypeSumValue,
		EventName:  eventName,
		ValueField: valueField,
		Status:     status,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}

// ─── Create ───────────────────────────────────────────────────────────────────

func (s *ServiceSuite) TestCreate_Success() {
	s.eventRepo.On("GetByName", s.ctx, eventName).Return(baseEvent(repoModel.EventStatusActive), nil)
	s.eventRepo.On("GetPropertyById", s.ctx, propertyId).Return(baseProp(valueField), nil)
	s.repo.On("Create", s.ctx, metricKey, "Total Amount", (*string)(nil),
		repoModel.MetricTypeSumValue, eventName, propertyId, valueField,
		repoModel.MetricDirectionIncrease).Return(metricId, nil)
	s.repo.On("Get", s.ctx, metricId).Return(baseMetric(model.MetricStatusActive), nil)

	m, err := s.service.Create(s.ctx,
		metricKey, "Total Amount", nil,
		model.MetricTypeSumValue, eventName, propertyId, valueField,
		model.MetricDirectionIncrease,
	)

	s.Require().NoError(err)
	s.Require().Equal(metricKey, m.Key)
}

// TestCreate_InvalidKey verifies snake_case validation before any repo call.
func (s *ServiceSuite) TestCreate_InvalidKey() {
	_, err := s.service.Create(s.ctx,
		"Bad-Key", "name", nil,
		model.MetricTypeSumValue, eventName, propertyId, valueField,
		model.MetricDirectionIncrease,
	)

	s.Require().ErrorIs(err, model.ErrSnakeCaseOnly)
}

// TestCreate_EventArchived verifies that creating a metric referencing an
// archived event is rejected.
func (s *ServiceSuite) TestCreate_EventArchived() {
	s.eventRepo.On("GetByName", s.ctx, eventName).
		Return(baseEvent(repoModel.EventStatusArchived), nil)

	_, err := s.service.Create(s.ctx,
		metricKey, "name", nil,
		model.MetricTypeSumValue, eventName, propertyId, valueField,
		model.MetricDirectionIncrease,
	)

	s.Require().ErrorIs(err, model.ErrEventArchived)
}

// TestCreate_ValueFieldMismatch verifies that a mismatch between valueField and
// the property name is rejected.
func (s *ServiceSuite) TestCreate_ValueFieldMismatch() {
	s.eventRepo.On("GetByName", s.ctx, eventName).Return(baseEvent(repoModel.EventStatusActive), nil)
	s.eventRepo.On("GetPropertyById", s.ctx, propertyId).Return(baseProp("other_field"), nil)

	_, err := s.service.Create(s.ctx,
		metricKey, "name", nil,
		model.MetricTypeSumValue, eventName, propertyId, valueField,
		model.MetricDirectionIncrease,
	)

	s.Require().ErrorIs(err, model.ErrValueFieldPropertyDoesntMatch)
}

// TestCreate_IncompatibleTypes verifies that a numeric metric type cannot be
// paired with a non-numeric event property.
func (s *ServiceSuite) TestCreate_IncompatibleTypes() {
	stringProp := baseProp(valueField)
	stringProp.Type = repoModel.PropertyTypeString

	s.eventRepo.On("GetByName", s.ctx, eventName).Return(baseEvent(repoModel.EventStatusActive), nil)
	s.eventRepo.On("GetPropertyById", s.ctx, propertyId).Return(stringProp, nil)

	_, err := s.service.Create(s.ctx,
		metricKey, "name", nil,
		model.MetricTypeSumValue, eventName, propertyId, valueField,
		model.MetricDirectionIncrease,
	)

	s.Require().ErrorIs(err, model.ErrIncompatiblePropAndMetricTypes)
}

// ─── GetByKey ─────────────────────────────────────────────────────────────────

func (s *ServiceSuite) TestGetByKey_Success() {
	s.repo.On("GetByKey", s.ctx, metricKey).Return(baseMetric(model.MetricStatusActive), nil)

	m, err := s.service.GetByKey(s.ctx, metricKey)

	s.Require().NoError(err)
	s.Require().Equal(metricKey, m.Key)
}

func (s *ServiceSuite) TestGetByKey_NotFound() {
	s.repo.On("GetByKey", s.ctx, metricKey).Return(nil, model.ErrMetricNotFound)

	_, err := s.service.GetByKey(s.ctx, metricKey)

	s.Require().ErrorIs(err, model.ErrMetricNotFound)
}

// ─── ArchiveMetric ────────────────────────────────────────────────────────────

func (s *ServiceSuite) TestArchiveMetric_Success() {
	s.repo.On("GetByKey", s.ctx, metricKey).Return(baseMetric(model.MetricStatusActive), nil)
	s.repo.On("ArchiveByKey", s.ctx, metricKey).Return(nil)

	s.Require().NoError(s.service.ArchiveMetric(s.ctx, metricKey))
}

// TestArchiveMetric_AlreadyArchived verifies that archiving an already-archived
// metric returns ErrMetricArchived without a second repo call.
func (s *ServiceSuite) TestArchiveMetric_AlreadyArchived() {
	s.repo.On("GetByKey", s.ctx, metricKey).Return(baseMetric(model.MetricStatusArchived), nil)

	s.Require().ErrorIs(s.service.ArchiveMetric(s.ctx, metricKey), model.ErrMetricArchived)
}

// ─── List ─────────────────────────────────────────────────────────────────────

func (s *ServiceSuite) TestList_Success() {
	items := []*model.Metric{baseMetric(model.MetricStatusActive)}
	s.repo.On("List", s.ctx, 1, 10,
		(*repoModel.MetricStatus)(nil), (*repoModel.MetricType)(nil), (*string)(nil)).
		Return(items, nil)
	s.repo.On("Count", s.ctx,
		(*repoModel.MetricStatus)(nil), (*repoModel.MetricType)(nil), (*string)(nil)).
		Return(1, nil)

	result, total, err := s.service.List(s.ctx, 1, 10, nil, nil, nil)

	s.Require().NoError(err)
	s.Require().Equal(1, total)
	s.Require().Len(result, 1)
}

func (s *ServiceSuite) TestList_RepoError() {
	s.repo.On("List", s.ctx, mock.Anything, mock.Anything,
		mock.Anything, mock.Anything, mock.Anything).
		Return(nil, model.ErrMetricNotFound)

	_, _, err := s.service.List(s.ctx, 1, 10, nil, nil, nil)

	s.Require().ErrorIs(err, model.ErrMetricNotFound)
}
