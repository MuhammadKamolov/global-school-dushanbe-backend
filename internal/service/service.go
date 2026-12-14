package service

import (
	"global/internal/repository"
	"global/internal/service/inquiry"
	"global/pkg/telegram"
)

type Services struct {
	Inquiry *inquiry.Service
}

func New(repos *repository.Repositories, tg *telegram.Client) *Services {
	inquiryService := inquiry.New(repos.Inquiry, tg)

	return &Services{
		Inquiry: inquiryService,
	}
}
