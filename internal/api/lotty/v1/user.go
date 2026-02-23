package v1

import (
	"context"
	"errors"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/convert"
	"github.com/HeyReyHR/app/internal/model"
)

func (a *api) GetUser(ctx context.Context, params lottyV1.GetUserParams) (lottyV1.GetUserRes, error) {
	user, err := a.userService.GetUserByID(ctx, params.UserID.String())
	if err != nil {
		switch { //nolint:gocritic
		case errors.Is(err, model.ErrUserNotFound):
			return &lottyV1.NotFoundError{
				Error:   "User not found",
				Message: "Check user id",
			}, nil
		}
		return nil, err
	}

	return convert.ServiceToApiUser(user), nil
}

func (a *api) Login(ctx context.Context, req *lottyV1.LoginRequest) (lottyV1.LoginRes, error) {
	token, err := a.userService.Login(ctx, req.Username, req.Password)
	if err != nil {
		switch { //nolint:gocritic
		case errors.Is(err, model.ErrInvalidCredentials):
			return &lottyV1.Unauthorized{
				Error:   "Invalid credentials",
				Message: "Check username or password",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.LoginResponse{
		AccessToken: token,
	}, nil
}

func (a *api) ChangeUserRole(ctx context.Context, req *lottyV1.ChangeUserRoleReq, params lottyV1.ChangeUserRoleParams) (lottyV1.ChangeUserRoleRes, error) {
	user, err := a.userService.UpdateRole(ctx, params.UserID.String(), convert.ApiToServiceRole(req.Role))
	if err != nil {
		switch { //nolint:gocritic
		case errors.Is(err, model.ErrUserNotFound):
			return &lottyV1.NotFoundError{
				Error:   "User not found",
				Message: "Check user id",
			}, nil
		}
		return nil, err
	}

	return convert.ServiceToApiUser(user), nil
}

func (a *api) CreateUser(ctx context.Context, req *lottyV1.CreateUserRequest) (lottyV1.CreateUserRes, error) {
	user, err := a.userService.CreateUser(ctx, req.Username, req.Password, convert.ApiToServiceRole(req.Role))
	if err != nil {
		switch { //nolint:gocritic
		case errors.Is(err, model.ErrUserAlreadyExists):
			return &lottyV1.ConflictError{
				Error:   "User already exists",
				Message: "Change credentials to create new one",
			}, nil
		}
		return nil, err
	}

	return convert.ServiceToApiUser(user), nil
}

func (a *api) DeleteUser(ctx context.Context, params lottyV1.DeleteUserParams) (lottyV1.DeleteUserRes, error) {
	err := a.userService.DeleteUser(ctx, params.UserID.String())
	if err != nil {
		switch { //nolint:gocritic
		case errors.Is(err, model.ErrUserNotFound):
			return &lottyV1.NotFoundError{
				Error:   "User not found",
				Message: "Check user id",
			}, nil
		}
		return nil, err
	}

	return &lottyV1.DeleteUserNoContent{}, nil
}

func (a *api) ListUsers(ctx context.Context, params lottyV1.ListUsersParams) (lottyV1.ListUsersRes, error) {
	users, total, err := a.userService.GetUsers(ctx, params.Page.Value, params.Limit.Value)
	if err != nil {
		return nil, err
	}

	return &lottyV1.UserList{
		Data:  convert.ServiceToApiUsers(users),
		Limit: params.Limit.Value,
		Page:  params.Page.Value,
		Total: int(total),
	}, nil
}

func (a *api) SetApproverGroup(ctx context.Context, req *lottyV1.SetApproverGroupReq, params lottyV1.SetApproverGroupParams) (lottyV1.SetApproverGroupRes, error) {
	approverStrings := make([]string, 0, len(req.Approvers))
	for _, u := range req.Approvers {
		approverStrings = append(approverStrings, u.String())
	}

	group, err := a.userService.SetApproverGroup(ctx, params.UserID.String(), approverStrings, req.ApprovalThreshold)
	var approverErr *model.ApproverValidationError
	if err != nil {
		switch {
		case errors.As(err, &approverErr):
			details := make([]lottyV1.ValidationErrorDetailsItem, 0, len(approverErr.MissingIds))
			for _, userID := range approverErr.MissingIds {
				details = append(details, lottyV1.ValidationErrorDetailsItem{
					Field:   "approvers",
					Error:   "user_not_found",
					Message: "User " + userID + " not found",
				})
			}
			for userID, role := range approverErr.InvalidRoleIds {
				details = append(details, lottyV1.ValidationErrorDetailsItem{
					Field:   "approvers",
					Error:   "invalid_role",
					Message: "User " + userID + " has role " + role + " (expected: approver or admin)",
				})
			}
			return &lottyV1.ValidationError{
				Error:   "validation_failed",
				Details: details,
			}, nil
		case errors.Is(err, model.ErrThresholdExceedsApprovers):
			return &lottyV1.ValidationError{
				Error: "Invalid threshold",
				Details: []lottyV1.ValidationErrorDetailsItem{
					{
						Field:   "approver_threshold",
						Error:   "Threshold must be smaller than amount of approvers",
						Message: "change threshold",
					},
				},
			}, nil
		}
		return nil, err
	}
	return &lottyV1.ApproverGroup{
		ID:                group.Id,
		ExperimenterID:    group.ExperimenterId,
		Approvers:         group.Approvers,
		ApprovalThreshold: group.ApprovalThreshold,
	}, nil
}

func (a *api) GetApproverGroup(ctx context.Context, params lottyV1.GetApproverGroupParams) (lottyV1.GetApproverGroupRes, error) {
	group, err := a.userService.GetApproverGroup(ctx, params.UserID.String())
	if err != nil {
		return nil, err
	}
	if group == nil {
		return &lottyV1.ApproverGroup{
			ID:                "",
			ExperimenterID:    params.UserID.String(),
			Approvers:         []string{},
			ApprovalThreshold: 0,
		}, nil
	}
	return &lottyV1.ApproverGroup{
		ID:                group.Id,
		ExperimenterID:    group.ExperimenterId,
		Approvers:         group.Approvers,
		ApprovalThreshold: group.ApprovalThreshold,
	}, nil
}
