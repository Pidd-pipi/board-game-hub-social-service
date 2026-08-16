package repository

import (
	"context"

	"github.com/lp/boardgame-hub/internal/model"
	"github.com/lp/boardgame-hub/internal/util"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// RoomBookingRepository persists booth reservation documents.
type RoomBookingRepository struct {
	coll *mongo.Collection
}

// NewRoomBookingRepository builds a RoomBookingRepository.
func NewRoomBookingRepository(db *mongo.Database) *RoomBookingRepository {
	return &RoomBookingRepository{coll: collection(db, CollectionRoomBookings)}
}

// Create inserts a new booking.
func (r *RoomBookingRepository) Create(ctx context.Context, b *model.RoomBooking) error {
	return withTimeout(ctx, func(c context.Context) error {
		_, err := r.coll.InsertOne(c, b)
		return err
	})
}

// FindByID returns a booking by id.
func (r *RoomBookingRepository) FindByID(ctx context.Context, id string) (*model.RoomBooking, error) {
	var b model.RoomBooking
	err := withTimeout(ctx, func(c context.Context) error {
		return r.coll.FindOne(c, bson.M{"_id": id}).Decode(&b)
	})
	if err != nil {
		return nil, normalizeError(err)
	}
	return &b, nil
}

// CountOverlap counts confirmed/pending bookings of the same room overlapping the window.
func (r *RoomBookingRepository) CountOverlap(ctx context.Context, roomID string, start, end interface{}) (int64, error) {
	var n int64
	err := withTimeout(ctx, func(c context.Context) error {
		var err error
		n, err = r.coll.CountDocuments(c, bson.M{
			"room_id":    roomID,
			"status":     bson.M{"$in": []string{"pending", "confirmed"}},
			"start_time": bson.M{"$lt": end},
			"end_time":   bson.M{"$gt": start},
		})
		return err
	})
	return n, err
}

// ListByUser returns bookings of one user ordered by start time.
func (r *RoomBookingRepository) ListByUser(ctx context.Context, userID string, page, pageSize int) ([]model.RoomBooking, int64, error) {
	filter := bson.M{"user_id": userID}
	opts := options.Find().SetSkip(int64((page - 1) * pageSize)).SetLimit(int64(pageSize)).SetSort(bson.M{"start_time": -1})
	var bookings []model.RoomBooking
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
		return cur.All(c, &bookings)
	})
	if err != nil {
		return nil, 0, err
	}
	return bookings, total, nil
}

// UpdateStatus sets the booking status.
func (r *RoomBookingRepository) UpdateStatus(ctx context.Context, id, status string) error {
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

// UpdateStatusIf performs an atomic booking status transition.
func (r *RoomBookingRepository) UpdateStatusIf(ctx context.Context, id, from, to string) error {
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
