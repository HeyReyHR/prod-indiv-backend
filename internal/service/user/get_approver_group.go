package user

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoConvert "github.com/HeyReyHR/app/internal/repository/convert"
)

func (s *service) GetApproverGroup(ctx context.Context, experimenterId string) (*model.ApproverGroup, error) {
	repoGroup, err := s.repository.GetApproverGroup(ctx, experimenterId)
	if err != nil {
		return nil, err
	}
	if repoGroup == nil {
		return nil, nil
	}

	return repoConvert.RepoToServiceGroup(repoGroup), nil
}
