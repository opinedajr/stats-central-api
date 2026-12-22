package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/opinedajr/stats-central-api/internal/di"
)

func main() {
	container := di.NewContainer()
	port := container.Config().Server.Port
	r := gin.Default()

	r.GET("/health", container.HealthCheckHandler().Handle)

	v1 := r.Group("/v1")
	{
		tournaments := v1.Group("/tournaments")
		{
			tournaments.POST("", container.TournamentHandler().Create)
			tournaments.GET("", container.TournamentHandler().List)
			tournaments.GET("/:tournamentId", container.TournamentHandler().Get)
			tournaments.PUT("/:tournamentId", container.TournamentHandler().Update)
			tournaments.PATCH("/:tournamentId/status", container.TournamentHandler().UpdateStatus)
		}

		teams := v1.Group("/teams")
		{
			teams.GET("", container.TeamsHandler().List)
			teams.POST("", container.TeamsHandler().MethodNotAllowed)
			teams.PUT("", container.TeamsHandler().MethodNotAllowed)
			teams.DELETE("", container.TeamsHandler().MethodNotAllowed)
			teams.PATCH("", container.TeamsHandler().MethodNotAllowed)

			teams.GET("/:teamId", container.TeamsHandler().Get)
			teams.POST("/:teamId", container.TeamsHandler().MethodNotAllowed)
			teams.PUT("/:teamId", container.TeamsHandler().MethodNotAllowed)
			teams.DELETE("/:teamId", container.TeamsHandler().MethodNotAllowed)
			teams.PATCH("/:teamId", container.TeamsHandler().MethodNotAllowed)

			analysis := teams.Group("/:teamId/analysis")
			{
				analysis.GET("", container.AnalyseHandler().TeamTournamentAnalysis)
				analysis.POST("", container.AnalyseHandler().MethodNotAllowed)
				analysis.PUT("", container.AnalyseHandler().MethodNotAllowed)
				analysis.DELETE("", container.AnalyseHandler().MethodNotAllowed)
				analysis.PATCH("", container.AnalyseHandler().MethodNotAllowed)
			}
		}

		matches := v1.Group("/matches")
		{
			matches.GET("", container.MatchHandler().List)
			matches.POST("", container.MatchHandler().MethodNotAllowed)
			matches.PUT("", container.MatchHandler().MethodNotAllowed)
			matches.DELETE("", container.MatchHandler().MethodNotAllowed)
			matches.PATCH("", container.MatchHandler().MethodNotAllowed)
		}

		rounds := v1.Group("/rounds")
		{
			rounds.GET("", container.RoundsHandler().List)
			rounds.POST("", container.RoundsHandler().Import)
			rounds.PUT("", container.RoundsHandler().MethodNotAllowed)
			rounds.DELETE("", container.RoundsHandler().MethodNotAllowed)
			rounds.PATCH("", container.RoundsHandler().MethodNotAllowed)
			rounds.PUT("/update", container.RoundsHandler().Update)
		}

		teamStats := v1.Group("/team-stats")
		{
			teamStats.PUT("", container.AnalyseHandler().RecalculateTeamStats)
		}

		methods := v1.Group("/methods")
		{
			methods.GET("", container.MethodsHandler().List)
			methods.POST("", container.MethodsHandler().MethodNotAllowed)
			methods.PUT("", container.MethodsHandler().MethodNotAllowed)
			methods.DELETE("", container.MethodsHandler().MethodNotAllowed)
			methods.PATCH("", container.MethodsHandler().MethodNotAllowed)

			methods.POST("/apply", container.MethodsHandler().Apply)
		}
	}

	log.Fatal(r.Run(":" + port))
}
