package rounds

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	roundsGroup := rg.Group("/rounds")
	{
		roundsGroup.GET("", h.List)
		roundsGroup.POST("", h.Import)
		roundsGroup.PUT("", h.MethodNotAllowed)
		roundsGroup.DELETE("", h.MethodNotAllowed)
		roundsGroup.PATCH("", h.MethodNotAllowed)
		roundsGroup.PUT("/update", h.Update)
	}
}
