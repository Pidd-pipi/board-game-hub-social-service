package router

import (
	"github.com/gin-gonic/gin"
	"github.com/lp/boardgame-hub/internal/handler"
)

// RegisterGameSessionRoutes registers game session endpoints.
func RegisterGameSessionRoutes(g *gin.RouterGroup, h *handler.GameSessionHandler, auth, apiLimiter gin.HandlerFunc) {
	sessions := g.Group("/game-sessions")
	{
		sessions.GET("", apiLimiter, h.List)
		sessions.GET("/:id", apiLimiter, h.Get)
		authed := sessions.Group("", auth)
		{
			authed.POST("", apiLimiter, h.Create)
			authed.POST("/:id/join", apiLimiter, h.Join)
			authed.POST("/:id/quit", apiLimiter, h.Quit)
			authed.POST("/:id/cancel", apiLimiter, h.Cancel)
		}
	}
}
