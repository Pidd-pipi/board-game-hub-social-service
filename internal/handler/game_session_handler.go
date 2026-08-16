package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lp/boardgame-hub/internal/constants"
	"github.com/lp/boardgame-hub/internal/dto"
	"github.com/lp/boardgame-hub/internal/middleware"
	"github.com/lp/boardgame-hub/internal/model"
	"github.com/lp/boardgame-hub/internal/service"
	"github.com/lp/boardgame-hub/internal/util"
)

// GameSessionHandler exposes game session endpoints.
type GameSessionHandler struct {
	svc    *service.GameSessionService
	users  *service.UserService
	logger *slog.Logger
}

// NewGameSessionHandler wires the game session handler dependencies.
func NewGameSessionHandler(svc *service.GameSessionService, users *service.UserService, logger *slog.Logger) *GameSessionHandler {
	return &GameSessionHandler{svc: svc, users: users, logger: logger}
}

// Create handles POST /game-sessions.
func (h *GameSessionHandler) Create(c *gin.Context) {
	user := h.requireUser(c)
	if user == nil {
		return
	}
	var req dto.CreateGameSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, http.StatusBadRequest, constants.CodeValidation, constants.MsgValidationFailed)
		return
	}
	session, err := h.svc.Create(c.Request.Context(), user, &req)
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, session)
}

// List handles GET /game-sessions.
func (h *GameSessionHandler) List(c *gin.Context) {
	var q dto.ListGameSessionQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		util.Fail(c, http.StatusBadRequest, constants.CodeValidation, constants.MsgValidationFailed)
		return
	}
	result, err := h.svc.List(c.Request.Context(), &q)
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, result)
}

// Get handles GET /game-sessions/:id.
func (h *GameSessionHandler) Get(c *gin.Context) {
	session, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, session)
}

// Join handles POST /game-sessions/:id/join.
func (h *GameSessionHandler) Join(c *gin.Context) {
	user := h.requireUser(c)
	if user == nil {
		return
	}
	session, err := h.svc.Join(c.Request.Context(), user, c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, session)
}

// Quit handles POST /game-sessions/:id/quit.
func (h *GameSessionHandler) Quit(c *gin.Context) {
	userID, err := middleware.CurrentUserID(c)
	if err != nil {
		util.Fail(c, http.StatusUnauthorized, constants.CodeUnauthorized, constants.MsgUnauthorized)
		return
	}
	session, err := h.svc.Quit(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, session)
}

// Cancel handles POST /game-sessions/:id/cancel.
func (h *GameSessionHandler) Cancel(c *gin.Context) {
	user := h.requireUser(c)
	if user == nil {
		return
	}
	session, err := h.svc.Cancel(c.Request.Context(), user, c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, session)
}

func (h *GameSessionHandler) requireUser(c *gin.Context) *model.User {
	userID, err := middleware.CurrentUserID(c)
	if err != nil {
		util.Fail(c, http.StatusUnauthorized, constants.CodeUnauthorized, constants.MsgUnauthorized)
		return nil
	}
	user, err := h.users.GetProfile(c.Request.Context(), userID)
	if err != nil {
		c.Error(err)
		return nil
	}
	return user
}
