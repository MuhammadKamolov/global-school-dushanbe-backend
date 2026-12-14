package handler

import (
	"global/internal/handler/response"
	v1 "global/internal/handler/v1"
	"global/internal/service"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(services *service.Services) http.Handler {
	h := v1.New(services)
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/inquiries", func(r chi.Router) {
			r.Post("/", h.CreateInquiry)
		})
	})

	return r
}
