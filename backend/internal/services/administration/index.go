package administration

import (
	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/repositories"
)

type Service struct {
	DummyHash             string
	RequestFingerprintKey []byte
	Store                 *repositories.StaffStore
	Config                configs.StaffConfig
	Emails                jobs.EmailSender
	Cache                 *redis.Client
}

type Principal struct {
	ID          string   `json:"id"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
}

func (p Principal) Has(permission string) bool {
	for _, assigned := range p.Permissions {
		if assigned == permission {
			return true
		}
	}
	return false
}
