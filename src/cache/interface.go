package cache

import (
	"context"

	"semantic-cache/src/models"
)

// ServiceInterface defines the interface for the cache service
type ServiceInterface interface {
	ProcessRequest(ctx context.Context, req models.CacheRequest) (*models.CacheResponse, error)
	HealthCheck(ctx context.Context) (bool, bool)
}
