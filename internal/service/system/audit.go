package system

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) GetAuditLog(ctx context.Context, experimentId, action *string, hours int) ([]*model.AuditEntry, error) {
	return s.experimentsRepository.GetAuditEntries(ctx, experimentId, action, hours)
}
