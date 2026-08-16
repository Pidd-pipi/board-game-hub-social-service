package dto

// CreateMatchRecordRequest is the payload for recording one round result.
type CreateMatchRecordRequest struct {
	SessionID      string `json:"session_id" binding:"required"`
	BoardGameID    string `json:"board_game_id" binding:"required"`
	WinnerUserID   string `json:"winner_user_id" binding:"required"`
	DurationMinutes int   `json:"duration_minutes" binding:"gte=1"`
	Result         string `json:"result" binding:"required"`
}
