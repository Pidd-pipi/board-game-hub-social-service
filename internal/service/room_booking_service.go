package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/lp/boardgame-hub/internal/constants"
	"github.com/lp/boardgame-hub/internal/dto"
	"github.com/lp/boardgame-hub/internal/model"
	"github.com/lp/boardgame-hub/internal/repository"
	"github.com/lp/boardgame-hub/internal/util"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RoomBookingService manages booth reservations, member discounts and points settlement.
type RoomBookingService struct {
	bookings *repository.RoomBookingRepository
	rooms    *repository.RoomRepository
	users    *repository.UserRepository
	logger   *slog.Logger
}

// NewRoomBookingService wires the room booking service dependencies.
func NewRoomBookingService(bookings *repository.RoomBookingRepository, rooms *repository.RoomRepository, users *repository.UserRepository, logger *slog.Logger) *RoomBookingService {
	return &RoomBookingService{bookings: bookings, rooms: rooms, users: users, logger: logger}
}

// Create reserves a booth for a time window; charges the member balance with a 10% discount.
// Standalone Mongo has no multi-document transaction, so the balance is deducted
// atomically first (with a balance guard) and a failed booking insert is compensated
// by refunding the deducted amount.
func (s *RoomBookingService) Create(ctx context.Context, user *model.User, req *dto.CreateRoomBookingRequest) (*model.RoomBooking, error) {
	if !req.EndTime.After(req.StartTime) {
		return nil, util.NewAppError(400, constants.CodeBadRequest, "预约结束时间必须晚于开始时间", nil)
	}
	room, err := s.rooms.FindByID(ctx, req.RoomID)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("room_booking[user=%s] room lookup: %w", user.ID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	overlap, err := s.bookings.CountOverlap(ctx, req.RoomID, req.StartTime, req.EndTime)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("room_booking[user=%s] overlap check: %w", user.ID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	if overlap > 0 {
		return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgBookingSlotTaken, nil)
	}
	total := calculateBookingFee(req.StartTime, req.EndTime, room.PricePerHour)
	if err := s.users.DeductBalance(ctx, user.ID, total); err != nil {
		if errors.Is(err, util.ErrConflict) {
			return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgInsufficientBalance, nil)
		}
		return nil, util.WrapAppError(fmt.Errorf("room_booking[user=%s] deduct balance: %w", user.ID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	booking := &model.RoomBooking{
		ID:        primitive.NewObjectID().Hex(),
		UserID:    user.ID,
		RoomID:    req.RoomID,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		Status:    "pending",
		TotalFee:  roundMoney(total),
		CreatedAt: time.Now(),
	}
	if err := s.bookings.Create(ctx, booking); err != nil {
		if rerr := s.users.UpdateBalance(ctx, user.ID, booking.TotalFee, 0); rerr != nil {
			s.logger.Error(fmt.Sprintf(constants.LogRoomBookingRefundFailed, booking.ID, rerr))
		}
		return nil, util.WrapAppError(fmt.Errorf("room_booking[user=%s] create: %w", user.ID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogRoomBookingCreateSuccess, booking.ID, req.RoomID, user.ID))
	return booking, nil
}

// ListByUser returns the current member's bookings.
func (s *RoomBookingService) ListByUser(ctx context.Context, userID string, q *dto.PageQuery) (*dto.PageResult, error) {
	q.Normalize()
	bookings, total, err := s.bookings.ListByUser(ctx, userID, q.Page, q.PageSize)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("room_booking[user=%s] list: %w", userID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	return &dto.PageResult{Items: bookings, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// Confirm approves a pending booking (staff action).
func (s *RoomBookingService) Confirm(ctx context.Context, bookingID string) (*model.RoomBooking, error) {
	booking, err := s.bookings.FindByID(ctx, bookingID)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("room_booking[id=%s] confirm find: %w", bookingID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	if booking.Status != "pending" {
		return nil, util.NewAppError(409, constants.CodeConflict, "当前状态不可确认", nil)
	}
	if err := s.bookings.UpdateStatusIf(ctx, bookingID, "pending", "confirmed"); err != nil {
		if errors.Is(err, util.ErrConflict) {
			return nil, util.NewAppError(409, constants.CodeConflict, "当前状态不可确认", nil)
		}
		return nil, util.WrapAppError(fmt.Errorf("room_booking[id=%s] confirm: %w", bookingID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogRoomBookingConfirmSuccess, bookingID))
	booking.Status = "confirmed"
	return booking, nil
}

// Complete finishes a confirmed booking and grants points.
func (s *RoomBookingService) Complete(ctx context.Context, bookingID string) (*model.RoomBooking, error) {
	booking, err := s.bookings.FindByID(ctx, bookingID)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("room_booking[id=%s] complete find: %w", bookingID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	if booking.Status != "confirmed" {
		return nil, util.NewAppError(409, constants.CodeConflict, "当前状态不可完成", nil)
	}
	if err := s.bookings.UpdateStatusIf(ctx, bookingID, "confirmed", "completed"); err != nil {
		if errors.Is(err, util.ErrConflict) {
			return nil, util.NewAppError(409, constants.CodeConflict, "当前状态不可完成", nil)
		}
		return nil, util.WrapAppError(fmt.Errorf("room_booking[id=%s] complete: %w", bookingID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	points := int(booking.TotalFee)
	if err := s.users.AddPoints(ctx, booking.UserID, points); err != nil {
		// Compensate: restore the booking to confirmed so the staff can retry.
		_ = s.bookings.UpdateStatusIf(ctx, bookingID, "completed", "confirmed")
		return nil, util.WrapAppError(fmt.Errorf("room_booking[id=%s] award points: %w", bookingID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogRoomBookingCompleteSuccess, bookingID, points))
	booking.Status = "completed"
	return booking, nil
}

// Cancel cancels a pending booking and refunds the balance.
func (s *RoomBookingService) Cancel(ctx context.Context, userID, bookingID string) (*model.RoomBooking, error) {
	booking, err := s.bookings.FindByID(ctx, bookingID)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("room_booking[id=%s] cancel find: %w", bookingID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	if booking.UserID != userID {
		return nil, util.NewAppError(403, constants.CodeForbidden, constants.MsgForbidden, nil)
	}
	if booking.Status != "pending" {
		return nil, util.NewAppError(409, constants.CodeConflict, "当前状态不可取消", nil)
	}
	if err := s.bookings.UpdateStatusIf(ctx, bookingID, "pending", "cancelled"); err != nil {
		if errors.Is(err, util.ErrConflict) {
			return nil, util.NewAppError(409, constants.CodeConflict, "当前状态不可取消", nil)
		}
		return nil, util.WrapAppError(fmt.Errorf("room_booking[id=%s] cancel: %w", bookingID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	if err := s.users.UpdateBalance(ctx, userID, booking.TotalFee, 0); err != nil {
		// Compensate: restore the booking so the member can retry the refund.
		_ = s.bookings.UpdateStatusIf(ctx, bookingID, "cancelled", "pending")
		return nil, util.WrapAppError(fmt.Errorf("room_booking[id=%s] refund: %w", bookingID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	booking.Status = "cancelled"
	return booking, nil
}

// calculateBookingFee returns the member fee (10% discount) for a booking window.
func calculateBookingFee(start, end time.Time, pricePerHour float64) float64 {
	hours := end.Sub(start).Hours()
	if hours <= 0 {
		return 0
	}
	return hours * pricePerHour * 0.9
}

func roundMoney(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
