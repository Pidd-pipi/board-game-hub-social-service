// Package service implements the business logic for boardgame-hub.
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
	"github.com/lp/boardgame-hub/internal/util"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// UserRepository is the data access contract for user documents.
type UserRepository interface {
	Create(ctx context.Context, u *model.User) error
	FindByPhone(ctx context.Context, phone string) (*model.User, error)
	FindByID(ctx context.Context, id string) (*model.User, error)
	UpdateProfile(ctx context.Context, id, nickname, avatar string) error
	UpdateBalance(ctx context.Context, id string, delta float64, points int) error
	AddPoints(ctx context.Context, id string, points int) error
	Count(ctx context.Context) (int64, error)
}

// RechargeRecordRepository is the data access contract for recharge records.
type RechargeRecordRepository interface {
	Create(ctx context.Context, rec *model.RechargeRecord) error
	ListByUser(ctx context.Context, userID string) ([]model.RechargeRecord, error)
}

// UserService coordinates member registration, login, profile and recharge flows.
type UserService struct {
	users     UserRepository
	recharges RechargeRecordRepository
	jwtSecret string
	jwtExpire int
	logger    *slog.Logger
}

// NewUserService wires the user service dependencies.
func NewUserService(users UserRepository, recharges RechargeRecordRepository, jwtSecret string, jwtExpire int, logger *slog.Logger) *UserService {
	return &UserService{users: users, recharges: recharges, jwtSecret: jwtSecret, jwtExpire: jwtExpire, logger: logger}
}

// Register creates a new player account.
func (s *UserService) Register(ctx context.Context, req *dto.RegisterRequest) (*model.User, error) {
	if _, err := s.users.FindByPhone(ctx, req.Phone); err == nil {
		return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgPhoneAlreadyUsed, nil)
	} else if !errors.Is(err, util.ErrNotFound) {
		return nil, util.WrapAppError(fmt.Errorf("user register lookup: %w", err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("user register hash: %w", err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	user := &model.User{
		ID:           primitive.NewObjectID().Hex(),
		Phone:        req.Phone,
		PasswordHash: string(hash),
		Nickname:     req.Nickname,
		Avatar:       "",
		Role:         constants.UserRolePlayer,
		Balance:      0,
		Points:       0,
		CreatedAt:    time.Now(),
	}
	if err := s.users.Create(ctx, user); err != nil {
		if errors.Is(err, util.ErrConflict) {
			return nil, util.NewAppError(409, constants.CodeConflict, constants.MsgPhoneAlreadyUsed, err)
		}
		s.logger.Error(fmt.Sprintf(constants.LogUserRegisterFailed, req.Phone, err))
		return nil, util.WrapAppError(fmt.Errorf("user register create: %w", err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogUserRegisterSuccess, req.Phone, user.ID))
	return user, nil
}

// Login verifies credentials and returns a JWT plus profile.
func (s *UserService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := s.users.FindByPhone(ctx, req.Phone)
	if err != nil {
		s.logger.Info(fmt.Sprintf(constants.LogUserLoginFailed, req.Phone, "user not found"))
		return nil, util.NewAppError(401, constants.CodeUnauthorized, constants.MsgPhoneOrPassword, nil)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		s.logger.Info(fmt.Sprintf(constants.LogUserLoginFailed, req.Phone, "password mismatch"))
		return nil, util.NewAppError(401, constants.CodeUnauthorized, constants.MsgPhoneOrPassword, nil)
	}
	token, err := util.GenerateToken(s.jwtSecret, user.ID, user.Phone, user.Role, s.jwtExpire)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("user login token: %w", err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogUserLoginSuccess, req.Phone, user.ID, user.Role))
	return &dto.LoginResponse{Token: token, User: ToUserView(user)}, nil
}

// GetProfile returns the current user profile.
func (s *UserService) GetProfile(ctx context.Context, userID string) (*model.User, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("user[id=%s] get profile: %w", userID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	return user, nil
}

// UpdateProfile updates nickname/avatar of the current user.
func (s *UserService) UpdateProfile(ctx context.Context, userID string, req *dto.UpdateProfileRequest) (*model.User, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, util.WrapAppError(fmt.Errorf("user[id=%s] update profile find: %w", userID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	nickname := user.Nickname
	if req.Nickname != "" {
		nickname = req.Nickname
	}
	avatar := req.Avatar
	if avatar == "" {
		avatar = user.Avatar
	}
	if err := s.users.UpdateProfile(ctx, userID, nickname, avatar); err != nil {
		return nil, util.WrapAppError(fmt.Errorf("user[id=%s] update profile: %w", userID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	s.logger.Info(fmt.Sprintf(constants.LogUserProfileUpdateSuccess, userID))
	user.Nickname = nickname
	user.Avatar = avatar
	return user, nil
}

// Recharge tops up the member balance and grants points.
func (s *UserService) Recharge(ctx context.Context, userID string, amount float64) (*model.User, *model.RechargeRecord, error) {
	if amount <= 0 {
		return nil, nil, util.NewAppError(400, constants.CodeBadRequest, constants.MsgRechargeAmount, nil)
	}
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, nil, util.WrapAppError(fmt.Errorf("user[id=%s] recharge find: %w", userID, err), 404, constants.CodeNotFound, constants.MsgNotFound)
	}
	points := int(amount)
	if err := s.users.UpdateBalance(ctx, userID, amount, points); err != nil {
		s.logger.Error(fmt.Sprintf(constants.LogUserRechargeFailed, userID, amount, err))
		return nil, nil, util.WrapAppError(fmt.Errorf("user[id=%s] recharge update balance: %w", userID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	rec := &model.RechargeRecord{
		ID:        primitive.NewObjectID().Hex(),
		UserID:    userID,
		Amount:    amount,
		Points:    points,
		CreatedAt: time.Now(),
	}
	if err := s.recharges.Create(ctx, rec); err != nil {
		// Best-effort compensation: revert the balance/points increment when the
		// ledger record could not be written (standalone Mongo has no transactions).
		if rerr := s.users.UpdateBalance(ctx, userID, -amount, -points); rerr != nil {
			s.logger.Error(fmt.Sprintf(constants.LogUserRechargeFailed, userID, amount, rerr))
		}
		return nil, nil, util.WrapAppError(fmt.Errorf("user[id=%s] recharge record: %w", userID, err), 500, constants.CodeInternalError, constants.MsgInternalError)
	}
	user.Balance += amount
	user.Points += points
	s.logger.Info(fmt.Sprintf(constants.LogUserRechargeSuccess, userID, amount, user.Balance, user.Points))
	return user, rec, nil
}

// ToUserView converts a user model into the public view.
func ToUserView(u *model.User) *dto.UserView {
	if u == nil {
		return nil
	}
	return &dto.UserView{
		ID: u.ID, Phone: u.Phone, Nickname: u.Nickname, Avatar: u.Avatar,
		Role: u.Role, Balance: u.Balance, Points: u.Points,
	}
}
