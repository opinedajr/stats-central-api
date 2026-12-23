package di

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/opinedajr/stats-central-api/internal/analyse"
	"github.com/opinedajr/stats-central-api/internal/healthcheck"
	"github.com/opinedajr/stats-central-api/internal/infrastructure/database"
	"github.com/opinedajr/stats-central-api/internal/match"
	"github.com/opinedajr/stats-central-api/internal/methods"
	"github.com/opinedajr/stats-central-api/internal/rounds"
	"github.com/opinedajr/stats-central-api/internal/shared/config"
	sloglogger "github.com/opinedajr/stats-central-api/internal/shared/logger"
	"github.com/opinedajr/stats-central-api/internal/shared/provider"
	"github.com/opinedajr/stats-central-api/internal/shared/provider/apifootball"
	"github.com/opinedajr/stats-central-api/internal/teams"
	"github.com/opinedajr/stats-central-api/internal/tournament"
)

type Container struct {
	config           *config.Config
	logger           sloglogger.Logger
	db               *gorm.DB
	dbConn           database.DatabaseConnection
	externalProvider provider.Provider
	repositories     *RepositoryDependencies
	services         *ServiceDependencies
	handlers         *HandlerDependencies
}

type RepositoryDependencies struct {
	tournamentRepository tournament.Repository
	teamsRepository      teams.Repository
	matchRepository      match.Repository
	statsRepository      analyse.StatsRepository
	roundsRepository     rounds.Repository
	methodsRepository    methods.Repository
}

type HandlerDependencies struct {
	healthcheckHandler *healthcheck.Handler
	tournamentHandler  *tournament.TournamentHandler
	teamsHandler       *teams.TeamHandler
	matchHandler       *match.MatchHandler
	analyseHandler     *analyse.AnalyseHandler
	roundsHandler      *rounds.Handler
	methodsHandler     *methods.Handler
}

type ServiceDependencies struct {
	healthcheckService healthcheck.Service
	tournamentService  tournament.Service
	teamsService       teams.Service
	matchService       match.Service
	analyseService     analyse.Service
	roundsService      rounds.Service
	methodsService     methods.Service
}

func NewContainer() *Container {
	return &Container{
		repositories: &RepositoryDependencies{},
		services:     &ServiceDependencies{},
		handlers:     &HandlerDependencies{},
	}
}

func (c *Container) Config() *config.Config {
	if c.config == nil {
		cfg, err := config.Load()
		if err != nil {
			panic("failed to load config: " + err.Error())
		}
		c.config = cfg
	}
	return c.config
}

func (c *Container) Logger() sloglogger.Logger {
	if c.logger == nil {
		cfg := c.Config()
		c.logger = sloglogger.NewLogger(cfg.Logging.Level)
	}
	return c.logger
}

func (c *Container) DB() *gorm.DB {
	if c.db == nil {
		ctx := context.Background()
		var dbConn database.DatabaseConnection

		switch c.Config().Database.Driver {
		case "mysql":
			dbConn = database.NewMySQLDatabase(c.Config().Database, c.Logger())
		case "postgres":
			dbConn = database.NewPostgresDatabase(c.Config().Database, c.Logger())
		case "sqlite":
			dbConn = database.NewSQLiteDatabase(c.Config().Database, c.Logger())
		default:
			panic(fmt.Sprintf("unsupported database driver: %s", c.Config().Database.Driver))
		}

		db, err := dbConn.Connect(ctx)
		if err != nil {
			panic("failed to connect to database: " + err.Error())
		}

		c.db = db
		c.dbConn = dbConn
	}
	return c.db
}

func (c *Container) HealthCheckService() healthcheck.Service {
	if c.services.healthcheckService == nil {
		_ = c.DB()
		c.services.healthcheckService = healthcheck.NewHealthCheckService(c.dbConn)
	}
	return c.services.healthcheckService
}

func (c *Container) HealthCheckHandler() *healthcheck.Handler {
	if c.handlers.healthcheckHandler == nil {
		c.handlers.healthcheckHandler = healthcheck.NewHandler(c.HealthCheckService())
	}
	return c.handlers.healthcheckHandler
}

func (c *Container) TournamentRepository() tournament.Repository {
	if c.repositories.tournamentRepository == nil {
		c.repositories.tournamentRepository = tournament.NewMysqlRepository(c.DB())
	}
	return c.repositories.tournamentRepository
}

func (c *Container) TournamentService() tournament.Service {
	if c.services.tournamentService == nil {
		c.services.tournamentService = tournament.NewService(c.TournamentRepository(), c.Logger())
	}
	return c.services.tournamentService
}

func (c *Container) TournamentHandler() *tournament.TournamentHandler {
	if c.handlers.tournamentHandler == nil {
		c.handlers.tournamentHandler = tournament.NewTournamentHandler(c.TournamentService(), c.Logger())
	}
	return c.handlers.tournamentHandler
}

func (c *Container) TeamsRepository() teams.Repository {
	if c.repositories.teamsRepository == nil {
		c.repositories.teamsRepository = teams.NewMysqlRepository(c.DB())
	}
	return c.repositories.teamsRepository
}

func (c *Container) TeamsService() teams.Service {
	if c.services.teamsService == nil {
		c.services.teamsService = teams.NewService(c.TeamsRepository(), c.Logger())
	}
	return c.services.teamsService
}

func (c *Container) TeamsHandler() *teams.TeamHandler {
	if c.handlers.teamsHandler == nil {
		c.handlers.teamsHandler = teams.NewTeamHandler(c.TeamsService(), c.Logger())
	}
	return c.handlers.teamsHandler
}

func (c *Container) MatchRepository() match.Repository {
	if c.repositories.matchRepository == nil {
		c.repositories.matchRepository = match.NewMysqlRepository(c.DB())
	}
	return c.repositories.matchRepository
}

func (c *Container) MatchService() match.Service {
	if c.services.matchService == nil {
		c.services.matchService = match.NewService(c.MatchRepository(), c.Logger())
	}
	return c.services.matchService
}

func (c *Container) MatchHandler() *match.MatchHandler {
	if c.handlers.matchHandler == nil {
		c.handlers.matchHandler = match.NewMatchHandler(c.MatchService(), c.Logger())
	}
	return c.handlers.matchHandler
}

func (c *Container) StatsRepository() analyse.StatsRepository {
	if c.repositories.statsRepository == nil {
		c.repositories.statsRepository = analyse.NewMysqlStatsRepository(c.DB())
	}
	return c.repositories.statsRepository
}

func (c *Container) AnalyseService() analyse.Service {
	if c.services.analyseService == nil {
		c.services.analyseService = analyse.NewAnalyseService(c.StatsRepository(), c.MatchRepository(), c.TeamsRepository())
	}
	return c.services.analyseService
}

func (c *Container) AnalyseHandler() *analyse.AnalyseHandler {
	if c.handlers.analyseHandler == nil {
		c.handlers.analyseHandler = analyse.NewAnalyseHandler(c.AnalyseService(), c.Logger())
	}
	return c.handlers.analyseHandler
}

func (c *Container) ExternalProvider() provider.Provider {
	if c.externalProvider == nil {
		cfg := c.Config().Provider
		switch cfg.Provider {
		case "apifootball":
			client, err := apifootball.NewClient(cfg)
			if err != nil {
				panic("failed to create external provider: " + err.Error())
			}
			c.externalProvider = client
		default:
			panic(fmt.Sprintf("unsupported provider: %s", cfg.Provider))
		}
	}
	return c.externalProvider
}

func (c *Container) RoundsRepository() rounds.Repository {
	if c.repositories.roundsRepository == nil {
		c.repositories.roundsRepository = rounds.NewMysqlRepository(c.DB())
	}
	return c.repositories.roundsRepository
}

func (c *Container) RoundsService() rounds.Service {
	if c.services.roundsService == nil {
		c.services.roundsService = rounds.NewService(c.RoundsRepository(), c.TournamentRepository(), c.TeamsRepository(), c.MatchRepository(), c.ExternalProvider(), c.Logger())
	}
	return c.services.roundsService
}

func (c *Container) RoundsHandler() *rounds.Handler {
	if c.handlers.roundsHandler == nil {
		c.handlers.roundsHandler = rounds.NewHandler(c.RoundsService(), c.Logger())
	}
	return c.handlers.roundsHandler
}

func (c *Container) MethodsRepository() methods.Repository {
	if c.repositories.methodsRepository == nil {
		c.repositories.methodsRepository = methods.NewMysqlRepository(c.DB())
	}
	return c.repositories.methodsRepository
}

func (c *Container) MethodsService() methods.Service {
	if c.services.methodsService == nil {
		c.services.methodsService = methods.NewService(c.MethodsRepository(), c.MatchService(), c.StatsRepository())
	}
	return c.services.methodsService
}

func (c *Container) MethodsHandler() *methods.Handler {
	if c.handlers.methodsHandler == nil {
		c.handlers.methodsHandler = methods.NewHandler(c.MethodsService(), c.Logger())
	}
	return c.handlers.methodsHandler
}
