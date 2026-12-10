package models

import "time"

type Article struct {
	ID           int64
	AuthorID     int64
	Title        string
	Slug         string
	Excerpt      string
	Content      string
	CoverURL     string
	Category     string
	Status       string
	RejectReason string
	PublishedAt  *time.Time
	CreatedAt    time.Time
}
