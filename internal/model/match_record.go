package model

import "time"

// MatchRecord records one round outcome for win-rate and popularity stats.
type MatchRecord struct {
	ID            string    `bson:"_id" json:"id"`
	SessionID     string    `bson:"session_id" json:"session_id"`
	BoardGameID   string    `bson:"board_game_id" json:"board_game_id"`
	WinnerUserID  string    `bson:"winner_user_id" json:"winner_user_id"`
	DurationMinutes int     `bson:"duration_minutes" json:"duration_minutes"`
	Result        string    `bson:"result" json:"result"`
	CreatedAt     time.Time `bson:"created_at" json:"created_at"`
}
