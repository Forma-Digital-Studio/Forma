package service

import (
	"context"
	"forma/internal/core/domain"
)

type RequestRepo interface {
	SaveRequest(ctx context.Context, username, email, description string) error
	GetRequests(ctx context.Context) ([]domain.Request, error)
}

type Service struct {
	repo RequestRepo
}

func New(repo RequestRepo) *Service {
	return &Service{
		repo: repo,
	}
}
