package router

import (
	"github.com/gin-gonic/gin"
	"github.com/lp/boardgame-hub/internal/handler"
)

// RegisterRoomBookingRoutes registers booth reservation endpoints.
func RegisterRoomBookingRoutes(g *gin.RouterGroup, h *handler.RoomBookingHandler, auth, requireStaff, apiLimiter gin.HandlerFunc) {
	bookings := g.Group("/room-bookings")
	{
		me := bookings.Group("/me", auth)
		{
			me.GET("", apiLimiter, h.ListMy)
		}
		authed := bookings.Group("", auth)
		{
			authed.POST("", apiLimiter, h.Create)
			authed.POST("/:id/cancel", apiLimiter, h.Cancel)
		}
		staff := bookings.Group("", auth, requireStaff)
		{
			staff.POST("/:id/confirm", apiLimiter, h.Confirm)
			staff.POST("/:id/complete", apiLimiter, h.Complete)
		}
	}
}
