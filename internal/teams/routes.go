package teams

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *TeamHandler) {
	teamsGroup := rg.Group("/teams")
	{
		teamsGroup.GET("", h.List)
		teamsGroup.POST("", h.MethodNotAllowed)
		teamsGroup.PUT("", h.MethodNotAllowed)
		teamsGroup.DELETE("", h.MethodNotAllowed)
		teamsGroup.PATCH("", h.MethodNotAllowed)

		teamsGroup.GET("/:teamId", h.Get)
		teamsGroup.POST("/:teamId", h.MethodNotAllowed)
		teamsGroup.PUT("/:teamId", h.MethodNotAllowed)
		teamsGroup.DELETE("/:teamId", h.MethodNotAllowed)
		teamsGroup.PATCH("/:teamId", h.MethodNotAllowed)
	}
}
