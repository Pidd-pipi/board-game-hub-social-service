package router

import (
	"github.com/gin-gonic/gin"
	"github.com/lp/boardgame-hub/internal/handler"
)

// RegisterEventRoutes registers event endpoints.
func RegisterEventRoutes(g *gin.RouterGroup, h *handler.EventHandler, auth, requireStaff, apiLimiter gin.HandlerFunc) {
	events := g.Group("/events")
	{
		events.GET("", apiLimiter, h.List)
		events.GET("/:id", apiLimiter, h.Get)
		authed := events.Group("", auth)
		{
			authed.POST("/:id/signup", apiLimiter, h.Signup)
		}
		staff := events.Group("", auth, requireStaff)
		{
			staff.POST("", apiLimiter, h.Create)
			staff.POST("/:id/score", apiLimiter, h.RecordScore)
		}
	}
}
