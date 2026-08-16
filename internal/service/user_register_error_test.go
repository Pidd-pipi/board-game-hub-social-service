package service

import (
	"context"
	"testing"

	"github.com/lp/boardgame-hub/internal/dto"
)

func TestRegisterNewPhoneShouldSucceed(t *testing.T) {
	repo := newFakeUserRepo()
	svc := newTestUserService(repo)
	u, err := svc.Register(context.Background(), &dto.RegisterRequest{Phone: "13800003333", Password: "123456", Nickname: "新玩家"})
	if err != nil {
		t.Fatalf("new phone register should succeed, got err: %v", err)
	}
	if u == nil || u.Phone != "13800003333" {
		t.Fatalf("unexpected user: %+v", u)
	}
}
