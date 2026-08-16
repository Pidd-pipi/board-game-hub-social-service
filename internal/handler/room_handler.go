package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lp/boardgame-hub/internal/constants"
	"github.com/lp/boardgame-hub/internal/dto"
	"github.com/lp/boardgame-hub/internal/service"
	"github.com/lp/boardgame-hub/internal/util"
)

// RoomHandler exposes booth endpoints.
type RoomHandler struct {
	svc    *service.RoomService
	logger *slog.Logger
}

// NewRoomHandler wires the room handler dependencies.
func NewRoomHandler(svc *service.RoomService, logger *slog.Logger) *RoomHandler {
	return &RoomHandler{svc: svc, logger: logger}
}

// Create handles POST /rooms (staff/admin).
func (h *RoomHandler) Create(c *gin.Context) {
	var req dto.CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, http.StatusBadRequest, constants.CodeValidation, constants.MsgValidationFailed)
		return
	}
	room, err := h.svc.Create(c.Request.Context(), &req)
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, room)
}

// List handles GET /rooms.
func (h *RoomHandler) List(c *gin.Context) {
	rooms, err := h.svc.List(c.Request.Context())
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, rooms)
}
