// Package model defines the MongoDB document structures for boardgame-hub.
package model

import "time"

// User represents a registered member (player/staff/admin) of the board game bar.
type User struct {
	ID           string    `bson:"_id" json:"id"`
	Phone        string    `bson:"phone" json:"phone"`
	PasswordHash string    `bson:"password_hash" json:"-"`
	Nickname     string    `bson:"nickname" json:"nickname"`
	Avatar       string    `bson:"avatar" json:"avatar"`
	Role         string    `bson:"role" json:"role"`
	Balance      float64   `bson:"balance" json:"balance"`
	Points       int       `bson:"points" json:"points"`
	CreatedAt    time.Time `bson:"created_at" json:"created_at"`
}
