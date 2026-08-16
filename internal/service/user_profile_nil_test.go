package service

import (
	"context"
	"testing"
)

func TestGetProfileMissingUserReturnsError(t *testing.T) {
	svc := newTestUserService(newFakeUserRepo())
	user, err := svc.GetProfile(context.Background(), "missing-id")
	if err == nil {
		t.Fatalf("expected error for missing user, got user=%+v", user)
	}
	if user != nil {
		t.Fatalf("user should be nil on error, got %+v", user)
	}
}
