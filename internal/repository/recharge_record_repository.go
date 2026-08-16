package repository

import (
	"context"

	"github.com/lp/boardgame-hub/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// RechargeRecordRepository persists balance top-up documents.
type RechargeRecordRepository struct {
	coll *mongo.Collection
}

// NewRechargeRecordRepository builds a RechargeRecordRepository.
func NewRechargeRecordRepository(db *mongo.Database) *RechargeRecordRepository {
	return &RechargeRecordRepository{coll: collection(db, CollectionRechargeRecords)}
}

// Create inserts a new recharge record.
func (r *RechargeRecordRepository) Create(ctx context.Context, rec *model.RechargeRecord) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.InsertOne(c, rec)
		return err
	})
}

// ListByUser returns recharge records of one user.
func (r *RechargeRecordRepository) ListByUser(ctx context.Context, userID string) ([]model.RechargeRecord, error) {
	var records []model.RechargeRecord
	err := withTimeout(ctx, func(c context.Context) error {
		cur, err := r.coll.Find(c, bson.M{"user_id": userID}, options.Find().SetSort(bson.M{"created_at": -1}))
		if err != nil {
			return err
		}
		defer cur.Close(c)
		return cur.All(c, &records)
	})
	return records, err
}
