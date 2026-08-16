package dto

import "time"

// CreateGameSessionRequest is the payload for hosting a new session.
type CreateGameSessionRequest struct {
	BoardGameID string    `json:"board_game_id" binding:"required"`
	RoomID      string    `json:"room_id" binding:"required"`
	StartTime   time.Time `json:"start_time" binding:"required"`
	MaxPlayers  int       `json:"max_players" binding:"required,gte=2,lte=20"`
}

// ListGameSessionQuery adds game and status filtering.
type ListGameSessionQuery struct {
	PageQuery
	BoardGameID string `form:"board_game_id"`
	Status      string `form:"status"`
}
