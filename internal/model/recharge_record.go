package model

import "time"

// RechargeRecord records a member balance top-up.
type RechargeRecord struct {
	ID        string    `bson:"_id" json:"id"`
	UserID    string    `bson:"user_id" json:"user_id"`
	Amount    float64   `bson:"amount" json:"amount"`
	Points    int       `bson:"points" json:"points"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}
