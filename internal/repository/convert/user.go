package convert

import (
	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func RepoToServiceUser(user *repoModel.User) *model.User {
	return &model.User{
		Id:           user.Id,
		Username:     user.Username,
		PasswordHash: user.PasswordHash,
		Role:         model.Role(user.Role),
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}
}

func RepoToServiceGroup(group *repoModel.ApproverGroup) *model.ApproverGroup {
	return &model.ApproverGroup{
		Id:                group.Id,
		ExperimenterId:    group.ExperimenterId,
		Approvers:         group.Approvers,
		ApprovalThreshold: group.ApprovalThreshold,
		CreatedAt:         group.CreatedAt,
		UpdatedAt:         group.UpdatedAt,
	}
}
