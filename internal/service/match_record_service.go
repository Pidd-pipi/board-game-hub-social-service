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

// MatchRecordService records round outcomes and computes the leaderboard.
type MatchRecordService struct {
	records  *repository.MatchRecordRepository
	sessions *repository.GameSessionRepository
	games    *repository.BoardGameRepository
	users    *repository.UserRepository
	logger   *slog.Logger
}

// NewMatchRecordService wires the match record service dependencies.
func NewMatchRecordService(records *repository.MatchRecordRepository, sessions *repository.GameSessionRepository, games *repository.BoardGameRepository, users *repository.UserRepository, logger *slog.Logger) *MatchRecordService {
	return &MatchRecordService{records: records, sessions: sessions, games: games, users: users, logger: logger}
}

// Create stores one round result and marks the session completed.
// The unique (session_id) index makes the record idempotent, and the session
// status transition is conditional; a failed transition removes the record.
func (s *MatchRecordService) Create(ctx context.Context, req *dto.CreateMatchRecordRequest) (*model.MatchRecord, error) {
	session, err := s.sessions.FindByID(ctx, req.SessionID)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("match_record[session=%s] session lookup: %w", req.SessionID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	if _, err := s.games.FindByID(ctx, req.BoardGameID); err != nil {
		return nil, util.WrapAppError(fmt.Errorf("match_record[game=%s] game lookup: %w", req.BoardGameID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	record := &model.MatchRecord{
		ID:              primitive.NewObjectID().Hex(),
		SessionID:       req.SessionID,
		BoardGameID:     req.BoardGameID,
		WinnerUserID:    req.WinnerUserID,
		DurationMinutes: req.DurationMinutes,
		Result:          req.Result,
		CreatedAt:       time.Now(),
	}
	if err := s.records.Create(ctx, record); err != nil {
		if errors.Is(err, util.ErrConflict) {
			return nil, util.NewAppError(409, constants.CodeConflict, "该组局已记录战绩", nil)
		}
		s.logger.Error(fmt.Sprintf(constants.LogMatchRecordCreateFailed, req.SessionID, err))
		return nil, util.WrapAppError(fmt.Errorf("match_record[session=%s] create: %w", req.SessionID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	if err := s.sessions.UpdateStatusIf(ctx, req.SessionID, session.Status, constants.GameSessionStatusCompleted); err != nil {
		_ = s.records.Delete(ctx, record.ID)
		if errors.Is(err, util.ErrConflict) {
			return nil, util.NewAppError(409, constants.CodeConflict, "组局状态已变化，请重试", nil)
		}
		return nil, util.WrapAppError(fmt.Errorf("match_record[session=%s] complete session: %w", req.SessionID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogMatchRecordCreateSuccess, record.ID, req.SessionID))
	return record, nil
}

// Leaderboard computes win-rate ranking and popular board games from all records.
func (s *MatchRecordService) Leaderboard(ctx context.Context) (*util.RankResult, error) {
	records, err := s.records.ListAll(ctx)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("match_record leaderboard list: %w", err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	playerStats := map[string]*util.PlayerStat{}
	gameStats := map[string]*util.GameStat{}
	for _, r := range records {
		ps, ok := playerStats[r.WinnerUserID]
		if !ok {
			ps = &util.PlayerStat{Nickname: r.WinnerUserID}
			playerStats[r.WinnerUserID] = ps
		}
		ps.Total++
		ps.Wins++
		gs, ok := gameStats[r.BoardGameID]
		if !ok {
			gs = &util.GameStat{}
			gameStats[r.BoardGameID] = gs
		}
		gs.Count++
	}
	// Enrich nicknames and game names.
	for userID := range playerStats {
		if u, err := s.users.FindByID(ctx, userID); err == nil {
			playerStats[userID].Nickname = u.Nickname
		}
	}
	for gameID := range gameStats {
		if g, err := s.games.FindByID(ctx, gameID); err == nil {
			gameStats[gameID].Name = g.Name
		}
	}
	result := &util.RankResult{
		Ranking:      util.BuildRanking(playerStats),
		PopularGames: util.BuildPopularGames(gameStats),
	}
	s.logger.Info(fmt.Sprintf(constants.LogRankingBuildSuccess, len(records)))
	return result, nil
}
