package repository

import (
	"context"

	"github.com/lp/boardgame-hub/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MatchRecordRepository persists match outcome documents.
type MatchRecordRepository struct {
	coll *mongo.Collection
}

// NewMatchRecordRepository builds a MatchRecordRepository.
func NewMatchRecordRepository(db *mongo.Database) *MatchRecordRepository {
	return &MatchRecordRepository{coll: collection(db, CollectionMatchRecords)}
}

// Create inserts a new match record; a duplicate session_id maps to ErrConflict.
func (r *MatchRecordRepository) Create(ctx context.Context, m *model.MatchRecord) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.InsertOne(c, m)
		if err != nil {
			return normalizeWriteError(err)
		}
		return nil
	})
}

// Delete removes a match record by id (used for compensation).
func (r *MatchRecordRepository) Delete(ctx context.Context, id string) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.DeleteOne(c, bson.M{"_id": id})
		return err
	})
}

// ListAll returns all match records for ranking computation.
func (r *MatchRecordRepository) ListAll(ctx context.Context) ([]model.MatchRecord, error) {
	var records []model.MatchRecord
	err := withTimeout(ctx, func(c context.Context) error {
		cur, err := r.coll.Find(c, bson.M{}, options.Find().SetSort(bson.M{"created_at": -1}))
		if err != nil {
			return err
		}
		defer cur.Close(c)
		return cur.All(c, &records)
	})
	return records, err
}
