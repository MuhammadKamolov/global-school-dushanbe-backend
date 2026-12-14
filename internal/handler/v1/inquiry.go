package v1

import (
	"encoding/json"
	"global/internal/handler/response"
	"global/internal/handler/v1/dto"
	"global/internal/models"
	"net/http"
)

func (h *Handler) CreateInquiry(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req dto.CreateInquiryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	in := req.ToInput()
	in.Source = models.InquirySourceWebsite

	inquiry, err := h.services.Inquiry.Create(r.Context(), in)
	if err != nil {
		response.ServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, dto.NewInquiryResponse(inquiry))
}
