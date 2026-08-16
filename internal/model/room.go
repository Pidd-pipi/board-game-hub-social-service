package model

import "time"

// Room is a private booth (包厢) in the board game bar.
type Room struct {
	ID          string    `bson:"_id" json:"id"`
	Name        string    `bson:"name" json:"name"`
	Capacity    int       `bson:"capacity" json:"capacity"`
	Facilities  []string  `bson:"facilities" json:"facilities"`
	PricePerHour float64  `bson:"price_per_hour" json:"price_per_hour"`
	Description string    `bson:"description" json:"description"`
	Status      string    `bson:"status" json:"status"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
}
