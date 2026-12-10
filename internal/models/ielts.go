package models

import "time"

type IELTSResult struct {
	ID             int64
	UserID         int64
	StudentName    string
	Grade          string
	ExamDate       time.Time
	OverallScore   float64
	ListeningScore float64
	ReadingScore   float64
	WritingScore   float64
	SpeakingScore  float64
	IsWinner       bool
	IsPublished    bool
	CreatedAt      time.Time
}
