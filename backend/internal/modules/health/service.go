package health

import (
	"context"
	"errors"
	"time"

	"backend/internal/config"
)

type Service interface {
	GetHealth(ctx context.Context) (HealthStatus, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetHealth(ctx context.Context) (HealthStatus, error) {
	status := HealthStatus{
		Status:    "ok",
		App:       config.Envs.AppName,
		Version:   config.Envs.AppVersion,
		Env:       config.Envs.AppEnv,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	if err := s.repo.CheckDB(ctx); err != nil {
		status.Status = "down"
		return status, errors.New("database connection failed")
	}

	return status, nil
}
