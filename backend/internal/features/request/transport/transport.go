package transport

import (
	"context"
	"forma/internal/core/domain"

	"github.com/go-playground/validator/v10"
)

type Service interface {
	SaveRequest(ctx context.Context, username, email, description string) error
	GetRequests(ctx context.Context) ([]domain.Request, error)
}

type Handler struct {
	service   Service
	validator *validator.Validate
}

func New(service Service, validator *validator.Validate) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}
