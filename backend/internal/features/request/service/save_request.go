package service

import (
	"context"
	"fmt"
)

func (s *Service) SaveRequest(ctx context.Context, username, email, description string) error {
	const op = "request.service.SaveRequest"

	err := s.repo.SaveRequest(ctx, username, email, description)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
