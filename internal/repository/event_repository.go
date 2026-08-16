package repository

import (
	"context"

	"github.com/lp/boardgame-hub/internal/model"
	"github.com/lp/boardgame-hub/internal/util"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// EventRepository persists event documents and their registrations.
type EventRepository struct {
	coll *mongo.Collection
}

// NewEventRepository builds an EventRepository.
func NewEventRepository(db *mongo.Database) *EventRepository {
	return &EventRepository{coll: collection(db, CollectionEvents)}
}

// Create inserts a new event.
func (r *EventRepository) Create(ctx context.Context, e *model.Event) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.InsertOne(c, e)
		return err
	})
}

// FindByID returns an event by id.
func (r *EventRepository) FindByID(ctx context.Context, id string) (*model.Event, error) {
	var e model.Event
	err := withTimeout(ctx, func(c context.Context) error {
		return r.coll.FindOne(c, bson.M{"_id": id}).Decode(&e)
	})
	if err != nil {
		return nil, normalizeError(err)
	}
	return &e, nil
}

// List returns events with pagination ordered by start time.
func (r *EventRepository) List(ctx context.Context, page, pageSize int) ([]model.Event, int64, error) {
	opts := options.Find().SetSkip(int64((page - 1) * pageSize)).SetLimit(int64(pageSize)).SetSort(bson.M{"start_time": 1})
	var events []model.Event
	var total int64
	err := withTimeout(ctx, func(c context.Context) error {
		var err error
		total, err = r.coll.CountDocuments(c, bson.M{})
		if err != nil {
			return err
		}
		cur, err := r.coll.Find(c, bson.M{}, opts)
		if err != nil {
			return err
		}
		defer cur.Close(c)
		return cur.All(c, &events)
	})
	if err != nil {
		return nil, 0, err
	}
	return events, total, nil
}

// AddRegistration appends a signup if capacity and deadline allow it.
func (r *EventRepository) AddRegistration(ctx context.Context, id string, reg model.EventRegistration, maxParticipants int, deadline interface{}) error {
	return withTimeout(ctx, func(c context.Context) error {
		res, err := r.coll.UpdateOne(c,
			bson.M{
				"_id":               id,
				"signup_deadline":   bson.M{"$gte": deadline},
				"$expr":             bson.M{"$lt": []interface{}{bson.M{"$size": "$registrations"}, maxParticipants}},
				"registrations":     bson.M{"$not": bson.M{"$elemMatch": bson.M{"user_id": reg.UserID}}},
			},
			bson.M{"$push": bson.M{"registrations": reg}},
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

// UpdateRegistrationScore sets score and medal for one participant.
func (r *EventRepository) UpdateRegistrationScore(ctx context.Context, id, userID string, score float64, medal string) error {
	return withTimeout(ctx, func(c context.Context) error {
		res, err := r.coll.UpdateOne(c,
			bson.M{"_id": id, "registrations.user_id": userID},
			bson.M{"$set": bson.M{"registrations.$.score": score, "registrations.$.medal": medal, "medal": medal}},
		)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return util.ErrNotFound
		}
		return nil
	})
}
