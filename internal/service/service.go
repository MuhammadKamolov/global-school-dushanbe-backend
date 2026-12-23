package service

import (
	"global/internal/repository"
	"global/internal/service/auth"
	"global/internal/service/inquiry"
	"global/pkg/telegram"
)

type Services struct {
	Inquiry *inquiry.Service
	Auth    *auth.Service
}

func New(repos *repository.Repositories, tg *telegram.Client) *Services {
	inquiryService := inquiry.New(repos.Inquiry, tg)
	authService := auth.New(repos.User, repos.Session)

	return &Services{
		Inquiry: inquiryService,
		Auth:    authService,
	}
}
