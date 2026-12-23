package analyse

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *AnalyseHandler) {
	analysis := rg.Group("/teams/:teamId/analysis")
	{
		analysis.GET("", h.TeamTournamentAnalysis)
		analysis.POST("", h.MethodNotAllowed)
		analysis.PUT("", h.MethodNotAllowed)
		analysis.DELETE("", h.MethodNotAllowed)
		analysis.PATCH("", h.MethodNotAllowed)
	}

	teamStats := rg.Group("/team-stats")
	{
		teamStats.PUT("", h.RecalculateTeamStats)
	}
}
