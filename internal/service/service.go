package service

import (
	"global/internal/repository"
	"global/internal/service/inquiry"
)

type Services struct {
	Inquiry *inquiry.Service
}

func New(repos *repository.Repositories) *Services {
	inquiryService := inquiry.New(repos.Inquiry)

	return &Services{
		Inquiry: inquiryService,
	}
}
