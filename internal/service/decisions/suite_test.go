package decisions

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	repoMocks "github.com/HeyReyHR/app/internal/repository/mocks"
	dslMocks "github.com/HeyReyHR/app/platform/dsl/mocks"
	hashMocks "github.com/HeyReyHR/app/platform/hash/mocks"
)

type ServiceSuite struct {
	suite.Suite

	ctx context.Context //nolint:containedctx

	decisionsRepo   *repoMocks.DecisionsRepository
	experimentsRepo *repoMocks.ExperimentsRepository
	featuresRepo    *repoMocks.FeaturesRepository
	hasher          *hashMocks.Hasher
	dsl             *dslMocks.DslCel

	service *service
}

func (s *ServiceSuite) SetupTest() {
	s.ctx = context.Background()

	s.decisionsRepo = repoMocks.NewDecisionsRepository(s.T())
	s.experimentsRepo = repoMocks.NewExperimentsRepository(s.T())
	s.featuresRepo = repoMocks.NewFeaturesRepository(s.T())
	s.hasher = hashMocks.NewHasher(s.T())
	s.dsl = dslMocks.NewDslCel(s.T())

	s.service = NewService(
		s.decisionsRepo,
		s.experimentsRepo,
		s.featuresRepo,
		s.hasher,
		s.dsl,
		5,
	)
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
