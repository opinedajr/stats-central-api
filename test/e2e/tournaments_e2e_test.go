//go:build integration

package e2e

import (
	"net/http"

	"github.com/gavv/httpexpect/v2"

	"github.com/opinedajr/stats-central-api/internal/tournament"
)

func (s *E2ESuite) TestTournaments_List_ExposesProviderFields() {
	s.createTournament(&tournament.Tournament{
		Name:             "Premier League",
		Country:          "England",
		Active:           true,
		ProviderID:       intPtrE2E(39),
		ProviderSeasonID: intPtrE2E(57891),
	})
	s.createTournament(&tournament.Tournament{
		Name:    "Copa do Brasil",
		Country: "Brazil",
		Active:  true,
	})

	arr := s.expect.GET("/v1/tournaments").
		Expect().
		Status(http.StatusOK).
		JSON().Object().Value("data").Array()

	arr.Length().IsEqual(2)

	withProvider := tournamentItemByCountry(s, arr, "England")
	withProvider.Value("provider_id").Number().IsEqual(39)
	withProvider.Value("provider_season_id").Number().IsEqual(57891)

	withoutProvider := tournamentItemByCountry(s, arr, "Brazil")
	withoutProvider.Value("provider_id").Null()
	withoutProvider.Value("provider_season_id").Null()
}

func (s *E2ESuite) TestTournaments_List_OrderedByCountryAsc() {
	s.createTournament(&tournament.Tournament{
		Name:    "La Liga",
		Country: "Spain",
		Active:  true,
	})
	s.createTournament(&tournament.Tournament{
		Name:    "Premier League",
		Country: "England",
		Active:  true,
	})
	s.createTournament(&tournament.Tournament{
		Name:    "Primera Division",
		Country: "Argentina",
		Active:  true,
	})

	arr := s.expect.GET("/v1/tournaments").
		Expect().
		Status(http.StatusOK).
		JSON().Object().Value("data").Array()

	arr.Length().IsEqual(3)
	arr.Element(0).Object().Value("country").String().IsEqual("Argentina")
	arr.Element(1).Object().Value("country").String().IsEqual("England")
	arr.Element(2).Object().Value("country").String().IsEqual("Spain")
}

func (s *E2ESuite) TestTournaments_Detail_ExposesProviderFields() {
	withProvider := s.createTournament(&tournament.Tournament{
		Name:             "Serie A",
		Country:          "Italy",
		Active:           true,
		ProviderID:       intPtrE2E(135),
		ProviderSeasonID: intPtrE2E(60123),
	})
	withoutProvider := s.createTournament(&tournament.Tournament{
		Name:    "Brasileirao",
		Country: "Brazil",
		Active:  true,
	})

	first := s.expect.GET("/v1/tournaments/{id}").
		WithPath("id", withProvider.ID).
		Expect().
		Status(http.StatusOK).
		JSON().Object().Value("data").Object()
	first.Value("provider_id").Number().IsEqual(135)
	first.Value("provider_season_id").Number().IsEqual(60123)

	second := s.expect.GET("/v1/tournaments/{id}").
		WithPath("id", withoutProvider.ID).
		Expect().
		Status(http.StatusOK).
		JSON().Object().Value("data").Object()
	second.Value("provider_id").Null()
	second.Value("provider_season_id").Null()
}

func (s *E2ESuite) createTournament(t *tournament.Tournament) *tournament.Tournament {
	err := s.container.DB().Create(t).Error
	s.Require().NoError(err)
	return t
}

func tournamentItemByCountry(s *E2ESuite, arr *httpexpect.Array, country string) *httpexpect.Object {
	for i := 0; i < int(arr.Length().Raw()); i++ {
		item := arr.Element(i).Object()
		if item.Value("country").String().Raw() == country {
			return item
		}
	}
	s.Require().FailNow("tournament with country %q not found", country)
	return nil
}

func intPtrE2E(v int) *int {
	return &v
}
