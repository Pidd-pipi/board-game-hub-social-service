package repository

import (
	"context"

	"github.com/lp/boardgame-hub/internal/model"
	"github.com/lp/boardgame-hub/internal/util"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// BoardGameRepository persists board game documents.
type BoardGameRepository struct {
	coll *mongo.Collection
}

// NewBoardGameRepository builds a BoardGameRepository.
func NewBoardGameRepository(db *mongo.Database) *BoardGameRepository {
	return &BoardGameRepository{coll: collection(db, CollectionBoardGames)}
}

// Create inserts a new board game.
func (r *BoardGameRepository) Create(ctx context.Context, g *model.BoardGame) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.InsertOne(c, g)
		return err
	})
}

// FindByID returns a board game by id.
func (r *BoardGameRepository) FindByID(ctx context.Context, id string) (*model.BoardGame, error) {
	var g model.BoardGame
	err := withTimeout(ctx, func(c context.Context) error {
		return r.coll.FindOne(c, bson.M{"_id": id}).Decode(&g)
	})
	if err != nil {
		return nil, normalizeError(err)
	}
	return &g, nil
}

// List returns board games filtered by category/difficulty with pagination.
func (r *BoardGameRepository) List(ctx context.Context, category, difficulty string, minPlayers, page, pageSize int) ([]model.BoardGame, int64, error) {
	filter := bson.M{}
	if category != "" {
		filter["category"] = category
	}
	if difficulty != "" {
		filter["difficulty"] = difficulty
	}
	if minPlayers > 0 {
		filter["max_players"] = bson.M{"$gte": minPlayers}
	}
	opts := options.Find().SetSkip(int64((page - 1) * pageSize)).SetLimit(int64(pageSize)).SetSort(bson.M{"created_at": -1})
	var games []model.BoardGame
	var total int64
	err := withTimeout(ctx, func(c context.Context) error {
		var err error
		total, err = r.coll.CountDocuments(c, filter)
		if err != nil {
			return err
		}
		cur, err := r.coll.Find(c, filter, opts)
		if err != nil {
			return err
		}
		defer cur.Close(c)
		return cur.All(c, &games)
	})
	if err != nil {
		return nil, 0, err
	}
	return games, total, nil
}

// UpdateStock sets the inventory count.
func (r *BoardGameRepository) UpdateStock(ctx context.Context, id string, stock int) error {
	return withTimeout(ctx, func(c context.Context) error {
		res, err := r.coll.UpdateOne(c, bson.M{"_id": id}, bson.M{"$set": bson.M{"stock": stock}})
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return util.ErrNotFound
		}
		return nil
	})
}

// DecrementStock lowers stock by one when a session locks.
func (r *BoardGameRepository) DecrementStock(ctx context.Context, id string) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.UpdateOne(c, bson.M{"_id": id, "stock": bson.M{"$gt": 0}}, bson.M{"$inc": bson.M{"stock": -1}})
		return err
	})
}
