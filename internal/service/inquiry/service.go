package inquiry

import (
	"context"
	"fmt"
	"global/internal/models"
	"log/slog"
	"strings"
	"time"
)

type Service struct {
	repo     repository
	notifier notifier
}

func New(repo repository, notifier notifier) *Service {
	return &Service{
		repo:     repo,
		notifier: notifier,
	}
}

type repository interface {
	Create(ctx context.Context, in models.CreateInquiryInput) (*models.Inquiry, error)
}

type notifier interface {
	SendMessage(ctx context.Context, text string) error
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

	go s.notify(inquiry)

	return inquiry, nil
}

func (s *Service) notify(inq *models.Inquiry) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	text := formatMessage(inq)

	if err := s.notifier.SendMessage(ctx, text); err != nil {
		slog.Error("notify new inquiry", "error", err, "inquiry_id", inq.ID)
		return
	}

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

func formatMessage(inq *models.Inquiry) string {
	grade := inq.ChildGrade
	if grade == "" {
		grade = "не указан"
	}

	return fmt.Sprintf("Новая заявка #%d\n\nИмя: %s\nТелефон: %s\nКласс: %s",
		inq.ID, inq.ParentName, inq.Phone, grade)
}
