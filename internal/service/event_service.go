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

// EventService manages events, signups and medal awards.
type EventService struct {
	events *repository.EventRepository
	logger *slog.Logger
}

// NewEventService wires the event service dependencies.
func NewEventService(events *repository.EventRepository, logger *slog.Logger) *EventService {
	return &EventService{events: events, logger: logger}
}

// Create publishes a new event.
func (s *EventService) Create(ctx context.Context, req *dto.CreateEventRequest) (*model.Event, error) {
	event := &model.Event{
		ID: primitive.NewObjectID().Hex(), Title: req.Title, Category: req.Category,
		StartTime: req.StartTime, SignupDeadline: req.SignupDeadline,
		MaxParticipants: req.MaxParticipants, Description: req.Description,
		Medal: "", Registrations: []model.EventRegistration{}, CreatedAt: time.Now(),
	}
	if err := s.events.Create(ctx, event); err != nil {
		return nil, util.WrapAppError(fmt.Errorf("event[title=%s] create: %w", req.Title, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogEventCreateSuccess, event.ID, req.Title, req.Category))
	return event, nil
}

// List returns events with pagination.
func (s *EventService) List(ctx context.Context, q *dto.PageQuery) (*dto.PageResult, error) {
	q.Normalize()
	events, total, err := s.events.List(ctx, q.Page, q.PageSize)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("event list: %w", err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	return &dto.PageResult{Items: events, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// Get returns one event.
func (s *EventService) Get(ctx context.Context, id string) (*model.Event, error) {
	event, err := s.events.FindByID(ctx, id)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("event[id=%s] get: %w", id, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	return event, nil
}

// Signup registers a player for an event.
func (s *EventService) Signup(ctx context.Context, user *model.User, eventID string) (*model.Event, error) {
	event, err := s.events.FindByID(ctx, eventID)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("event[id=%s] signup find: %w", eventID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	if time.Now().After(event.SignupDeadline) || len(event.Registrations) >= event.MaxParticipants {
		return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgEventSignupClosed, nil)
	}
	for _, reg := range event.Registrations {
		if reg.UserID == user.ID {
			return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgAlreadySignedUp, nil)
		}
	}
	reg := model.EventRegistration{UserID: user.ID, Nickname: user.Nickname, Group: "", Score: 0, Medal: "", JoinedAt: time.Now()}
	if err := s.events.AddRegistration(ctx, eventID, reg, event.MaxParticipants, event.SignupDeadline); err != nil {
		if errors.Is(err, util.ErrConflict) {
			return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgEventSignupClosed, nil)
		}
		return nil, util.WrapAppError(fmt.Errorf("event[id=%s] signup: %w", eventID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogEventSignupSuccess, eventID, user.ID))
	updated, err := s.events.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// RecordScore records a participant score and awards a virtual medal.
func (s *EventService) RecordScore(ctx context.Context, eventID string, req *dto.ScoreRequest) (*model.Event, error) {
	if err := s.events.UpdateRegistrationScore(ctx, eventID, req.UserID, req.Score, req.Medal); err != nil {
		return nil, util.WrapAppError(fmt.Errorf("event[id=%s] score record: %w", eventID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	s.logger.Info(fmt.Sprintf(constants.LogEventMedalAwardSuccess, eventID, req.UserID, req.Medal))
	updated, err := s.events.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}
