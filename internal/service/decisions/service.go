package decisions

import (
	"github.com/HeyReyHR/app/internal/repository"
	"github.com/HeyReyHR/app/platform/dsl"
	"github.com/HeyReyHR/app/platform/hash"
)

type service struct {
	decisionsRepo        repository.DecisionsRepository
	experimentsRepo      repository.ExperimentsRepository
	featuresRepo         repository.FeaturesRepository
	hasher               hash.Hasher
	dsl                  dsl.DslCel
	fatigueProtectionCap int
}

func NewService(
	decisionsRepo repository.DecisionsRepository,
	experimentsRepo repository.ExperimentsRepository,
	featuresRepo repository.FeaturesRepository,
	hasher hash.Hasher,
	dsl dsl.DslCel,
	fatigueProtectionCap int,
) *service {
	return &service{
		decisionsRepo:        decisionsRepo,
		experimentsRepo:      experimentsRepo,
		featuresRepo:         featuresRepo,
		hasher:               hasher,
		dsl:                  dsl,
		fatigueProtectionCap: fatigueProtectionCap,
	}
}
