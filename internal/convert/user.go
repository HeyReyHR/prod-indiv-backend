package convert

import (
	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/model"
)

func ServiceToApiRole(role model.Role) lottyV1.UserRole {
	switch role {
	case model.ADMIN:
		return lottyV1.UserRoleAdmin
	case model.VIEWER:
		return lottyV1.UserRoleViewer
	case model.APPROVER:
		return lottyV1.UserRoleApprover
	case model.EXPERIMENTER:
		return lottyV1.UserRoleExperimenter
	default:
		return lottyV1.UserRoleViewer
	}
}

func ApiToServiceRole(role lottyV1.UserRole) model.Role {
	switch role {
	case lottyV1.UserRoleAdmin:
		return model.ADMIN
	case lottyV1.UserRoleViewer:
		return model.VIEWER
	case lottyV1.UserRoleApprover:
		return model.APPROVER
	case lottyV1.UserRoleExperimenter:
		return model.EXPERIMENTER
	default:
		return model.VIEWER
	}
}

func ServiceToApiUser(user *model.User) *lottyV1.User {
	return &lottyV1.User{
		ID:        user.Id,
		Username:  user.Username,
		Role:      ServiceToApiRole(user.Role),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func ServiceToApiUsers(users []*model.User) []lottyV1.User {
	res := make([]lottyV1.User, 0)
	for _, user := range users {
		res = append(res, lottyV1.User{
			ID:        user.Id,
			Username:  user.Username,
			Role:      ServiceToApiRole(user.Role),
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		})
	}

	return res
}
