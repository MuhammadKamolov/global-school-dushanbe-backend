package inquiry

import (
	"context"
	"fmt"
	"global/internal/models"
	"log/slog"
	"strings"
	"time"

	"github.com/nyaruka/phonenumbers"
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

var allowedRegions = map[string]bool{
	"TJ": true,
	"RU": true,
	"KZ": true,
	"UZ": true,
	"KG": true,
	"TM": true,
	"AZ": true,
	"AM": true,
	"BY": true,
	"MD": true,
}

var gradeLabels = map[string]string{
	"kindergarten": "Детский сад",
	"primary":      "Начальная школа",
	"middle":       "Средняя школа",
	"high":         "Старшая школа",
}

func (s *Service) Create(ctx context.Context, in models.CreateInquiryInput) (*models.Inquiry, error) {
	normalized := normalize(in)

	if normalized.ParentName == "" {
		return nil, fmt.Errorf("%w: parent name is required", models.ErrInvalidInput)
	}

	if normalized.Phone == "" {
		return nil, fmt.Errorf("%w: phone number is required", models.ErrInvalidInput)
	}

	validatedPhone, err := validatePhone(normalized.Phone)
	if err != nil {
		return nil, err
	}

	normalized.Phone = validatedPhone

	if normalized.ChildGrade != "" {
		if _, ok := gradeLabels[normalized.ChildGrade]; !ok {
			return nil, fmt.Errorf("%w: unknown child grade", models.ErrInvalidInput)
		}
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

	return models.CreateInquiryInput{
		ParentName: parentName,
		ChildGrade: childGrade,
		Phone:      phone,
		Source:     source,
	}
}

func formatMessage(inq *models.Inquiry) string {
	grade := inq.ChildGrade
	if grade == "" {
		grade = "не указан"
	} else {
		grade = gradeLabels[grade]
	}

	return fmt.Sprintf("Новая заявка #%d\n\nИмя: %s\nТелефон: %s\nКласс: %s",
		inq.ID, inq.ParentName, inq.Phone, grade)
}

func validatePhone(raw string) (string, error) {
	num, err := phonenumbers.Parse(raw, "TJ")
	if err != nil {
		return "", models.ErrInvalidPhone
	}

	if !phonenumbers.IsValidNumber(num) {
		return "", models.ErrInvalidPhone
	}

	region := phonenumbers.GetRegionCodeForNumber(num)

	if !allowedRegions[region] {
		return "", models.ErrUnsupportedRegion
	}

	return phonenumbers.Format(num, phonenumbers.E164), nil
}
