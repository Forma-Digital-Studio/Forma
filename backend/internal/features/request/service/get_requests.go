package service

import (
	"context"
	"fmt"
	"forma/internal/core/domain"
)

func (s *Service) GetRequests(ctx context.Context) (requests []domain.Request, err error) {
	const op = "request.service.SaveRequest"

	requests, err = s.repo.GetRequests(ctx)
	if err != nil {
		return requests, fmt.Errorf("%s: %w", op, err)
	}

	return requests, nil
}
