package postgres

import (
	"context"
	"fmt"
)

func (r *Repository) SaveRequest(ctx context.Context, username, email, description string) error {
	const op = "request.repository.SaveRequest"

	query := "INSERT INTO requests (username, email, description) VALUES ($1, $2, $3)"
	_, err := r.poolPG.Exec(ctx, query, username, email, description)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
