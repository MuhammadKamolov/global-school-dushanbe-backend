package response

import (
	"encoding/json"
	"errors"
	"global/internal/models"
	"log/slog"
	"net/http"
)

type envelope struct {
	Data any `json:"data"`
}

type errorBody struct {
	Error string `json:"error"`
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")

	body, err := json.Marshal(v)
	if err != nil {
		slog.Error("marshal response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"internal server error"}`))
		return
	}

	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func JSON(w http.ResponseWriter, status int, data any) {
	write(w, status, envelope{Data: data})
}

func Error(w http.ResponseWriter, status int, message string) {
	write(w, status, errorBody{Error: message})
}

func ServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrEmailTaken):
		Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, models.ErrNotFound):
		Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, models.ErrInvalidCredentials):
		Error(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, models.ErrInvalidInput):
		Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrInvalidToken):
		Error(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, models.ErrForbidden):
		Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, models.ErrInvalidPhone):
		Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrUnsupportedRegion):
		Error(w, http.StatusBadRequest, err.Error())
	default:
		slog.Error("unexpected service error", "error", err)
		Error(w, http.StatusInternalServerError, "internal server error")
	}
}
