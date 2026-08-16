// Package router assembles the Gin engine and all route groups for boardgame-hub.
package router

import (
	"log/slog"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/lp/boardgame-hub/internal/config"
	"github.com/lp/boardgame-hub/internal/constants"
	"github.com/lp/boardgame-hub/internal/handler"
	"github.com/lp/boardgame-hub/internal/middleware"
	"github.com/lp/boardgame-hub/internal/repository"
	"github.com/lp/boardgame-hub/internal/service"
	"github.com/lp/boardgame-hub/internal/util"
	"go.mongodb.org/mongo-driver/mongo"
)

// New builds the Gin engine with all dependencies wired.
func New(cfg *config.Config, db *mongo.Database, logger *slog.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID(logger))
	r.Use(middleware.AccessLog(logger))
	r.Use(cors.New(cors.Config{
		AllowOrigins:  cfg.CORSOrigins,
		AllowMethods:  []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:  []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders: []string{"X-Request-ID"},
	}))
	r.Use(middleware.ErrorHandler())

	r.GET("/healthz", func(c *gin.Context) { util.OK(c, gin.H{"status": "ok"}) })

	// repositories
	userRepo := repository.NewUserRepository(db)
	gameRepo := repository.NewBoardGameRepository(db)
	sessionRepo := repository.NewGameSessionRepository(db)
	roomRepo := repository.NewRoomRepository(db)
	bookingRepo := repository.NewRoomBookingRepository(db)
	matchRepo := repository.NewMatchRecordRepository(db)
	eventRepo := repository.NewEventRepository(db)
	rechargeRepo := repository.NewRechargeRecordRepository(db)

	// services
	userSvc := service.NewUserService(userRepo, rechargeRepo, cfg.JWTSecret, cfg.JWTExpireHours, logger)
	gameSvc := service.NewBoardGameService(gameRepo, logger)
	roomSvc := service.NewRoomService(roomRepo, logger)
	bookingSvc := service.NewRoomBookingService(bookingRepo, roomRepo, userRepo, logger)
	sessionSvc := service.NewGameSessionService(sessionRepo, gameRepo, roomRepo, userRepo, bookingRepo, logger)
	matchSvc := service.NewMatchRecordService(matchRepo, sessionRepo, gameRepo, userRepo, logger)
	eventSvc := service.NewEventService(eventRepo, logger)

	// handlers
	userH := handler.NewUserHandler(userSvc, logger)
	gameH := handler.NewBoardGameHandler(gameSvc, logger)
	roomH := handler.NewRoomHandler(roomSvc, logger)
	bookingH := handler.NewRoomBookingHandler(bookingSvc, userSvc, logger)
	sessionH := handler.NewGameSessionHandler(sessionSvc, userSvc, logger)
	matchH := handler.NewMatchRecordHandler(matchSvc, logger)
	eventH := handler.NewEventHandler(eventSvc, userSvc, logger)

	auth := middleware.AuthRequired(cfg.JWTSecret, logger)
	requireStaff := middleware.RequireRole(logger, constants.UserRoleStaff, constants.UserRoleAdmin)
	loginLimiter := middleware.RateLimit(middleware.NewRateLimiter(cfg.LoginRateLimit, time.Minute), logger)
	apiLimiter := middleware.RateLimit(middleware.NewRateLimiter(cfg.RateLimitPerMin, time.Minute), logger)

	v1 := r.Group("/api/v1")
	{
		RegisterUserRoutes(v1, userH, auth, loginLimiter, apiLimiter)
		RegisterBoardGameRoutes(v1, gameH, auth, requireStaff, apiLimiter)
		RegisterRoomRoutes(v1, roomH, auth, requireStaff, apiLimiter)
		RegisterGameSessionRoutes(v1, sessionH, auth, apiLimiter)
		RegisterRoomBookingRoutes(v1, bookingH, auth, requireStaff, apiLimiter)
		RegisterMatchRecordRoutes(v1, matchH, auth, requireStaff, apiLimiter)
		RegisterEventRoutes(v1, eventH, auth, requireStaff, apiLimiter)
	}
	return r
}
