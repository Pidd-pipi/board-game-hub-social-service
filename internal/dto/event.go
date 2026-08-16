package dto

import "time"

// CreateEventRequest is the payload for publishing an event.
type CreateEventRequest struct {
	Title           string    `json:"title" binding:"required,min=2,max=64"`
	Category        string    `json:"category" binding:"required"`
	StartTime       time.Time `json:"start_time" binding:"required"`
	SignupDeadline  time.Time `json:"signup_deadline" binding:"required"`
	MaxParticipants int       `json:"max_participants" binding:"required,gte=2"`
	Description     string    `json:"description"`
}

// ScoreRequest is the payload for recording a score/medal for a participant.
type ScoreRequest struct {
	UserID string  `json:"user_id" binding:"required"`
	Score  float64 `json:"score" binding:"gte=0"`
	Medal  string  `json:"medal"`
}
