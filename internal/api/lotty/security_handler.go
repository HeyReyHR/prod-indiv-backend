package lotty

import (
	"context"
	"fmt"
	"slices"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/service"
)

type SecurityHandler struct {
	userService service.UserService
}

func NewSecurityHandler(userService service.UserService) SecurityHandler {
	return SecurityHandler{
		userService: userService,
	}
}

func (h SecurityHandler) HandleBearerAuth(ctx context.Context, operationName lottyV1.OperationName, t lottyV1.BearerAuth) (context.Context, error) {
	claims, err := h.userService.ValidateAccessToken(t.Token)
	if err != nil {
		return ctx, err
	}

	if !isAllowed(operationName, claims.Role) {
		return ctx, fmt.Errorf("forbidden: insufficient permissions for %s", operationName)
	}

	return model.ContextWithClaims(ctx, claims), nil
}

func isAllowed(operation lottyV1.OperationName, role model.Role) bool {
	allowedRoles, ok := operationRoles[operation]
	if !ok {
		return false
	}

	isInRoleList := slices.Contains(allowedRoles, role)

	return isInRoleList
}

func CheckOwnerOrAdmin(ctx context.Context, ownerId string) error {
	claims := model.ClaimsFromContext(ctx)
	if ownerId != claims.Id && claims.Role != model.ADMIN {
		return model.ErrNotExperimentOwner
	}
	return nil
}

var (
	AllRoles       = []model.Role{model.ADMIN, model.EXPERIMENTER, model.APPROVER, model.VIEWER}
	operationRoles = map[lottyV1.OperationName][]model.Role{
		// USER MANAGEMENT
		lottyV1.ListUsersOperation:        AllRoles,
		lottyV1.GetUserOperation:          AllRoles,
		lottyV1.GetApproverGroupOperation: AllRoles,
		lottyV1.CreateUserOperation:       {model.ADMIN},
		lottyV1.DeleteUserOperation:       {model.ADMIN},
		lottyV1.ChangeUserRoleOperation:   {model.ADMIN},
		lottyV1.SetApproverGroupOperation: {model.ADMIN},

		// FEATURES
		lottyV1.ListFeaturesOperation:   AllRoles,
		lottyV1.GetFeatureOperation:     AllRoles,
		lottyV1.CreateFeatureOperation:  {model.ADMIN, model.EXPERIMENTER},
		lottyV1.UpdateFeatureOperation:  {model.ADMIN},
		lottyV1.ArchiveFeatureOperation: {model.ADMIN},

		// EXPERIMENTS
		lottyV1.ListExperimentsOperation:    AllRoles,
		lottyV1.GetExperimentOperation:      AllRoles,
		lottyV1.GetApprovalStatusOperation:  AllRoles,
		lottyV1.CreateExperimentOperation:   {model.ADMIN, model.EXPERIMENTER},
		lottyV1.UpdateExperimentOperation:   {model.ADMIN, model.EXPERIMENTER},
		lottyV1.SubmitExperimentOperation:   {model.ADMIN, model.EXPERIMENTER},
		lottyV1.StartExperimentOperation:    {model.ADMIN, model.EXPERIMENTER},
		lottyV1.PauseExperimentOperation:    {model.ADMIN, model.EXPERIMENTER},
		lottyV1.ResumeExperimentOperation:   {model.ADMIN, model.EXPERIMENTER},
		lottyV1.StopExperimentOperation:     {model.ADMIN, model.EXPERIMENTER},
		lottyV1.ConcludeExperimentOperation: {model.ADMIN, model.EXPERIMENTER},
		lottyV1.ApproveExperimentOperation:  {model.ADMIN, model.APPROVER},
		lottyV1.RejectExperimentOperation:   {model.ADMIN, model.APPROVER},
		lottyV1.RequestChangesOperation:     {model.ADMIN, model.APPROVER},
		lottyV1.ReopenExperimentOperation:   {model.ADMIN, model.EXPERIMENTER},

		// EVENT LIBRARY
		lottyV1.EventLibraryGetOperation:      AllRoles,
		lottyV1.EventLibraryPostOperation:     {model.ADMIN, model.EXPERIMENTER},
		lottyV1.EventLibraryIDGetOperation:    AllRoles,
		lottyV1.EventLibraryIDDeleteOperation: {model.ADMIN, model.EXPERIMENTER},

		// METRICS
		lottyV1.ListMetricsOperation:   AllRoles,
		lottyV1.GetMetricOperation:     AllRoles,
		lottyV1.CreateMetricOperation:  {model.ADMIN, model.EXPERIMENTER},
		lottyV1.ArchiveMetricOperation: {model.ADMIN, model.EXPERIMENTER},
		lottyV1.UpdateMetricOperation:  {model.ADMIN, model.EXPERIMENTER},

		// REPORTING
		lottyV1.GetExperimentReportOperation:   AllRoles,
		lottyV1.GetExperimentTimelineOperation: AllRoles,
		lottyV1.GetAttributionDetailsOperation: AllRoles,

		// GUARDRAILS
		lottyV1.GetGuardrailStatusOperation:   AllRoles,
		lottyV1.GetGuardrailBreachesOperation: AllRoles,

		// EVENTS
		lottyV1.GetEventStatsOperation: AllRoles,

		// SYSTEM
		lottyV1.GetSystemStatsOperation: AllRoles,
		lottyV1.GetAuditLogOperation:    {model.ADMIN},
	}
)
