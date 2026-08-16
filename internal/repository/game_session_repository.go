package repository

import (
	"context"

	"github.com/lp/boardgame-hub/internal/model"
	"github.com/lp/boardgame-hub/internal/util"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// GameSessionRepository persists game session documents.
type GameSessionRepository struct {
	coll *mongo.Collection
}

// NewGameSessionRepository builds a GameSessionRepository.
func NewGameSessionRepository(db *mongo.Database) *GameSessionRepository {
	return &GameSessionRepository{coll: collection(db, CollectionGameSessions)}
}

// Create inserts a new game session.
func (r *GameSessionRepository) Create(ctx context.Context, s *model.GameSession) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.InsertOne(c, s)
		return err
	})
}

// FindByID returns a game session by id.
func (r *GameSessionRepository) FindByID(ctx context.Context, id string) (*model.GameSession, error) {
	var s model.GameSession
	err := withTimeout(ctx, func(c context.Context) error {
		return r.coll.FindOne(c, bson.M{"_id": id}).Decode(&s)
	})
	if err != nil {
		return nil, normalizeError(err)
	}
	return &s, nil
}

// List returns sessions filtered by game and status with pagination.
func (r *GameSessionRepository) List(ctx context.Context, boardGameID, status string, page, pageSize int) ([]model.GameSession, int64, error) {
	filter := bson.M{}
	if boardGameID != "" {
		filter["board_game_id"] = boardGameID
	}
	if status != "" {
		filter["status"] = status
	}
	opts := options.Find().SetSkip(int64((page - 1) * pageSize)).SetLimit(int64(pageSize)).SetSort(bson.M{"start_time": 1})
	var sessions []model.GameSession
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
		return cur.All(c, &sessions)
	})
	if err != nil {
		return nil, 0, err
	}
	return sessions, total, nil
}

// UpdateStatus sets the session status.
func (r *GameSessionRepository) UpdateStatus(ctx context.Context, id, status string) error {
	return withTimeout(ctx, func(c context.Context) error {
		res, err := r.coll.UpdateOne(c, bson.M{"_id": id}, bson.M{"$set": bson.M{"status": status}})
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return util.ErrNotFound
		}
		return nil
	})
}

// UpdateStatusIf performs an atomic status transition from one state to another.
func (r *GameSessionRepository) UpdateStatusIf(ctx context.Context, id, from, to string) error {
	return withTimeout(ctx, func(c context.Context) error {
		res, err := r.coll.UpdateOne(c,
			bson.M{"_id": id, "status": from},
			bson.M{"$set": bson.M{"status": to}},
		)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return util.ErrConflict
		}
		return nil
	})
}

// AddPlayer atomically appends a participant only when the session is still
// recruiting, has spare capacity and the user has not joined yet.
func (r *GameSessionRepository) AddPlayer(ctx context.Context, id string, player model.SessionPlayer) error {
	return withTimeout(ctx, func(c context.Context) error {
		res, err := r.coll.UpdateOne(c,
			bson.M{
				"_id":             id,
				"status":          "recruiting",
				"players.user_id": bson.M{"$ne": player.UserID},
				"$expr": bson.M{"$lt": bson.A{
					bson.M{"$size": "$players"},
					"$max_players",
				}},
			},
			bson.M{"$push": bson.M{"players": player}},
		)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return util.ErrConflict
		}
		return nil
	})
}

// RemovePlayer removes a participant from the session.
func (r *GameSessionRepository) RemovePlayer(ctx context.Context, id, userID string) error {
	return withTimeout(ctx, func(c context.Context) error {
		res, err := r.coll.UpdateOne(c, bson.M{"_id": id, "status": "recruiting"},
			bson.M{"$pull": bson.M{"players": bson.M{"user_id": userID}}})
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return util.ErrConflict
		}
		if res.ModifiedCount == 0 {
			return util.ErrNotFound
		}
		return nil
	})
}
