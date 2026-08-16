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

// EventHandler exposes event endpoints.
type EventHandler struct {
	svc    *service.EventService
	users  *service.UserService
	logger *slog.Logger
}

// NewEventHandler wires the event handler dependencies.
func NewEventHandler(svc *service.EventService, users *service.UserService, logger *slog.Logger) *EventHandler {
	return &EventHandler{svc: svc, users: users, logger: logger}
}

// Create handles POST /events (staff/admin).
func (h *EventHandler) Create(c *gin.Context) {
	var req dto.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, http.StatusBadRequest, constants.CodeValidation, constants.MsgValidationFailed)
		return
	}
	event, err := h.svc.Create(c.Request.Context(), &req)
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, event)
}

// List handles GET /events.
func (h *EventHandler) List(c *gin.Context) {
	var q dto.PageQuery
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

// Get handles GET /events/:id.
func (h *EventHandler) Get(c *gin.Context) {
	event, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, event)
}

// Signup handles POST /events/:id/signup.
func (h *EventHandler) Signup(c *gin.Context) {
	user := h.requireUser(c)
	if user == nil {
		return
	}
	event, err := h.svc.Signup(c.Request.Context(), user, c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, event)
}

// RecordScore handles POST /events/:id/score (staff/admin).
func (h *EventHandler) RecordScore(c *gin.Context) {
	var req dto.ScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, http.StatusBadRequest, constants.CodeValidation, constants.MsgValidationFailed)
		return
	}
	event, err := h.svc.RecordScore(c.Request.Context(), c.Param("id"), &req)
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, event)
}

func (h *EventHandler) requireUser(c *gin.Context) *model.User {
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
