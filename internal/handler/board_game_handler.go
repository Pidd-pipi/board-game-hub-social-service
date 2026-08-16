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

// BoardGameHandler exposes board game endpoints.
type BoardGameHandler struct {
	svc    *service.BoardGameService
	logger *slog.Logger
}

// NewBoardGameHandler wires the board game handler dependencies.
func NewBoardGameHandler(svc *service.BoardGameService, logger *slog.Logger) *BoardGameHandler {
	return &BoardGameHandler{svc: svc, logger: logger}
}

// Create handles POST /board-games (staff/admin).
func (h *BoardGameHandler) Create(c *gin.Context) {
	var req dto.CreateBoardGameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, http.StatusBadRequest, constants.CodeValidation, constants.MsgValidationFailed)
		return
	}
	game, err := h.svc.Create(c.Request.Context(), &req)
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, game)
}

// Get handles GET /board-games/:id.
func (h *BoardGameHandler) Get(c *gin.Context) {
	game, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, game)
}

// List handles GET /board-games.
func (h *BoardGameHandler) List(c *gin.Context) {
	var q dto.ListBoardGameQuery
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

// UpdateStock handles PUT /board-games/:id/stock (staff/admin).
func (h *BoardGameHandler) UpdateStock(c *gin.Context) {
	var req dto.UpdateStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, http.StatusBadRequest, constants.CodeValidation, constants.MsgValidationFailed)
		return
	}
	game, err := h.svc.UpdateStock(c.Request.Context(), c.Param("id"), req.Stock)
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, game)
}
