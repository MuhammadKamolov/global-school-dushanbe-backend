package models

import "time"

type Inquiry struct {
	ID         int64
	ParentName string
	Phone      string
	ChildGrade string
	Source     string
	Status     string
	AdminNote  string
	CreatedAt  time.Time
}

type CreateInquiryInput struct {
	ParentName string
	Phone      string
	ChildGrade string
	Source     string
}

const InquirySourceWebsite = "website"
