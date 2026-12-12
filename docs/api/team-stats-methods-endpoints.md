# Endpoints de Team Stats e Methods — exemplos para Postman

Base URL local: `http://localhost:3030`

Todos os endpoints são públicos (sem autenticação), conforme o legado. Content-Type: `application/json`.

Subir a API local: `make dev` (hot reload) ou `go run cmd/api/main.go`.

Estes endpoints migram o `TimesEstatisticasController::edit` (PUT `/times-estatisticas`) e o
`AplicaMetodosController::add` (POST `/aplica-metodos`) do backend legado PHP. Não há endpoints
de listagem novos: o GET `/rodadas` legado é coberto por `GET /v1/matches` (ver seção 3).

---

## 1. Recalcular estatísticas de times — `PUT /v1/team-stats`

Recalcula as ~44 métricas de `time_estatisticas` para todos os times da primeira rodada do
torneio/temporada e faz upsert por `time_id + liga_id + temporada`. Equivalente ao legado
`PUT /times-estatisticas/{liga_id}` com body `{temporada, rodada}`.

- Médias (gols/cantos) sobre todos os jogos finalizadados até a rodada informada (tempo = 3)
- Frequências sobre os últimos 10 jogos (mandante / visitante / geral)
- Correções vs legado: médias e frequências agora filtram por `liga_id`; o upsert considera
  `liga_id` na chave; erros retornam 400/500 (o legado retornava 201 sempre)

**Body**

```json
{
  "tournament_id": 8,
  "season": "2024",
  "round": 12
}
```

- `tournament_id` (obrigatório): ID interno do torneio na tabela `tournaments`
- `season` (obrigatório): temporada, ex. `"2024"`
- `round` (obrigatório, >= 1): rodada de corte — só jogos com `rodada <= round` entram no cálculo

**curl**

```bash
curl -X PUT http://localhost:3030/v1/team-stats \
  -H "Content-Type: application/json" \
  -d '{"tournament_id": 8, "season": "2024", "round": 12}'
```

**200 — sucesso**

```json
{
  "data": {
    "tournament_id": 8,
    "season": "2024",
    "round": 12,
    "updated_teams": 20
  }
}
```

**Erros**

| HTTP | Código | Quando |
| --- | --- | --- |
| 400 | `VALIDATION_ERROR` | Body inválido (falta campo obrigatório, `round` < 1) |
| 400 | `NO_TEAMS_TO_ANALYZE` | Nenhum jogo na rodada 1 do torneio/temporada |
| 500 | `DATABASE_ERROR` | Falha de banco |

---

## 2. Aplicar métodos — `POST /v1/methods/apply`

Avalia um método (`metodos` + `metodo_etapas`) contra os jogos da rodada e retorna os jogos
selecionados. Equivalente ao legado `POST /aplica-metodos`. Somente leitura — nenhum write.

Cada etapa é avaliada em ordem como um funil AND estrito: a primeira etapa que falha descarta o
jogo. `score` acumula as estatísticas somadas de cada etapa avaliada (arredondado em 4 casas).

- `condicao`: `mandante`, `visitante` ou `ambos` (ambos os lados precisam passar)
- `estatistica`: nome da coluna de `time_estatisticas` (ex. `frequencia_btts`) ou `odd`
- Caso especial `ambos` + `media_gols_marcados`: médias cruzadas
  `(mandante.marcados + visitante.sofridos) / 2` e `(mandante.sofridos + visitante.marcados) / 2`
- `operador`: `maior`, `menor` ou `igual` (o legado ignorava `igual`; aqui funciona)
- Jogos sem estatísticas de um dos times são pulados silenciosamente

**Body**

```json
{
  "method_id": 1,
  "tournament_id": 8,
  "season": "2024",
  "round": 13
}
```

**curl**

```bash
curl -X POST http://localhost:3030/v1/methods/apply \
  -H "Content-Type: application/json" \
  -d '{"method_id": 1, "tournament_id": 8, "season": "2024", "round": 13}'
```

**200 — sucesso**

```json
{
  "data": [
    {
      "match_id": 77,
      "tournament_id": 8,
      "season": "2024",
      "round": 13,
      "date_timestamp": 1733900000,
      "home_team_id": 100,
      "away_team_id": 200,
      "home_team_odd": 1.85,
      "away_team_odd": 3.4,
      "score": 0.9,
      "home_team": {
        "team_name": "Flamengo",
        "odd": 1.85,
        "avg_goals_scored": 2.1,
        "avg_goals_conceded": 0.9,
        "frequency_btts": 0.5
      },
      "away_team": {
        "team_name": "Corinthians",
        "odd": 3.4,
        "avg_goals_scored": 1.1,
        "avg_goals_conceded": 1.8,
        "frequency_btts": 0.4
      },
      "robo_jogos": [
        { "id": 5, "robo_id": 2, "metodo_id": 3 }
      ]
    }
  ]
}
```

`home_team` / `away_team` incluem todas as colunas de `time_estatisticas` (omitidas quando
nulas) além de `team_name` e `odd`. `robo_jogos` lista os bots que já acompanham o jogo.

**Erros**

| HTTP | Código | Quando |
| --- | --- | --- |
| 400 | `VALIDATION_ERROR` | Body inválido |
| 404 | `METHOD_NOT_FOUND` | Método não existe |
| 500 | `DATABASE_ERROR` | Falha de banco |

---

## 3. Listar jogos da rodada (GET /rodadas legado)

O GET `/rodadas?liga_id&temporada&rodada` do legado **não ganhou endpoint novo** — já é coberto
pelo endpoint existente de matches, que devolve os jogos da rodada (tempo = 3, todos os status)
com os nomes dos times:

```bash
curl "http://localhost:3030/v1/matches?tournament_id=8&season=2024&round=12"
```

Filtros adicionais disponíveis: `status`, `home_team_id`, `away_team_id`, `page`, `page_size`.
Resposta paginada (`data` + `meta.total/page/page_size/total_pages`).
