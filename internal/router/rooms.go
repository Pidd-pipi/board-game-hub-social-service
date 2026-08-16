package router

import (
	"github.com/gin-gonic/gin"
	"github.com/lp/boardgame-hub/internal/handler"
)

// RegisterRoomRoutes registers booth endpoints.
func RegisterRoomRoutes(g *gin.RouterGroup, h *handler.RoomHandler, auth, requireStaff, apiLimiter gin.HandlerFunc) {
	rooms := g.Group("/rooms")
	{
		rooms.GET("", apiLimiter, h.List)
		staff := rooms.Group("", auth, requireStaff)
		{
			staff.POST("", apiLimiter, h.Create)
		}
	}
}
