package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/lp/boardgame-hub/internal/constants"
	"github.com/lp/boardgame-hub/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// seed populates default users, board games, rooms and events on first boot.
func seed(ctx context.Context, db *mongo.Database, logger *slog.Logger) error {
	userColl := db.Collection("users")
	total, err := userColl.CountDocuments(ctx, bson.M{})
	if err != nil {
		return fmt.Errorf("seed count users: %w", err)
	}
	if total > 0 {
		logger.Info("seed skipped: users already exist", slog.Int64("count", total))
		return nil
	}
	hash := func(p string) (string, error) {
		b, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	now := time.Now()
	passwords := []string{"123456", "123456", "123456", "staff123", "admin123"}
	phones := []string{"13800000001", "13800000002", "13800000003", "13900000001", "13900000002"}
	nicknames := []string{"桌游小明", "拼车阿伟", "卡牌莉莉", "店员小周", "店长老王"}
	roles := []string{constants.UserRolePlayer, constants.UserRolePlayer, constants.UserRolePlayer, constants.UserRoleStaff, constants.UserRoleAdmin}
	balances := []float64{200, 100, 80, 0, 0}
	points := []int{120, 60, 200, 0, 0}
	users := make([]model.User, 0, len(phones))
	for i := range phones {
		h, err := hash(passwords[i])
		if err != nil {
			return fmt.Errorf("seed hash user %s: %w", phones[i], err)
		}
		users = append(users, model.User{
			ID: primitive.NewObjectID().Hex(), Phone: phones[i], PasswordHash: h,
			Nickname: nicknames[i], Avatar: "", Role: roles[i], Balance: balances[i],
			Points: points[i], CreatedAt: now,
		})
	}
	docs := make([]interface{}, 0, len(users))
	for i := range users {
		docs = append(docs, users[i])
	}
	if _, err := userColl.InsertMany(ctx, docs); err != nil {
		return fmt.Errorf("seed users: %w", err)
	}

	games := []model.BoardGame{
		{ID: primitive.NewObjectID().Hex(), Name: "卡坦岛", Category: constants.BoardGameCategoryStrategy, MinPlayers: 3, MaxPlayers: 4, DurationMinutes: 90, Difficulty: constants.DifficultyMedium, Description: "经典德式策略经营桌游", CoverURL: "", Stock: 6, CreatedAt: now},
		{ID: primitive.NewObjectID().Hex(), Name: "狼人杀", Category: constants.BoardGameCategoryParty, MinPlayers: 6, MaxPlayers: 12, DurationMinutes: 45, Difficulty: constants.DifficultyEasy, Description: "语言推理聚会游戏", CoverURL: "", Stock: 10, CreatedAt: now},
		{ID: primitive.NewObjectID().Hex(), Name: "龙与地下城", Category: constants.BoardGameCategoryRPG, MinPlayers: 3, MaxPlayers: 6, DurationMinutes: 180, Difficulty: constants.DifficultyHard, Description: "经典桌上角色扮演游戏", CoverURL: "", Stock: 4, CreatedAt: now},
		{ID: primitive.NewObjectID().Hex(), Name: "三国杀", Category: constants.BoardGameCategoryCard, MinPlayers: 2, MaxPlayers: 8, DurationMinutes: 40, Difficulty: constants.DifficultyMedium, Description: "卡牌身份推理游戏", CoverURL: "", Stock: 8, CreatedAt: now},
		{ID: primitive.NewObjectID().Hex(), Name: "璀璨宝石", Category: constants.BoardGameCategoryStrategy, MinPlayers: 2, MaxPlayers: 4, DurationMinutes: 30, Difficulty: constants.DifficultyEasy, Description: "轻策资源收集游戏", CoverURL: "", Stock: 5, CreatedAt: now},
	}
	docs = docs[:0]
	for i := range games {
		docs = append(docs, games[i])
	}
	if _, err := db.Collection("board_games").InsertMany(ctx, docs); err != nil {
		return fmt.Errorf("seed games: %w", err)
	}

	rooms := []model.Room{
		{ID: primitive.NewObjectID().Hex(), Name: "星光包厢", Capacity: 6, Facilities: []string{"大桌", "点歌屏", "沙发"}, PricePerHour: 68, Description: "适合 4-6 人聚会", Status: "available", CreatedAt: now},
		{ID: primitive.NewObjectID().Hex(), Name: "银河包厢", Capacity: 8, Facilities: []string{"长桌", "投影仪", "吧台"}, PricePerHour: 98, Description: "适合 6-8 人团建", Status: "available", CreatedAt: now},
		{ID: primitive.NewObjectID().Hex(), Name: "森林包厢", Capacity: 4, Facilities: []string{"双人桌", "绿植", "安静区"}, PricePerHour: 48, Description: "适合 2-4 人私密对战", Status: "available", CreatedAt: now},
	}
	docs = docs[:0]
	for i := range rooms {
		docs = append(docs, rooms[i])
	}
	if _, err := db.Collection("rooms").InsertMany(ctx, docs); err != nil {
		return fmt.Errorf("seed rooms: %w", err)
	}

	events := []model.Event{
		{ID: primitive.NewObjectID().Hex(), Title: "狼人杀锦标赛", Category: "狼人杀锦标赛", StartTime: now.Add(72 * time.Hour), SignupDeadline: now.Add(48 * time.Hour), MaxParticipants: 12, Description: "周末狼人杀积分赛，冠军颁发金狼奖牌", Registrations: []model.EventRegistration{}, CreatedAt: now},
		{ID: primitive.NewObjectID().Hex(), Title: "剧本杀推理赛", Category: "剧本杀推理赛", StartTime: now.Add(120 * time.Hour), SignupDeadline: now.Add(96 * time.Hour), MaxParticipants: 8, Description: "线下剧本杀推理挑战，最佳侦探获奖", Registrations: []model.EventRegistration{}, CreatedAt: now},
	}
	docs = docs[:0]
	for i := range events {
		docs = append(docs, events[i])
	}
	if _, err := db.Collection("events").InsertMany(ctx, docs); err != nil {
		return fmt.Errorf("seed events: %w", err)
	}

	logger.Info(fmt.Sprintf(constants.LogSeedingCompleted, len(users), len(games), len(rooms), len(events)))
	return nil
}
