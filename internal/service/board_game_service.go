package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/lp/boardgame-hub/internal/constants"
	"github.com/lp/boardgame-hub/internal/dto"
	"github.com/lp/boardgame-hub/internal/model"
	"github.com/lp/boardgame-hub/internal/util"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// BoardGameRepository is the data access contract for board game documents.
type BoardGameRepository interface {
	Create(ctx context.Context, g *model.BoardGame) error
	FindByID(ctx context.Context, id string) (*model.BoardGame, error)
	List(ctx context.Context, category, difficulty string, minPlayers, page, pageSize int) ([]model.BoardGame, int64, error)
	UpdateStock(ctx context.Context, id string, stock int) error
	DecrementStock(ctx context.Context, id string) error
}

// BoardGameService manages the store board game library.
type BoardGameService struct {
	games  BoardGameRepository
	logger *slog.Logger
}

// NewBoardGameService wires the board game service dependencies.
func NewBoardGameService(games BoardGameRepository, logger *slog.Logger) *BoardGameService {
	return &BoardGameService{games: games, logger: logger}
}

// Create registers a new board game.
func (s *BoardGameService) Create(ctx context.Context, req *dto.CreateBoardGameRequest) (*model.BoardGame, error) {
	if !constants.IsBoardGameCategory(req.Category) {
		return nil, util.NewAppError(400, constants.CodeValidation, constants.MsgGameCategoryInvalid, nil)
	}
	game := &model.BoardGame{
		ID: primitive.NewObjectID().Hex(), Name: req.Name, Category: req.Category,
		MinPlayers: req.MinPlayers, MaxPlayers: req.MaxPlayers,
		DurationMinutes: req.DurationMinutes, Difficulty: req.Difficulty,
		Description: req.Description, CoverURL: req.CoverURL, Stock: req.Stock,
		CreatedAt: time.Now(),
	}
	if err := s.games.Create(ctx, game); err != nil {
		s.logger.Error(fmt.Sprintf(constants.LogBoardGameCreateFailed, req.Name, err))
		return nil, util.WrapAppError(fmt.Errorf("board_game[name=%s] create: %w", req.Name, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogBoardGameCreateSuccess, req.Name, req.Category))
	return game, nil
}

// Get returns one board game.
func (s *BoardGameService) Get(ctx context.Context, id string) (*model.BoardGame, error) {
	game, err := s.games.FindByID(ctx, id)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("board_game[id=%s] get: %w", id, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	return game, nil
}

// List filters board games by category/difficulty/minPlayers.
func (s *BoardGameService) List(ctx context.Context, q *dto.ListBoardGameQuery) (*dto.PageResult, error) {
	q.Normalize()
	games, total, err := s.games.List(ctx, q.Category, q.Difficulty, q.MinPlayers, q.Page, q.PageSize)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("board_game list: %w", err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	return &dto.PageResult{Items: games, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// UpdateStock maintains the inventory count of a board game.
func (s *BoardGameService) UpdateStock(ctx context.Context, id string, stock int) (*model.BoardGame, error) {
	if err := s.games.UpdateStock(ctx, id, stock); err != nil {
		return nil, util.WrapAppError(fmt.Errorf("board_game[id=%s] stock update: %w", id, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	game, err := s.games.FindByID(ctx, id)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("board_game[id=%s] stock fetch: %w", id, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	s.logger.Info(fmt.Sprintf(constants.LogBoardGameStockUpdateSuccess, id, stock))
	return game, nil
}
