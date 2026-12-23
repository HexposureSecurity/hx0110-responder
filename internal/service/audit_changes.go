package service

import (
	"context"
	"time"
)

// AuditChanges exposes only administrative metadata to integration clients.
type AuditChanges interface {
	AuditChanges(context.Context, AuditChangesInput) (*AuditChangesOutput, error)
}

type AuditChangesInput struct {
	After int64
	Limit int64
}

func (in AuditChangesInput) Validate() error {
	if in.After < 0 || in.Limit < 1 || in.Limit > 200 {
		return BadRequestf("after must be non-negative and limit must be between 1 and 200")
	}
	return nil
}

type AuditChange struct {
	ID           int64             `json:"id,string"`
	UUID         string            `json:"uuid"`
	CreatedAt    time.Time         `json:"createdAt"`
	Action       AuditAction       `json:"action"`
	ResourceType AuditResourceType `json:"resourceType"`
	Source       AuditSource       `json:"source"`
	ActorName    string            `json:"actorName"`
	UserName     string            `json:"userName,omitempty"`
}

type AuditChangesOutput struct {
	Items     []AuditChange `json:"items"`
	NextAfter int64         `json:"nextAfter,string"`
	HasMore   bool          `json:"hasMore"`
}
