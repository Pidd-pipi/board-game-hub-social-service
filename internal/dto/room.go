package dto

// CreateRoomRequest is the payload for adding a booth.
type CreateRoomRequest struct {
	Name         string   `json:"name" binding:"required,min=1,max=64"`
	Capacity     int      `json:"capacity" binding:"required,gte=1"`
	Facilities   []string `json:"facilities"`
	PricePerHour float64  `json:"price_per_hour" binding:"gte=0"`
	Description  string   `json:"description"`
}
