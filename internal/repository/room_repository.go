package repository

import (
	"context"

	"github.com/lp/boardgame-hub/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// RoomRepository persists booth (包厢) documents.
type RoomRepository struct {
	coll *mongo.Collection
}

// NewRoomRepository builds a RoomRepository.
func NewRoomRepository(db *mongo.Database) *RoomRepository {
	return &RoomRepository{coll: collection(db, CollectionRooms)}
}

// Create inserts a new room.
func (r *RoomRepository) Create(ctx context.Context, room *model.Room) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.InsertOne(c, room)
		return err
	})
}

// FindByID returns a room by id.
func (r *RoomRepository) FindByID(ctx context.Context, id string) (*model.Room, error) {
	var room model.Room
	err := withTimeout(ctx, func(c context.Context) error {
		return r.coll.FindOne(c, bson.M{"_id": id}).Decode(&room)
	})
	if err != nil {
		return nil, normalizeError(err)
	}
	return &room, nil
}

// List returns all rooms.
func (r *RoomRepository) List(ctx context.Context) ([]model.Room, error) {
	var rooms []model.Room
	err := withTimeout(ctx, func(c context.Context) error {
		cur, err := r.coll.Find(c, bson.M{}, options.Find().SetSort(bson.M{"created_at": 1}))
		if err != nil {
			return err
		}
		defer cur.Close(c)
		return cur.All(c, &rooms)
	})
	return rooms, err
}
