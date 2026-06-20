package postgres

import (
	"context"
	"fmt"
	"forma/internal/core/domain"
)

func (r *Repository) GetRequests(ctx context.Context) (requests []domain.Request, err error) {
	const op = "request.repository.SaveRequest"

	query := "SELECT * FROM requests"
	fileRows, err := r.poolPG.Query(ctx, query)
	if err != nil {
		return requests, fmt.Errorf("%s: %w", op, err)
	}
	defer fileRows.Close()

	for fileRows.Next() {
		var request domain.Request

		err = fileRows.Scan(
			&request.ID,
			&request.Username,
			&request.Email,
			&request.Description,
			&request.CreatedAt,
		)
		if err != nil {
			return requests, fmt.Errorf("%s: %w", op, err)
		}

		requests = append(requests, request)
	}

	return requests, nil
}
