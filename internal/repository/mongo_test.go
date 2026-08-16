package repository

import (
	"errors"
	"testing"

	"github.com/lp/boardgame-hub/internal/util"
	"go.mongodb.org/mongo-driver/mongo"
)

var boomErr = errors.New("boom")

func TestNormalizeError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "nil", err: nil, want: nil},
		{name: "no documents", err: mongo.ErrNoDocuments, want: util.ErrNotFound},
		{name: "other error preserved", err: boomErr, want: boomErr},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeError(tt.err)
			if tt.want == nil {
				if got != nil {
					t.Fatalf("expected nil, got %v", got)
				}
				return
			}
			if !errors.Is(got, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestCollectionNames(t *testing.T) {
	tests := []struct {
		name     string
		constant string
		want     string
	}{
		{name: "users", constant: CollectionUsers, want: "users"},
		{name: "game sessions", constant: CollectionGameSessions, want: "game_sessions"},
		{name: "events", constant: CollectionEvents, want: "events"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.constant != tt.want {
				t.Fatalf("expected %s, got %s", tt.want, tt.constant)
			}
		})
	}
}
