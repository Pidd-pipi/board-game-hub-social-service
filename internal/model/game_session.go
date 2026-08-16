package model

import "time"

// SessionPlayer is a participant of a game session.
type SessionPlayer struct {
	UserID    string    `bson:"user_id" json:"user_id"`
	Nickname  string    `bson:"nickname" json:"nickname"`
	JoinedAt  time.Time `bson:"joined_at" json:"joined_at"`
}

// GameSession is a "组局拼车" session hosted by a player.
type GameSession struct {
	ID          string          `bson:"_id" json:"id"`
	HostID      string          `bson:"host_id" json:"host_id"`
	BoardGameID string          `bson:"board_game_id" json:"board_game_id"`
	RoomID      string          `bson:"room_id" json:"room_id"`
	StartTime   time.Time       `bson:"start_time" json:"start_time"`
	MaxPlayers  int             `bson:"max_players" json:"max_players"`
	Status      string          `bson:"status" json:"status"`
	Players     []SessionPlayer `bson:"players" json:"players"`
	CreatedAt   time.Time       `bson:"created_at" json:"created_at"`
}
