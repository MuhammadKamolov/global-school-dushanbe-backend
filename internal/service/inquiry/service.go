package inquiry

import (
	"context"
	"fmt"
	"global/internal/models"
	"strings"
)

type Service struct {
	repo repository
}

func New(repo repository) *Service {
	return &Service{repo: repo}
}

type repository interface {
	Create(ctx context.Context, in models.CreateInquiryInput) (*models.Inquiry, error)
}

func (s *Service) Create(ctx context.Context, in models.CreateInquiryInput) (*models.Inquiry, error) {
	normalized := normalize(in)

	if normalized.ParentName == "" {
		return nil, fmt.Errorf("%w: parent name is required", models.ErrInvalidInput)
	}

	if normalized.Phone == "" {
		return nil, fmt.Errorf("%w: phone number is required", models.ErrInvalidInput)
	}

	inquiry, err := s.repo.Create(ctx, normalized)
	if err != nil {
		return nil, err
	}

	return inquiry, nil
}

func normalize(in models.CreateInquiryInput) models.CreateInquiryInput {
	parentName := strings.TrimSpace(in.ParentName)
	childGrade := strings.TrimSpace(in.ChildGrade)
	phone := strings.TrimSpace(in.Phone)
	source := strings.TrimSpace(in.Source)

	if source == "" {
		source = models.InquirySourceWebsite
	}

	replacer := strings.NewReplacer(
		" ", "",
		"(", "",
		")", "",
		"-", "",
	)

	cleanedPhone := replacer.Replace(phone)

	return models.CreateInquiryInput{
		ParentName: parentName,
		ChildGrade: childGrade,
		Phone:      cleanedPhone,
		Source:     source,
	}
}
