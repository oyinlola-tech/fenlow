package queries

import (
	"context"
	"time"

	"fenlow/backend/internal/constants"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration"
)

type SystemHealth struct {
	RedisConnected bool  `json:"redisConnected"`
	Available      int64 `json:"available"`
	Running        int64 `json:"running"`
	Retryable      int64 `json:"retryable"`
	Discarded      int64 `json:"discarded"`
}

func GetSystemHealth(ctx context.Context, service *administration.Service, principal administration.Principal) (SystemHealth, error) {
	if !principal.Has(constants.OperationsRead) {
		return SystemHealth{}, appErrors.ErrForbidden
	}
	counts, err := service.Store.Queries.GetWorkerCounts(ctx)
	if err != nil {
		return SystemHealth{}, err
	}
	result := SystemHealth{Available: counts.Available, Running: counts.Running,
		Retryable: counts.Retryable, Discarded: counts.Discarded}
	if service.Cache != nil {
		ping, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		result.RedisConnected = service.Cache.Ping(ping).Err() == nil
	}
	return result, nil
}
