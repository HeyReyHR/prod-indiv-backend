package features

import (
	"context"
	"regexp"

	"github.com/google/uuid"

	"github.com/HeyReyHR/app/internal/model"
	repoConvert "github.com/HeyReyHR/app/internal/repository/convert"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) CreateFeature(
	ctx context.Context,
	key string,
	name string,
	description *string,
	valueType model.ValueType,
	defaultValue interface{},
	ownerTeam *string,
	tags []string,
) (*model.FeatureFlag, error) {
	id := uuid.NewString()
	if !regexp.MustCompile(`^[a-z0-9_]+$`).MatchString(key) {
		return nil, model.ErrSnakeCaseOnly
	}
	if tags == nil {
		tags = []string{}
	}

	err := s.repository.CreateFeature(
		ctx,
		id,
		key,
		name,
		description,
		repoModel.ValueType(valueType),
		defaultValue,
		ownerTeam,
		tags,
	)
	if err != nil {
		return nil, err
	}

	feature, err := s.repository.GetFeatureByKey(ctx, key)
	if err != nil {
		return nil, err
	}

	return repoConvert.RepoToServiceFeatureFlag(feature), nil
}
