package models

import "time"

type Election struct {
	ID          int64
	Title       string
	Description string
	Status      string
	StartsAt    time.Time
	EndsAt      time.Time
	CreatedAt   time.Time
}

type Candidate struct {
	ID         int64
	ElectionID int64
	UserID     int64
	FullName   string
	Grade      string
	Slogan     string
	Manifesto  string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Vote struct {
	ID          int64
	ElectionID  int64
	CandidateID int64
	UserID      int64
	CreatedAt   time.Time
}
