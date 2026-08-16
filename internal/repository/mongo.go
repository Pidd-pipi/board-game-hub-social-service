// Package repository implements the mongo-driver repository layer.
package repository

import (
	"context"
	"errors"
	"time"

	"github.com/lp/boardgame-hub/internal/util"
	"go.mongodb.org/mongo-driver/mongo"
)

// normalizeError converts mongo errors into sentinel repository errors.
func normalizeError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, mongo.ErrNoDocuments) {
		return util.ErrNotFound
	}
	if mongo.IsDuplicateKeyError(err) {
		return util.ErrConflict
	}
	return err
}

// normalizeWriteError maps write errors such as duplicate keys to sentinels.
func normalizeWriteError(err error) error {
	if err == nil {
		return nil
	}
	if mongo.IsDuplicateKeyError(err) {
		return util.ErrConflict
	}
	return err
}

// collection returns the named collection from the database.
func collection(db *mongo.Database, name string) *mongo.Collection {
	return db.Collection(name)
}

// CollectionName constants keep collection names in one place.
const (
	CollectionUsers              = "users"
	CollectionBoardGames         = "board_games"
	CollectionGameSessions       = "game_sessions"
	CollectionRooms              = "rooms"
	CollectionRoomBookings       = "room_bookings"
	CollectionMatchRecords       = "match_records"
	CollectionEvents             = "events"
	CollectionEventRegistrations = "event_registrations"
	CollectionRechargeRecords    = "recharge_records"
)

// withTimeout wraps an operation with a default timeout.
func withTimeout(parent context.Context, fn func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(parent, defaultTimeout)
	defer cancel()
	return fn(ctx)
}

const defaultTimeout = 10 * time.Second
