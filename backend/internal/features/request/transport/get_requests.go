package transport

import (
	"forma/internal/pkg/api/response"
	"net/http"

	"github.com/go-chi/render"
)

func (h *Handler) GetRequests(w http.ResponseWriter, r *http.Request) {
	const op = "request.transport.SaveRequest"

	requests, err := h.service.GetRequests(r.Context())
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, response.Error("failed to get requests"))
		return
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, CreateGetRequestsResponse(response.OK(), requests))
}
