package service

import (
	"context"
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

// RoomService manages booths (包厢).
type RoomService struct {
	rooms  *repository.RoomRepository
	logger *slog.Logger
}

// NewRoomService wires the room service dependencies.
func NewRoomService(rooms *repository.RoomRepository, logger *slog.Logger) *RoomService {
	return &RoomService{rooms: rooms, logger: logger}
}

// Create adds a new booth.
func (s *RoomService) Create(ctx context.Context, req *dto.CreateRoomRequest) (*model.Room, error) {
	room := &model.Room{
		ID: primitive.NewObjectID().Hex(), Name: req.Name, Capacity: req.Capacity,
		Facilities: req.Facilities, PricePerHour: req.PricePerHour,
		Description: req.Description, Status: "available", CreatedAt: time.Now(),
	}
	if err := s.rooms.Create(ctx, room); err != nil {
		return nil, util.WrapAppError(fmt.Errorf("room[name=%s] create: %w", req.Name, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogRoomCreateSuccess, room.ID, room.Name))
	return room, nil
}

// List returns all booths.
func (s *RoomService) List(ctx context.Context) ([]model.Room, error) {
	rooms, err := s.rooms.List(ctx)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("room list: %w", err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	return rooms, nil
}
