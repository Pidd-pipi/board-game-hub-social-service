package service

import (
	"context"
	"log/slog"
	"testing"
)

func TestGetMissingBoardGameReturnsError(t *testing.T) {
	svc := NewBoardGameService(newFakeGameRepo(), slog.Default())
	game, err := svc.Get(context.Background(), "missing-id")
	if err == nil {
		t.Fatalf("expected error for missing board game, got game=%+v", game)
	}
	if game != nil {
		t.Fatalf("game should be nil on error, got %+v", game)
	}
}
