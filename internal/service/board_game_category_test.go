package service

import (
	"context"
	"log/slog"
	"testing"

	"github.com/lp/boardgame-hub/internal/constants"
	"github.com/lp/boardgame-hub/internal/dto"
	"github.com/lp/boardgame-hub/internal/util"
)

func TestBoardGameCategoryBoundary(t *testing.T) {
	if constants.IsBoardGameCategory("sports") {
		t.Fatal("IsBoardGameCategory('sports') should be false")
	}
	if util.CategoryText("sports") != "未知" {
		t.Fatalf("CategoryText('sports') = %s, want 未知", util.CategoryText("sports"))
	}
	svc := NewBoardGameService(newFakeGameRepo(), slog.Default())
	req := &dto.CreateBoardGameRequest{Name: "非法分类桌游", Category: "sports", MinPlayers: 2, MaxPlayers: 4, DurationMinutes: 30, Difficulty: constants.DifficultyEasy}
	if _, err := svc.Create(context.Background(), req); err == nil {
		t.Fatal("invalid board game category should be rejected")
	}
}
