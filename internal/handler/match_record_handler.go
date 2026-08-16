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

// MatchRecordHandler exposes match record and leaderboard endpoints.
type MatchRecordHandler struct {
	svc    *service.MatchRecordService
	logger *slog.Logger
}

// NewMatchRecordHandler wires the match record handler dependencies.
func NewMatchRecordHandler(svc *service.MatchRecordService, logger *slog.Logger) *MatchRecordHandler {
	return &MatchRecordHandler{svc: svc, logger: logger}
}

// Create handles POST /match-records (staff/admin).
func (h *MatchRecordHandler) Create(c *gin.Context) {
	var req dto.CreateMatchRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Fail(c, http.StatusBadRequest, constants.CodeValidation, constants.MsgValidationFailed)
		return
	}
	record, err := h.svc.Create(c.Request.Context(), &req)
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, record)
}

// Leaderboard handles GET /match-records/leaderboard.
func (h *MatchRecordHandler) Leaderboard(c *gin.Context) {
	result, err := h.svc.Leaderboard(c.Request.Context())
	if err != nil {
		c.Error(err)
		return
	}
	util.OK(c, result)
}
