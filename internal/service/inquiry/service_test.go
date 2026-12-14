package inquiry

import (
	"context"
	"testing"

	"global/internal/models"
)

// fakeRepo — подделка склада: запоминает, что ему дали
type fakeRepo struct {
	got models.CreateInquiryInput
}

type fakeNotifier struct{}

func (fakeNotifier) SendMessage(ctx context.Context, text string) error {
	return nil
}

func (f *fakeRepo) Create(ctx context.Context, in models.CreateInquiryInput) (*models.Inquiry, error) {
	f.got = in
	return &models.Inquiry{ID: 1}, nil
}

func TestCreate_DefaultSource(t *testing.T) {
	repo := &fakeRepo{}
	svc := New(repo, fakeNotifier{})

	_, err := svc.Create(context.Background(), models.CreateInquiryInput{
		ParentName: "  Ali  ",
		Phone:      "+992900000000",
		Source:     "     ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.got.ParentName != "Ali" {
		t.Errorf("parent name = %q, want %q", repo.got.ParentName, "Ali")
	}
	if repo.got.Source != "website" {
		t.Errorf("source = %q, want %q", repo.got.Source, "website")
	}
}
