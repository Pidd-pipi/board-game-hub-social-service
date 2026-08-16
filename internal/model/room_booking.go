package model

import "time"

// RoomBooking is a reservation of a booth by a member.
type RoomBooking struct {
	ID        string    `bson:"_id" json:"id"`
	UserID    string    `bson:"user_id" json:"user_id"`
	RoomID    string    `bson:"room_id" json:"room_id"`
	StartTime time.Time `bson:"start_time" json:"start_time"`
	EndTime   time.Time `bson:"end_time" json:"end_time"`
	Status    string    `bson:"status" json:"status"`
	TotalFee  float64   `bson:"total_fee" json:"total_fee"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}
