package repository

import (
	"context"

	"github.com/lp/boardgame-hub/internal/model"
	"github.com/lp/boardgame-hub/internal/util"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// UserRepository persists user documents.
type UserRepository struct {
	coll *mongo.Collection
}

// NewUserRepository builds a UserRepository.
func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{coll: collection(db, CollectionUsers)}
}

// Create inserts a new user, mapping duplicate phone keys to ErrConflict.
func (r *UserRepository) Create(ctx context.Context, u *model.User) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.InsertOne(c, u)
		if err != nil {
			return normalizeWriteError(err)
		}
		return nil
	})
}

// FindByPhone returns the user with the given phone.
func (r *UserRepository) FindByPhone(ctx context.Context, phone string) (*model.User, error) {
	var u model.User
	err := withTimeout(ctx, func(c context.Context) error {
		return r.coll.FindOne(c, bson.M{"phone": phone}).Decode(&u)
	})
	if err != nil {
		return nil, normalizeError(err)
	}
	return &u, nil
}

// FindByID returns the user with the given id.
func (r *UserRepository) FindByID(ctx context.Context, id string) (*model.User, error) {
	var u model.User
	err := withTimeout(ctx, func(c context.Context) error {
		return r.coll.FindOne(c, bson.M{"_id": id}).Decode(&u)
	})
	if err != nil {
		return nil, normalizeError(err)
	}
	return &u, nil
}

// UpdateProfile updates nickname and avatar.
func (r *UserRepository) UpdateProfile(ctx context.Context, id, nickname, avatar string) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.UpdateOne(c, bson.M{"_id": id}, bson.M{"$set": bson.M{"nickname": nickname, "avatar": avatar}})
		return err
	})
}

// UpdateBalance atomically adds delta to balance and bonus points.
func (r *UserRepository) UpdateBalance(ctx context.Context, id string, delta float64, points int) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.UpdateOne(c, bson.M{"_id": id},
			bson.M{"$inc": bson.M{"balance": delta, "points": points}})
		return err
	})
}

// AddPoints increments the user points balance.
func (r *UserRepository) AddPoints(ctx context.Context, id string, points int) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.UpdateOne(c, bson.M{"_id": id}, bson.M{"$inc": bson.M{"points": points}})
		return err
	})
}

// DeductBalance atomically subtracts amount from the balance only when the
// current balance covers it, otherwise it returns ErrConflict.
func (r *UserRepository) DeductBalance(ctx context.Context, id string, amount float64) error {
	return withTimeout(ctx, func(c context.Context) error {
		res, err := r.coll.UpdateOne(c,
			bson.M{"_id": id, "balance": bson.M{"$gte": amount}},
			bson.M{"$inc": bson.M{"balance": -amount}},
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

// Count returns the total number of users.
func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	var n int64
	err := withTimeout(ctx, func(c context.Context) error {
		var err error
		n, err = r.coll.CountDocuments(c, bson.M{})
		return err
	})
	return n, err
}

var _ = util.ErrNotFound
