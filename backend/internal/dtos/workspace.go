package dtos

import (
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/dbgen"
)

type Workspace struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Role        string    `json:"role"`
	TrialEndsAt time.Time `json:"trialEndsAt"`
	CreatedAt   time.Time `json:"createdAt"`
}

func WorkspaceFrom(row dbgen.Workspace, role string) Workspace {
	return Workspace{ID: row.ID, Name: row.Name, Role: role, TrialEndsAt: row.TrialEndsAt, CreatedAt: row.CreatedAt}
}
