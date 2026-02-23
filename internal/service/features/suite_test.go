package features

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	repoMocks "github.com/HeyReyHR/app/internal/repository/mocks"
)

type ServiceSuite struct {
	suite.Suite

	ctx context.Context //nolint:containedctx

	repo            *repoMocks.FeaturesRepository
	experimentsRepo *repoMocks.ExperimentsRepository
	decideRepo      *repoMocks.DecisionsRepository

	service *service
}

func (s *ServiceSuite) SetupTest() {
	s.ctx = context.Background()

	s.repo = repoMocks.NewFeaturesRepository(s.T())
	s.experimentsRepo = repoMocks.NewExperimentsRepository(s.T())
	s.decideRepo = repoMocks.NewDecisionsRepository(s.T())

	s.service = NewService(s.repo, s.experimentsRepo, s.decideRepo)
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
