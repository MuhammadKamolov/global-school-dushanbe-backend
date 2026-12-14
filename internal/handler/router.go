package handler

import (
	"global/internal/handler/response"
	v1 "global/internal/handler/v1"
	"global/internal/service"
	"net/http"
)

func NewRouter(services *service.Services) http.Handler {
	h := v1.New(services)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /api/v1/inquiries", h.CreateInquiry)

	return mux
}
