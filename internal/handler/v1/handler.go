package v1

import "global/internal/service"

type Handler struct {
	services *service.Services
}

func New(services *service.Services) *Handler {
	return &Handler{services: services}
}
