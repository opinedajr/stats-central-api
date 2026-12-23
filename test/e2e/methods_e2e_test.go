//go:build integration

package e2e

import (
	"net/http"
	"time"

	"github.com/opinedajr/stats-central-api/internal/methods"
)

func (s *E2ESuite) TestMethods_List() {
	created1 := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	modified1 := time.Date(2026, 1, 11, 12, 0, 0, 0, time.UTC)
	created2 := time.Date(2026, 2, 10, 12, 0, 0, 0, time.UTC)
	modified2 := time.Date(2026, 2, 11, 12, 0, 0, 0, time.UTC)

	s.createMethod(&methods.Metodo{
		Tipo:        "live",
		Nome:        "Gol no primeiro tempo",
		AlertaChat:  "chat-1",
		Created:     &created1,
		Modified:    &modified1,
	})
	s.createMethod(&methods.Metodo{
		Tipo:        "pre-live",
		Nome:        "Over 2.5 antes do jogo",
		AlertaChat:  "chat-2",
		Created:     &created2,
		Modified:    &modified2,
	})

	resp := s.expect.GET("/v1/methods").
		Expect().
		Status(http.StatusOK).
		JSON().Object()

	arr := resp.Value("data").Array()
	arr.Length().IsEqual(2)

	first := arr.First().Object()
	first.Value("id").Number().IsEqual(1)
	first.Value("type").String().IsEqual("live")
	first.Value("name").String().IsEqual("Gol no primeiro tempo")
	first.Value("alert_chat").String().IsEqual("chat-1")
	first.Value("created_at").String().NotEmpty()
	first.Value("updated_at").String().NotEmpty()

	last := arr.Last().Object()
	last.Value("id").Number().IsEqual(2)
	last.Value("type").String().IsEqual("pre-live")
	last.Value("name").String().IsEqual("Over 2.5 antes do jogo")
	last.Value("alert_chat").String().IsEqual("chat-2")
	last.Value("created_at").String().NotEmpty()
	last.Value("updated_at").String().NotEmpty()
}

func (s *E2ESuite) TestMethods_List_FilterByType() {
	s.createMethod(&methods.Metodo{Tipo: "live", Nome: "Live um", AlertaChat: "chat-1"})
	s.createMethod(&methods.Metodo{Tipo: "live", Nome: "Live dois", AlertaChat: "chat-2"})
	s.createMethod(&methods.Metodo{Tipo: "pre-live", Nome: "Pre-live um", AlertaChat: "chat-3"})

	arr := s.expect.GET("/v1/methods").
		WithQuery("type", "live").
		Expect().
		Status(http.StatusOK).
		JSON().Object().Value("data").Array()

	arr.Length().IsEqual(2)
	arr.Element(0).Object().Value("type").String().IsEqual("live")
	arr.Element(1).Object().Value("type").String().IsEqual("live")
	arr.Element(0).Object().Value("name").String().IsEqual("Live um")
	arr.Element(1).Object().Value("name").String().IsEqual("Live dois")
}

func (s *E2ESuite) TestMethods_List_Empty() {
	arr := s.expect.GET("/v1/methods").
		Expect().
		Status(http.StatusOK).
		JSON().Object().Value("data").Array()

	arr.Length().IsEqual(0)
	arr.Empty()
}

func (s *E2ESuite) createMethod(metodo *methods.Metodo) {
	err := s.container.DB().Create(metodo).Error
	s.Require().NoError(err)
}
