package features

import (
	"errors"
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

const (
	featureKey  = "my_feature"
	featureName = "My Feature"
	expId       = "exp-1"
)

func baseRepoFeature(status repoModel.FeatureStatus) *repoModel.FeatureFlag {
	return &repoModel.FeatureFlag{
		Id:           "ff-1",
		Key:          featureKey,
		Name:         featureName,
		DefaultValue: "off",
		Tags:         []string{},
		Status:       status,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

// ─── CreateFeature ────────────────────────────────────────────────────────────

func (s *ServiceSuite) TestCreateFeature_Success() {
	s.repo.On("CreateFeature", s.ctx, mock.AnythingOfType("string"),
		featureKey, featureName, (*string)(nil),
		repoModel.ValueTypeBoolean, false, (*string)(nil), []string{}).
		Return(nil)
	s.repo.On("GetFeatureByKey", s.ctx, featureKey).
		Return(baseRepoFeature(repoModel.FeatureStatusActive), nil)

	flag, err := s.service.CreateFeature(
		s.ctx, featureKey, featureName, nil,
		model.ValueTypeBoolean, false, nil, nil,
	)

	s.Require().NoError(err)
	s.Require().Equal(featureKey, flag.Key)
	s.Require().Equal(model.FeatureStatusActive, flag.Status)
}

// TestCreateFeature_InvalidKey verifies that a key not in snake_case is rejected
// before any repository call is made.
func (s *ServiceSuite) TestCreateFeature_InvalidKey() {
	_, err := s.service.CreateFeature(
		s.ctx, "My-Feature", featureName, nil,
		model.ValueTypeBoolean, false, nil, nil,
	)

	s.Require().ErrorIs(err, model.ErrSnakeCaseOnly)
}

// TestCreateFeature_RepoError verifies that a repository error is propagated.
func (s *ServiceSuite) TestCreateFeature_RepoError() {
	dbErr := errors.New("unique constraint violation")

	s.repo.On("CreateFeature", s.ctx, mock.AnythingOfType("string"),
		featureKey, featureName, (*string)(nil),
		repoModel.ValueTypeBoolean, false, (*string)(nil), []string{}).
		Return(dbErr)

	_, err := s.service.CreateFeature(
		s.ctx, featureKey, featureName, nil,
		model.ValueTypeBoolean, false, nil, nil,
	)

	s.Require().ErrorIs(err, dbErr)
}

// ─── GetFeatureByKey ──────────────────────────────────────────────────────────

func (s *ServiceSuite) TestGetFeatureByKey_WithActiveExperiment() {
	s.repo.On("GetFeatureByKey", s.ctx, featureKey).
		Return(baseRepoFeature(repoModel.FeatureStatusActive), nil)
	s.experimentsRepo.On("GetActiveOrPausedExperimentIdByFeatureFlag", s.ctx, featureKey).
		Return(expId, nil)

	flag, activeExpId, err := s.service.GetFeatureByKey(s.ctx, featureKey)

	s.Require().NoError(err)
	s.Require().Equal(featureKey, flag.Key)
	s.Require().Equal(expId, activeExpId)
}

func (s *ServiceSuite) TestGetFeatureByKey_NotFound() {
	s.repo.On("GetFeatureByKey", s.ctx, featureKey).
		Return(nil, model.ErrFeatureFlagNotFound)

	_, _, err := s.service.GetFeatureByKey(s.ctx, featureKey)

	s.Require().ErrorIs(err, model.ErrFeatureFlagNotFound)
}

// ─── ArchiveFeature ───────────────────────────────────────────────────────────

func (s *ServiceSuite) TestArchiveFeature_Success() {
	archivedAt := time.Now()

	s.repo.On("GetFeatureByKey", s.ctx, featureKey).
		Return(baseRepoFeature(repoModel.FeatureStatusActive), nil)
	s.experimentsRepo.On("GetActiveOrPausedExperimentIdByFeatureFlag", s.ctx, featureKey).
		Return("", model.ErrExperimentNotFound)
	s.repo.On("ArchiveFeature", s.ctx, featureKey).
		Return(archivedAt, nil)

	ts, err := s.service.ArchiveFeature(s.ctx, featureKey)

	s.Require().NoError(err)
	s.Require().Equal(archivedAt, ts)
}

// TestArchiveFeature_AlreadyArchived verifies that archiving an already-archived
// flag returns ErrFlagArchived without calling the repository.
func (s *ServiceSuite) TestArchiveFeature_AlreadyArchived() {
	s.repo.On("GetFeatureByKey", s.ctx, featureKey).
		Return(baseRepoFeature(repoModel.FeatureStatusArchived), nil)
	s.experimentsRepo.On("GetActiveOrPausedExperimentIdByFeatureFlag", s.ctx, featureKey).
		Return("", model.ErrExperimentNotFound)

	_, err := s.service.ArchiveFeature(s.ctx, featureKey)

	s.Require().ErrorIs(err, model.ErrFlagArchived)
}

// ─── UpdateFeature ────────────────────────────────────────────────────────────

func (s *ServiceSuite) TestUpdateFeature_Success() {
	updatedFeature := baseRepoFeature(repoModel.FeatureStatusActive)
	updatedFeature.DefaultValue = "on"

	// first GetFeatureByKey (validation)
	s.repo.On("GetFeatureByKey", s.ctx, featureKey).
		Return(baseRepoFeature(repoModel.FeatureStatusActive), nil).Once()
	s.experimentsRepo.On("GetActiveOrPausedExperimentIdByFeatureFlag", s.ctx, featureKey).
		Return("", model.ErrExperimentNotFound)

	s.repo.On("UpdateFeature", s.ctx, featureKey, "on", (*string)(nil), []string{}).
		Return(nil)
	s.decideRepo.On("InvalidateFeatureDecisions", s.ctx, featureKey).
		Return(nil)

	// second GetFeatureByKey (return updated)
	s.repo.On("GetFeatureByKey", s.ctx, featureKey).
		Return(updatedFeature, nil).Once()
	s.experimentsRepo.On("GetActiveOrPausedExperimentIdByFeatureFlag", s.ctx, featureKey).
		Return("", model.ErrExperimentNotFound)

	flag, err := s.service.UpdateFeature(s.ctx, featureKey, "on", nil, []string{})

	s.Require().NoError(err)
	s.Require().Equal("on", flag.DefaultValue)
}

func (s *ServiceSuite) TestUpdateFeature_ArchivedFlag() {
	s.repo.On("GetFeatureByKey", s.ctx, featureKey).
		Return(baseRepoFeature(repoModel.FeatureStatusArchived), nil)
	s.experimentsRepo.On("GetActiveOrPausedExperimentIdByFeatureFlag", s.ctx, featureKey).
		Return("", model.ErrExperimentNotFound)

	_, err := s.service.UpdateFeature(s.ctx, featureKey, "on", nil, []string{})

	s.Require().ErrorIs(err, model.ErrFlagArchived)
}
