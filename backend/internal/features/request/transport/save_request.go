package transport

import (
	"errors"
	"forma/internal/pkg/api/response"
	"io"
	"net/http"

	"github.com/go-chi/render"
)

func (h *Handler) SaveRequest(w http.ResponseWriter, r *http.Request) {
	const op = "request.transport.SaveRequest"

	var req request

	err := render.DecodeJSON(r.Body, &req)
	if errors.Is(err, io.EOF) {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, response.Error("request is empty"))
		return
	}
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, response.Error("failed to decode request"))
		return
	}

	err = h.validator.Struct(req)
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, response.Error("invalid input data"))
		return
	}

	err = h.service.SaveRequest(r.Context(), req.Username, req.Email, req.Description)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, response.Error("failed to add request"))
		return
	}

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, response.OK())
}
