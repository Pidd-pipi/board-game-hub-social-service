package model

import "time"

// EventRegistration is a player's signup for an event.
type EventRegistration struct {
	UserID   string    `bson:"user_id" json:"user_id"`
	Nickname string    `bson:"nickname" json:"nickname"`
	Group    string    `bson:"group" json:"group"`
	Score    float64   `bson:"score" json:"score"`
	Medal    string    `bson:"medal" json:"medal"`
	JoinedAt time.Time `bson:"joined_at" json:"joined_at"`
}

// Event is a tournament or themed activity published by the store.
type Event struct {
	ID              string               `bson:"_id" json:"id"`
	Title           string               `bson:"title" json:"title"`
	Category        string               `bson:"category" json:"category"`
	StartTime       time.Time            `bson:"start_time" json:"start_time"`
	SignupDeadline  time.Time            `bson:"signup_deadline" json:"signup_deadline"`
	MaxParticipants int                  `bson:"max_participants" json:"max_participants"`
	Description     string               `bson:"description" json:"description"`
	Medal           string               `bson:"medal" json:"medal"`
	Registrations   []EventRegistration  `bson:"registrations" json:"registrations"`
	CreatedAt       time.Time            `bson:"created_at" json:"created_at"`
}
