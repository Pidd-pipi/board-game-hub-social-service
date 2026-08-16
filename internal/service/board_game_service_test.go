package service

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/lp/boardgame-hub/internal/constants"
	"github.com/lp/boardgame-hub/internal/dto"
	"github.com/lp/boardgame-hub/internal/model"
	"github.com/lp/boardgame-hub/internal/util"
)

// fakeGameRepo is an in-memory BoardGameRepository for tests.
type fakeGameRepo struct {
	games map[string]*model.BoardGame
}

func newFakeGameRepo() *fakeGameRepo {
	return &fakeGameRepo{games: map[string]*model.BoardGame{}}
}

func (f *fakeGameRepo) Create(_ context.Context, g *model.BoardGame) error {
	f.games[g.ID] = g
	return nil
}

func (f *fakeGameRepo) FindByID(_ context.Context, id string) (*model.BoardGame, error) {
	if g, ok := f.games[id]; ok {
		return g, nil
	}
	return nil, util.ErrNotFound
}

func (f *fakeGameRepo) List(_ context.Context, category, difficulty string, minPlayers, page, pageSize int) ([]model.BoardGame, int64, error) {
	var out []model.BoardGame
	for _, g := range f.games {
		if category != "" && g.Category != category {
			continue
		}
		if difficulty != "" && g.Difficulty != difficulty {
			continue
		}
		if minPlayers > 0 && g.MaxPlayers < minPlayers {
			continue
		}
		out = append(out, *g)
	}
	return out, int64(len(out)), nil
}

func (f *fakeGameRepo) UpdateStock(_ context.Context, id string, stock int) error {
	g, err := f.FindByID(context.Background(), id)
	if err != nil {
		return err
	}
	g.Stock = stock
	return nil
}

func (f *fakeGameRepo) DecrementStock(context.Context, string) error { return nil }

func TestBoardGameServiceCreate(t *testing.T) {
	svc := NewBoardGameService(newFakeGameRepo(), slog.Default())
	tests := []struct {
		name    string
		category string
		wantErr bool
	}{
		{name: "valid strategy", category: constants.BoardGameCategoryStrategy, wantErr: false},
		{name: "valid party", category: constants.BoardGameCategoryParty, wantErr: false},
		{name: "invalid category", category: "sports", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &dto.CreateBoardGameRequest{Name: "测试桌游", Category: tt.category, MinPlayers: 2, MaxPlayers: 4, DurationMinutes: 30, Difficulty: constants.DifficultyEasy}
			_, err := svc.Create(context.Background(), req)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestBoardGameServiceUpdateStockNotFound(t *testing.T) {
	svc := NewBoardGameService(newFakeGameRepo(), slog.Default())
	_, err := svc.UpdateStock(context.Background(), "missing-id", 5)
	if err == nil {
		t.Fatalf("expected not found error")
	}
	var appErr *util.AppError
	if !errors.As(err, &appErr) || appErr.Code != constants.CodeNotFound {
		t.Fatalf("expected code %d, got %v", constants.CodeNotFound, err)
	}
}
