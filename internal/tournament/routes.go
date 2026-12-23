package tournament

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *TournamentHandler) {
	tournaments := rg.Group("/tournaments")
	{
		tournaments.POST("", h.Create)
		tournaments.GET("", h.List)
		tournaments.GET("/:tournamentId", h.Get)
		tournaments.PUT("/:tournamentId", h.Update)
		tournaments.PATCH("/:tournamentId/status", h.UpdateStatus)
	}
}
