package router

import (
	"github.com/gin-gonic/gin"
	"github.com/lp/boardgame-hub/internal/handler"
)

// RegisterMatchRecordRoutes registers match record and leaderboard endpoints.
func RegisterMatchRecordRoutes(g *gin.RouterGroup, h *handler.MatchRecordHandler, auth, requireStaff, apiLimiter gin.HandlerFunc) {
	records := g.Group("/match-records")
	{
		records.GET("/leaderboard", apiLimiter, h.Leaderboard)
		staff := records.Group("", auth, requireStaff)
		{
			staff.POST("", apiLimiter, h.Create)
		}
	}
}
