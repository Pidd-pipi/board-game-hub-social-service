package router

import (
	"github.com/gin-gonic/gin"
	"github.com/lp/boardgame-hub/internal/handler"
)

// RegisterBoardGameRoutes registers board game endpoints.
func RegisterBoardGameRoutes(g *gin.RouterGroup, h *handler.BoardGameHandler, auth, requireStaff, apiLimiter gin.HandlerFunc) {
	games := g.Group("/board-games")
	{
		games.GET("", apiLimiter, h.List)
		games.GET("/:id", apiLimiter, h.Get)
		staff := games.Group("", auth, requireStaff)
		{
			staff.POST("", apiLimiter, h.Create)
			staff.PUT("/:id/stock", apiLimiter, h.UpdateStock)
		}
	}
}
