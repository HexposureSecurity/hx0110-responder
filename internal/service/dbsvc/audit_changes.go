package dbsvc

import (
	"context"

	"github.com/nt0xa/sonar/internal/service"
)

func (s *Service) AuditChanges(ctx context.Context, in service.AuditChangesInput) (*service.AuditChangesOutput, error) {
	c, ok := service.CallerFrom(ctx)
	if !ok {
		return nil, service.Unauthorized()
	}
	if !c.CanReadAuditChanges() {
		return nil, service.Forbiddenf("audit access required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}

	rows, err := s.db.AuditChanges(ctx, in.After, in.Limit+1)
	if err != nil {
		return nil, err
	}
	out := &service.AuditChangesOutput{NextAfter: in.After, HasMore: int64(len(rows)) > in.Limit}
	if out.HasMore {
		rows = rows[:in.Limit]
	}
	out.Items = make([]service.AuditChange, len(rows))
	for i, r := range rows {
		out.Items[i] = service.AuditChange{
			ID:           r.ID,
			UUID:         r.UUID.String(),
			CreatedAt:    r.CreatedAt,
			Action:       service.AuditAction(r.Action),
			ResourceType: service.AuditResourceType(r.ResourceType),
			Source:       service.AuditSource(r.Source),
			ActorName:    r.ActorName,
			UserName:     r.UserName,
		}
		out.NextAfter = r.ID
	}
	return out, nil
}
