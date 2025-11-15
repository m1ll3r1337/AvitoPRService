package service

import (
	"context"

	"go.uber.org/zap"
)

type HealthRepository interface {
	Ping(ctx context.Context) error
}
type HealthService struct {
	logger *zap.Logger
	repo   HealthRepository
}

func NewHealthService(logger *zap.Logger, repo HealthRepository) *HealthService {
	return &HealthService{
		logger: logger,
		repo:   repo,
	}
}

func (h HealthService) CheckDB(ctx context.Context) error {
	return h.repo.Ping(ctx)
}
