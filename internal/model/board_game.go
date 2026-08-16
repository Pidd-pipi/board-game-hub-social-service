package model

import "time"

// BoardGame is a board game kept in the store library.
type BoardGame struct {
	ID              string    `bson:"_id" json:"id"`
	Name            string    `bson:"name" json:"name"`
	Category        string    `bson:"category" json:"category"`
	MinPlayers      int       `bson:"min_players" json:"min_players"`
	MaxPlayers      int       `bson:"max_players" json:"max_players"`
	DurationMinutes int       `bson:"duration_minutes" json:"duration_minutes"`
	Difficulty      string    `bson:"difficulty" json:"difficulty"`
	Description     string    `bson:"description" json:"description"`
	CoverURL        string    `bson:"cover_url" json:"cover_url"`
	Stock           int       `bson:"stock" json:"stock"`
	CreatedAt       time.Time `bson:"created_at" json:"created_at"`
}
