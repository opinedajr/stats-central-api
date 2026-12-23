//go:build integration

package e2e

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	"go.uber.org/goleak"

	"github.com/opinedajr/stats-central-api/internal/analyse"
	"github.com/opinedajr/stats-central-api/internal/di"
	"github.com/opinedajr/stats-central-api/internal/healthcheck"
	"github.com/opinedajr/stats-central-api/internal/match"
	"github.com/opinedajr/stats-central-api/internal/methods"
	"github.com/opinedajr/stats-central-api/internal/rounds"
	"github.com/opinedajr/stats-central-api/internal/teams"
	"github.com/opinedajr/stats-central-api/internal/tournament"
)

type E2ESuite struct {
	suite.Suite
	server    *httptest.Server
	expect    *httpexpect.Expect
	transport *http.Transport
	db        *sql.DB
	container *di.Container
}

func TestMain(m *testing.M) {
	// Os loops persistConn da stdlib net/http terminam de forma assincrona
	// apos o fechamento do body da resposta, mesmo com DisableKeepAlives e
	// CloseIdleConnections no teardown da suíte. O ciclo de vida dessas
	// goroutines e interno a stdlib e fora do controle da suíte, por isso
	// elas sao ignoradas no goleak sem enfraquecer a verificacao das demais
	// goroutines.
	goleak.VerifyTestMain(m,
		goleak.IgnoreTopFunction("net/http.(*Server).Serve"),
		goleak.IgnoreTopFunction("net/http.(*persistConn).readLoop"),
		goleak.IgnoreTopFunction("net/http.(*persistConn).writeLoop"),
	)
}

func TestE2ESuite(t *testing.T) {
	suite.Run(t, new(E2ESuite))
}

func (s *E2ESuite) SetupSuite() {
	gin.SetMode(gin.ReleaseMode)

	tempDir, err := os.MkdirTemp("", "stats-central-e2e-*")
	s.Require().NoError(err)
	dbPath := filepath.Join(tempDir, "test.db")

	os.Setenv("DB_DRIVER", "sqlite")
	os.Setenv("DB_NAME", dbPath)
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "0")
	os.Setenv("DB_USER", "e2e")
	os.Setenv("DB_PASSWORD", "e2e")
	os.Setenv("SERVER_PORT", "0")
	os.Setenv("API_FOOTBALL_KEY", "e2e-dummy-key")

	s.container = di.NewContainer()

	db, err := s.container.DB().DB()
	s.Require().NoError(err, "failed to get underlying sql.DB")
	s.db = db

	err = s.container.DB().AutoMigrate(
		&rounds.Match{},
		&methods.Metodo{},
		&methods.MetodoEtapa{},
		&teams.Team{},
		&tournament.Tournament{},
	)
	s.Require().NoError(err, "failed to auto migrate models")

	r := gin.Default()

	healthcheck.RegisterRoutes(r, s.container.HealthCheckHandler())

	v1 := r.Group("/v1")
	tournament.RegisterRoutes(v1, s.container.TournamentHandler())
	teams.RegisterRoutes(v1, s.container.TeamsHandler())
	match.RegisterRoutes(v1, s.container.MatchHandler())
	rounds.RegisterRoutes(v1, s.container.RoundsHandler())
	analyse.RegisterRoutes(v1, s.container.AnalyseHandler())
	methods.RegisterRoutes(v1, s.container.MethodsHandler())

	s.server = httptest.NewServer(r)

	s.transport = &http.Transport{
		DisableKeepAlives: true,
	}

	s.expect = httpexpect.WithConfig(httpexpect.Config{
		BaseURL:  s.server.URL,
		Reporter: httpexpect.NewAssertReporter(s.T()),
		Printers: []httpexpect.Printer{
			httpexpect.NewCompactPrinter(s.T()),
		},
		Client: &http.Client{
			Transport: s.transport,
		},
	})
}

func (s *E2ESuite) TearDownSuite() {
	if s.transport != nil {
		s.transport.CloseIdleConnections()
	}
	s.server.Close()
	if s.db != nil {
		s.db.Close()
	}
}

func (s *E2ESuite) SetupTest() {
	for _, table := range []string{"jogos", "metodos", "metodo_etapas", "teams", "tournaments"} {
		err := s.container.DB().Exec("DELETE FROM " + table + ";").Error
		s.Require().NoError(err, "falha ao limpar tabela "+table)
	}
}
