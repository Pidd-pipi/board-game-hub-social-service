package dto

import "time"

// CreateRoomBookingRequest is the booth reservation payload.
type CreateRoomBookingRequest struct {
	RoomID    string    `json:"room_id" binding:"required"`
	StartTime time.Time `json:"start_time" binding:"required"`
	EndTime   time.Time `json:"end_time" binding:"required"`
}
