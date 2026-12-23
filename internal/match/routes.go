package match

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *MatchHandler) {
	matches := rg.Group("/matches")
	{
		matches.GET("", h.List)
		matches.POST("", h.MethodNotAllowed)
		matches.PUT("", h.MethodNotAllowed)
		matches.DELETE("", h.MethodNotAllowed)
		matches.PATCH("", h.MethodNotAllowed)
	}
}
