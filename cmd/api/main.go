package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/opinedajr/stats-central-api/internal/analyse"
	"github.com/opinedajr/stats-central-api/internal/di"
	"github.com/opinedajr/stats-central-api/internal/healthcheck"
	"github.com/opinedajr/stats-central-api/internal/match"
	"github.com/opinedajr/stats-central-api/internal/methods"
	"github.com/opinedajr/stats-central-api/internal/rounds"
	"github.com/opinedajr/stats-central-api/internal/teams"
	"github.com/opinedajr/stats-central-api/internal/tournament"
)

func main() {
	container := di.NewContainer()
	port := container.Config().Server.Port
	r := gin.Default()

	healthcheck.RegisterRoutes(r, container.HealthCheckHandler())

	v1 := r.Group("/v1")
	tournament.RegisterRoutes(v1, container.TournamentHandler())
	teams.RegisterRoutes(v1, container.TeamsHandler())
	match.RegisterRoutes(v1, container.MatchHandler())
	rounds.RegisterRoutes(v1, container.RoundsHandler())
	analyse.RegisterRoutes(v1, container.AnalyseHandler())
	methods.RegisterRoutes(v1, container.MethodsHandler())

	log.Fatal(r.Run(":" + port))
}
