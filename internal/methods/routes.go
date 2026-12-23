package methods

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	methodsGroup := rg.Group("/methods")
	{
		methodsGroup.GET("", h.List)
		methodsGroup.POST("", h.MethodNotAllowed)
		methodsGroup.PUT("", h.MethodNotAllowed)
		methodsGroup.DELETE("", h.MethodNotAllowed)
		methodsGroup.PATCH("", h.MethodNotAllowed)

		methodsGroup.POST("/apply", h.Apply)
	}
}
