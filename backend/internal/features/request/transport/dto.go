package transport

import (
	"forma/internal/core/domain"
	"forma/internal/pkg/api/response"
)

type request struct {
	Username    string `json:"username" validate:"required,max=255"`
	Email       string `json:"email" validate:"email,required,max=255"`
	Description string `json:"description" validate:"required,max=4095"`
}

type SaveRequestResponse struct {
	response.Response
	Request domain.Request
}

type GetRequestsResponse struct {
	response.Response
	Requests []domain.Request `json:"requests"`
}

func CreateSaveRequestResponse(response response.Response, request domain.Request) *SaveRequestResponse {
	return &SaveRequestResponse{
		Response: response,
		Request:  request,
	}
}

func CreateGetRequestsResponse(response response.Response, requests []domain.Request) *GetRequestsResponse {
	return &GetRequestsResponse{
		Response: response,
		Requests: requests,
	}
}
