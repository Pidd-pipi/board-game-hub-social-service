package repository

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// indexSpec declares one collection index created on startup.
type indexSpec struct {
	collection string
	keys       bson.D
	unique     bool
	name       string
}

// EnsureIndexes creates the indexes required for data integrity:
// unique phone, unique session_id match records and booking overlap lookups.
// MongoDB standalone does not support multi-document transactions, so these
// indexes (combined with atomic $inc/$push filters in repositories) provide
// the uniqueness and idempotency guarantees.
func EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	specs := []indexSpec{
		{
			collection: CollectionUsers,
			keys:       bson.D{{Key: "phone", Value: 1}},
			unique:     true,
			name:       "uniq_users_phone",
		},
		{
			collection: CollectionMatchRecords,
			keys:       bson.D{{Key: "session_id", Value: 1}},
			unique:     true,
			name:       "uniq_match_records_session_id",
		},
		{
			collection: CollectionRoomBookings,
			keys:       bson.D{{Key: "room_id", Value: 1}, {Key: "status", Value: 1}, {Key: "start_time", Value: 1}, {Key: "end_time", Value: 1}},
			unique:     false,
			name:       "idx_room_bookings_overlap",
		},
		{
			collection: CollectionRechargeRecords,
			keys:       bson.D{{Key: "user_id", Value: 1}, {Key: "created_at", Value: -1}},
			unique:     false,
			name:       "idx_recharge_records_user_created",
		},
	}
	for _, spec := range specs {
		_, err := db.Collection(spec.collection).Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys:    spec.keys,
			Options: options.Index().SetUnique(spec.unique).SetName(spec.name),
		})
		if err != nil {
			return fmt.Errorf("ensure index %s on %s: %w", spec.name, spec.collection, err)
		}
	}
	return nil
}
