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

// RoomBookingHandler exposes booth reservation endpoints.
type RoomBookingHandler struct {
	svc    *service.RoomBookingService
	users  *service.UserService
	logger *slog.Logger
}

// NewRoomBookingHandler wires the room booking handler dependencies.
func NewRoomBookingHandler(svc *service.RoomBookingService, users *service.UserService, logger *slog.Logger) *RoomBookingHandler {
	return &RoomBookingHandler{svc: svc, users: users, logger: logger}
}

// Create handles POST /room-bookings.
func (h *RoomBookingHandler) Create(c *gin.Context) {
	user := h.requireUser(c)
	if user == nil {
		return
	}
	var req dto.CreateRoomBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, http.StatusBadRequest, constants.CodeValidation, constants.MsgValidationFailed)
		return
	}
	booking, err := h.svc.Create(c.Request.Context(), user, &req)
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, booking)
}

// ListMy handles GET /room-bookings/me.
func (h *RoomBookingHandler) ListMy(c *gin.Context) {
	userID, err := middleware.CurrentUserID(c)
	if err != nil {
		util.Fail(c, http.StatusUnauthorized, constants.CodeUnauthorized, constants.MsgUnauthorized)
		return
	}
	var q dto.PageQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		util.Fail(c, http.StatusBadRequest, constants.CodeValidation, constants.MsgValidationFailed)
		return
	}
	result, err := h.svc.ListByUser(c.Request.Context(), userID, &q)
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, result)
}

// Confirm handles POST /room-bookings/:id/confirm (staff/admin).
func (h *RoomBookingHandler) Confirm(c *gin.Context) {
	booking, err := h.svc.Confirm(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, booking)
}

// Complete handles POST /room-bookings/:id/complete (staff/admin).
func (h *RoomBookingHandler) Complete(c *gin.Context) {
	booking, err := h.svc.Complete(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, booking)
}

// Cancel handles POST /room-bookings/:id/cancel.
func (h *RoomBookingHandler) Cancel(c *gin.Context) {
	userID, err := middleware.CurrentUserID(c)
	if err != nil {
		util.Fail(c, http.StatusUnauthorized, constants.CodeUnauthorized, constants.MsgUnauthorized)
		return
	}
	booking, err := h.svc.Cancel(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, booking)
}

func (h *RoomBookingHandler) requireUser(c *gin.Context) *model.User {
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
