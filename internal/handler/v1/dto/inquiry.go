package dto

import (
	"global/internal/models"
	"time"
)

type CreateInquiryRequest struct {
	ParentName string `json:"parent_name"`
	Phone      string `json:"phone"`
	ChildGrade string `json:"child_grade"`
}

func (req CreateInquiryRequest) ToInput() models.CreateInquiryInput {
	return models.CreateInquiryInput{
		ParentName: req.ParentName,
		Phone:      req.Phone,
		ChildGrade: req.ChildGrade,
	}
}

type InquiryResponse struct {
	ID         int64     `json:"id"`
	ParentName string    `json:"parent_name"`
	Phone      string    `json:"phone"`
	ChildGrade string    `json:"child_grade"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

func NewInquiryResponse(i *models.Inquiry) InquiryResponse {
	return InquiryResponse{
		ID:         i.ID,
		ParentName: i.ParentName,
		Phone:      i.Phone,
		ChildGrade: i.ChildGrade,
		Status:     i.Status,
		CreatedAt:  i.CreatedAt,
	}
}
