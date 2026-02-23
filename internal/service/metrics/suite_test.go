package metrics

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	repoMocks "github.com/HeyReyHR/app/internal/repository/mocks"
)

type ServiceSuite struct {
	suite.Suite

	ctx context.Context //nolint:containedctx

	repo      *repoMocks.MetricsRepository
	eventRepo *repoMocks.EventLibraryRepository

	service *service
}

func (s *ServiceSuite) SetupTest() {
	s.ctx = context.Background()

	s.repo = repoMocks.NewMetricsRepository(s.T())
	s.eventRepo = repoMocks.NewEventLibraryRepository(s.T())

	s.service = NewService(s.repo, s.eventRepo)
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
