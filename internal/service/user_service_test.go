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

// fakeUserRepo is an in-memory UserRepository for table-driven tests.
type fakeUserRepo struct {
	users map[string]*model.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: map[string]*model.User{}}
}

func (f *fakeUserRepo) Create(_ context.Context, u *model.User) error {
	f.users[u.Phone] = u
	return nil
}

func (f *fakeUserRepo) FindByPhone(_ context.Context, phone string) (*model.User, error) {
	if u, ok := f.users[phone]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, util.ErrNotFound
}

func (f *fakeUserRepo) FindByID(_ context.Context, id string) (*model.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			cp := *u
			return &cp, nil
		}
	}
	return nil, util.ErrNotFound
}

func (f *fakeUserRepo) UpdateProfile(_ context.Context, id, nickname, avatar string) error {
	u, err := f.FindByID(context.Background(), id)
	if err != nil {
		return err
	}
	u.Nickname = nickname
	u.Avatar = avatar
	return nil
}

func (f *fakeUserRepo) UpdateBalance(_ context.Context, id string, delta float64, points int) error {
	u, err := f.FindByID(context.Background(), id)
	if err != nil {
		return err
	}
	u.Balance += delta
	u.Points += points
	return nil
}

func (f *fakeUserRepo) AddPoints(_ context.Context, id string, points int) error {
	return f.UpdateBalance(context.Background(), id, 0, points)
}

func (f *fakeUserRepo) Count(context.Context) (int64, error) { return int64(len(f.users)), nil }

// fakeRechargeRepo is an in-memory RechargeRecordRepository for tests.
type fakeRechargeRepo struct {
	records []model.RechargeRecord
}

func (f *fakeRechargeRepo) Create(_ context.Context, rec *model.RechargeRecord) error {
	f.records = append(f.records, *rec)
	return nil
}

func (f *fakeRechargeRepo) ListByUser(_ context.Context, userID string) ([]model.RechargeRecord, error) {
	var out []model.RechargeRecord
	for _, r := range f.records {
		if r.UserID == userID {
			out = append(out, r)
		}
	}
	return out, nil
}

func newTestUserService(repo UserRepository) *UserService {
	return NewUserService(repo, &fakeRechargeRepo{}, "test-secret", 72, slog.Default())
}

func TestUserServiceRegister(t *testing.T) {
	repo := newFakeUserRepo()
	svc := newTestUserService(repo)
	tests := []struct {
		name    string
		phone   string
		wantErr bool
		errCode int
	}{
		{name: "valid phone", phone: "13800001111", wantErr: false},
		{name: "duplicate phone", phone: "13800001111", wantErr: true, errCode: constants.CodeConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &dto.RegisterRequest{Phone: tt.phone, Password: "123456", Nickname: "测试玩家"}
			_, err := svc.Register(context.Background(), req)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				var appErr *util.AppError
				if errors.As(err, &appErr) && appErr.Code != tt.errCode {
					t.Fatalf("expected code %d, got %d", tt.errCode, appErr.Code)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestUserServiceLogin(t *testing.T) {
	repo := newFakeUserRepo()
	svc := newTestUserService(repo)
	_, _ = svc.Register(context.Background(), &dto.RegisterRequest{Phone: "13800002222", Password: "123456", Nickname: "登录测试"})
	tests := []struct {
		name     string
		phone    string
		password string
		wantErr  bool
	}{
		{name: "correct password", phone: "13800002222", password: "123456", wantErr: false},
		{name: "wrong password", phone: "13800002222", password: "wrong", wantErr: true},
		{name: "unknown phone", phone: "13800009999", password: "123456", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := svc.Login(context.Background(), &dto.LoginRequest{Phone: tt.phone, Password: tt.password})
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.Token == "" || resp.User == nil {
				t.Fatalf("expected token and user in response")
			}
		})
	}
}

func TestUserServiceRecharge(t *testing.T) {
	repo := newFakeUserRepo()
	svc := newTestUserService(repo)
	user, _ := svc.Register(context.Background(), &dto.RegisterRequest{Phone: "13800003333", Password: "123456", Nickname: "充值测试"})
	tests := []struct {
		name    string
		amount  float64
		wantErr bool
	}{
		{name: "positive amount", amount: 100, wantErr: false},
		{name: "zero amount", amount: 0, wantErr: true},
		{name: "negative amount", amount: -10, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updated, _, err := svc.Recharge(context.Background(), user.ID, tt.amount)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if updated.Balance != tt.amount {
				t.Fatalf("expected balance %.2f, got %.2f", tt.amount, updated.Balance)
			}
		})
	}
}
