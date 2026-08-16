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

// GameSessionService manages 组局拼车 sessions, signups and state transitions.
type GameSessionService struct {
	sessions *repository.GameSessionRepository
	games    *repository.BoardGameRepository
	rooms    *repository.RoomRepository
	users    *repository.UserRepository
	bookings *repository.RoomBookingRepository
	logger   *slog.Logger
}

// NewGameSessionService wires the game session service dependencies.
func NewGameSessionService(sessions *repository.GameSessionRepository, games *repository.BoardGameRepository, rooms *repository.RoomRepository, users *repository.UserRepository, bookings *repository.RoomBookingRepository, logger *slog.Logger) *GameSessionService {
	return &GameSessionService{sessions: sessions, games: games, rooms: rooms, users: users, bookings: bookings, logger: logger}
}

// Create hosts a new recruiting session.
func (s *GameSessionService) Create(ctx context.Context, host *model.User, req *dto.CreateGameSessionRequest) (*model.GameSession, error) {
	if _, err := s.games.FindByID(ctx, req.BoardGameID); err != nil {
		return nil, util.WrapAppError(fmt.Errorf("game_session[host=%s] create game lookup: %w", host.ID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	if _, err := s.rooms.FindByID(ctx, req.RoomID); err != nil {
		return nil, util.WrapAppError(fmt.Errorf("game_session[host=%s] create room lookup: %w", host.ID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	session := &model.GameSession{
		ID:          primitive.NewObjectID().Hex(),
		HostID:      host.ID,
		BoardGameID: req.BoardGameID,
		RoomID:      req.RoomID,
		StartTime:   req.StartTime,
		MaxPlayers:  req.MaxPlayers,
		Status:      constants.GameSessionStatusRecruiting,
		Players: []model.SessionPlayer{{
			UserID: host.ID, Nickname: host.Nickname, JoinedAt: time.Now(),
		}},
		CreatedAt: time.Now(),
	}
	if err := s.sessions.Create(ctx, session); err != nil {
		s.logger.Error(fmt.Sprintf(constants.LogGameSessionCreateFailed, host.ID, req.BoardGameID, err))
		return nil, util.WrapAppError(fmt.Errorf("game_session[host=%s] create: %w", host.ID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogGameSessionCreateSuccess, session.ID, req.BoardGameID, host.ID))
	return session, nil
}

// List returns sessions with filters.
func (s *GameSessionService) List(ctx context.Context, q *dto.ListGameSessionQuery) (*dto.PageResult, error) {
	q.Normalize()
	sessions, total, err := s.sessions.List(ctx, q.BoardGameID, q.Status, q.Page, q.PageSize)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("game_session list: %w", err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	return &dto.PageResult{Items: sessions, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// Get returns one session.
func (s *GameSessionService) Get(ctx context.Context, id string) (*model.GameSession, error) {
	session, err := s.sessions.FindByID(ctx, id)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("game_session[id=%s] get: %w", id, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	return session, nil
}

// Join lets a player join a recruiting session; locks it when full.
func (s *GameSessionService) Join(ctx context.Context, user *model.User, sessionID string) (*model.GameSession, error) {
	session, err := s.sessions.FindByID(ctx, sessionID)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("game_session[id=%s] join find: %w", sessionID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	if session.Status != constants.GameSessionStatusRecruiting {
		return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgSessionNotRecruiting, nil)
	}
	if len(session.Players) >= session.MaxPlayers {
		return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgSessionFull, nil)
	}
	for _, p := range session.Players {
		if p.UserID == user.ID {
			return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgAlreadyJoined, nil)
		}
	}
	if err := s.sessions.AddPlayer(ctx, sessionID, model.SessionPlayer{UserID: user.ID, Nickname: user.Nickname, JoinedAt: time.Now()}); err != nil {
		if errors.Is(err, util.ErrConflict) {
			return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgSessionFull, nil)
		}
		return nil, util.WrapAppError(fmt.Errorf("game_session[id=%s] join: %w", sessionID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogGameSessionJoinSuccess, sessionID, user.ID))
	updated, err := s.sessions.FindByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if len(updated.Players) >= updated.MaxPlayers && updated.Status == constants.GameSessionStatusRecruiting {
		if err := s.sessions.UpdateStatusIf(ctx, sessionID, constants.GameSessionStatusRecruiting, constants.GameSessionStatusLocked); err != nil {
			if errors.Is(err, util.ErrConflict) {
				// A concurrent join already locked the session; fetch the latest state.
				updated, err = s.sessions.FindByID(ctx, sessionID)
				if err != nil {
					return nil, err
				}
				return updated, nil
			}
			s.logger.Error(fmt.Sprintf(constants.LogGameSessionLockFailed, sessionID, err))
			return nil, util.WrapAppError(fmt.Errorf("game_session[id=%s] auto lock: %w", sessionID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
		}
		s.logger.Info(fmt.Sprintf(constants.LogGameSessionLockSuccess, sessionID, len(updated.Players)))
		updated.Status = constants.GameSessionStatusLocked
	}
	return updated, nil
}

// Quit lets a player leave a recruiting session.
func (s *GameSessionService) Quit(ctx context.Context, userID, sessionID string) (*model.GameSession, error) {
	session, err := s.sessions.FindByID(ctx, sessionID)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("game_session[id=%s] quit find: %w", sessionID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	if session.Status != constants.GameSessionStatusRecruiting {
		return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgSessionNotRecruiting, nil)
	}
	if err := s.sessions.RemovePlayer(ctx, sessionID, userID); err != nil {
		if errors.Is(err, util.ErrNotFound) {
			return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgNotJoined, nil)
		}
		return nil, util.WrapAppError(fmt.Errorf("game_session[id=%s] quit: %w", sessionID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogGameSessionQuitSuccess, sessionID, userID))
	updated, err := s.sessions.FindByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// Cancel cancels a recruiting/locked session (host or staff).
func (s *GameSessionService) Cancel(ctx context.Context, user *model.User, sessionID string) (*model.GameSession, error) {
	session, err := s.sessions.FindByID(ctx, sessionID)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("game_session[id=%s] cancel find: %w", sessionID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	if session.HostID != user.ID && user.Role == constants.UserRolePlayer {
		return nil, util.NewAppError(403, constants.CodeForbidden, constants.MsgForbidden, nil)
	}
	if session.Status != constants.GameSessionStatusRecruiting && session.Status != constants.GameSessionStatusLocked {
		return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgCannotCancel, nil)
	}
	if err := s.sessions.UpdateStatusIf(ctx, sessionID, session.Status, constants.GameSessionStatusCancelled); err != nil {
		if errors.Is(err, util.ErrConflict) {
			return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgCannotCancel, nil)
		}
		return nil, util.WrapAppError(fmt.Errorf("game_session[id=%s] cancel: %w", sessionID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogGameSessionCancelSuccess, sessionID))
	updated, err := s.sessions.FindByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}
