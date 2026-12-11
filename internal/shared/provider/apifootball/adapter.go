package apifootball

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/opinedajr/stats-central-api/internal/shared/provider"
)

type teamPayload struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type scoreSidePayload struct {
	Home *int `json:"home"`
	Away *int `json:"away"`
}

type fixturePayload struct {
	Fixture struct {
		ID        int64 `json:"id"`
		Timestamp int64 `json:"timestamp"`
		Status    struct {
			Short string `json:"short"`
		} `json:"status"`
	} `json:"fixture"`
	League struct {
		Round   string `json:"round"`
		Country string `json:"country"`
	} `json:"league"`
	Teams struct {
		Home teamPayload `json:"home"`
		Away teamPayload `json:"away"`
	} `json:"teams"`
	Score struct {
		Halftime *scoreSidePayload `json:"halftime"`
		Fulltime *scoreSidePayload `json:"fulltime"`
	} `json:"score"`
}

func (c *Client) RoundMatches(ctx context.Context, leagueID int64, seasonID int64, round int) ([]provider.MatchData, error) {
	params := url.Values{}
	params.Set("league", strconv.FormatInt(leagueID, 10))
	params.Set("season", strconv.FormatInt(seasonID, 10))
	params.Set("round", roundPrefix+strconv.Itoa(round))

	var fixtures []fixturePayload
	if err := c.do(ctx, "/fixtures", params, &fixtures); err != nil {
		if errors.Is(err, errNoContent) {
			return []provider.MatchData{}, nil
		}
		return nil, err
	}

	matches := make([]provider.MatchData, 0, len(fixtures))
	for _, fixture := range fixtures {
		match, err := mapFixture(fixture)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, nil
}

func (c *Client) MatchDetail(ctx context.Context, externalID int64) (provider.MatchData, error) {
	params := url.Values{}
	params.Set("id", strconv.FormatInt(externalID, 10))

	var fixtures []fixturePayload
	if err := c.do(ctx, "/fixtures", params, &fixtures); err != nil {
		if errors.Is(err, errNoContent) {
			return provider.MatchData{}, errors.New("apifootball: match not found")
		}
		return provider.MatchData{}, err
	}

	if len(fixtures) == 0 {
		return provider.MatchData{}, errors.New("apifootball: match not found")
	}

	return mapFixture(fixtures[0])
}

func mapFixture(fixture fixturePayload) (provider.MatchData, error) {
	status, err := mapStatus(fixture.Fixture.Status.Short)
	if err != nil {
		return provider.MatchData{}, err
	}

	round, err := parseRound(fixture.League.Round)
	if err != nil {
		return provider.MatchData{}, err
	}

	match := provider.MatchData{
		ExternalID:     fixture.Fixture.ID,
		Round:          round,
		StartTimestamp: fixture.Fixture.Timestamp,
		Status:         status,
		HomeTeam: provider.TeamData{
			ExternalID: fixture.Teams.Home.ID,
			Name:       fixture.Teams.Home.Name,
			Country:    fixture.League.Country,
		},
		AwayTeam: provider.TeamData{
			ExternalID: fixture.Teams.Away.ID,
			Name:       fixture.Teams.Away.Name,
			Country:    fixture.League.Country,
		},
	}

	if fixture.Score.Halftime != nil {
		match.HomeScore.FirstHalf = fixture.Score.Halftime.Home
		match.AwayScore.FirstHalf = fixture.Score.Halftime.Away
	}
	if fixture.Score.Fulltime != nil {
		match.HomeScore.FullTime = fixture.Score.Fulltime.Home
		match.AwayScore.FullTime = fixture.Score.Fulltime.Away
	}

	return match, nil
}

func mapStatus(short string) (provider.Status, error) {
	switch short {
	case "NS", "TBD":
		return provider.StatusNotStarted, nil
	case "1H", "HT", "2H", "ET", "BT", "P", "SUSP", "INT", "LIVE":
		return provider.StatusInPlay, nil
	case "FT", "AET", "PEN", "AWD", "WO":
		return provider.StatusFinished, nil
	case "PST":
		return provider.StatusPostponed, nil
	case "CANC":
		return provider.StatusCanceled, nil
	case "ABD":
		return provider.StatusAbandoned, nil
	}
	return "", fmt.Errorf("apifootball: unknown status %q", short)
}

func parseRound(round string) (int, error) {
	idx := strings.LastIndex(round, "-")
	if idx < 0 {
		return 0, fmt.Errorf("apifootball: unparseable round %q", round)
	}

	parsed, err := strconv.Atoi(strings.TrimSpace(round[idx+1:]))
	if err != nil {
		return 0, fmt.Errorf("apifootball: unparseable round %q", round)
	}

	return parsed, nil
}

type statItemPayload struct {
	Type  string `json:"type"`
	Value any    `json:"value"`
}

type teamStatsPayload struct {
	Team struct {
		ID int64 `json:"id"`
	} `json:"team"`
	Statistics   []statItemPayload `json:"statistics"`
	Statistics1H []statItemPayload `json:"statistics_1h"`
	Statistics2H []statItemPayload `json:"statistics_2h"`
}

func (c *Client) MatchStats(ctx context.Context, externalID int64, homeTeamID int64) ([]provider.PeriodStatsData, error) {
	params := url.Values{}
	params.Set("fixture", strconv.FormatInt(externalID, 10))
	params.Set("half", "true")

	var teams []teamStatsPayload
	if err := c.do(ctx, "/fixtures/statistics", params, &teams); err != nil {
		if errors.Is(err, errNoContent) {
			return []provider.PeriodStatsData{}, nil
		}
		return nil, err
	}

	home, away, err := splitStatsBySide(teams, homeTeamID)
	if err != nil {
		return nil, err
	}

	var periods []provider.PeriodStatsData
	for _, period := range []struct {
		id   int
		home []statItemPayload
		away []statItemPayload
	}{
		{id: 1, home: home.Statistics1H, away: away.Statistics1H},
		{id: 2, home: home.Statistics2H, away: away.Statistics2H},
		{id: 3, home: home.Statistics, away: away.Statistics},
	} {
		if len(period.home) == 0 || len(period.away) == 0 {
			continue
		}

		homeStats, err := mapTeamStats(period.home)
		if err != nil {
			return nil, err
		}
		awayStats, err := mapTeamStats(period.away)
		if err != nil {
			return nil, err
		}

		periods = append(periods, provider.PeriodStatsData{
			Period: period.id,
			Home:   homeStats,
			Away:   awayStats,
		})
	}

	return periods, nil
}

func splitStatsBySide(teams []teamStatsPayload, homeTeamID int64) (*teamStatsPayload, *teamStatsPayload, error) {
	var home, away *teamStatsPayload
	for i := range teams {
		if teams[i].Team.ID == homeTeamID {
			home = &teams[i]
		} else {
			away = &teams[i]
		}
	}

	if home == nil || away == nil {
		return nil, nil, errors.New("apifootball: statistics missing home or away team")
	}

	return home, away, nil
}

func mapTeamStats(items []statItemPayload) (provider.TeamStatsData, error) {
	var stats provider.TeamStatsData

	for _, item := range items {
		var err error

		switch item.Type {
		case "Ball Possession":
			stats.Possession, err = parseIntStat(item.Value)
		case "Shots on Goal":
			stats.ShotsOnTarget, err = parseIntStat(item.Value)
		case "Shots off Goal":
			stats.ShotsOffTarget, err = parseIntStat(item.Value)
		case "Corner Kicks":
			stats.Corners, err = parseIntStat(item.Value)
		case "Offsides":
			stats.Offsides, err = parseIntStat(item.Value)
		case "Fouls":
			stats.Fouls, err = parseIntStat(item.Value)
		case "expected_goals":
			stats.ExpectedGoals, err = parseFloatStat(item.Value)
		}

		if err != nil {
			return stats, fmt.Errorf("apifootball: invalid value for %s: %w", item.Type, err)
		}
	}

	return stats, nil
}

func parseIntStat(value any) (*int, error) {
	switch v := value.(type) {
	case nil:
		return nil, nil
	case float64:
		parsed := int(v)
		return &parsed, nil
	case string:
		parsed, err := strconv.Atoi(strings.TrimSuffix(v, "%"))
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	return nil, fmt.Errorf("unsupported value %v", value)
}

func parseFloatStat(value any) (*float64, error) {
	switch v := value.(type) {
	case nil:
		return nil, nil
	case float64:
		return &v, nil
	case string:
		parsed, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	return nil, fmt.Errorf("unsupported value %v", value)
}

type eventPayload struct {
	Time struct {
		Elapsed *int `json:"elapsed"`
		Extra   *int `json:"extra"`
	} `json:"time"`
	Team struct {
		ID int64 `json:"id"`
	} `json:"team"`
	Type   string `json:"type"`
	Detail string `json:"detail"`
}

func (c *Client) MatchGoals(ctx context.Context, externalID int64, homeTeamID int64) ([]provider.GoalEventData, error) {
	params := url.Values{}
	params.Set("fixture", strconv.FormatInt(externalID, 10))

	var events []eventPayload
	if err := c.do(ctx, "/fixtures/events", params, &events); err != nil {
		if errors.Is(err, errNoContent) {
			return []provider.GoalEventData{}, nil
		}
		return nil, err
	}

	goals := make([]provider.GoalEventData, 0, len(events))
	for _, event := range events {
		if event.Type != "Goal" || event.Time.Elapsed == nil {
			continue
		}

		minute := *event.Time.Elapsed
		if event.Time.Extra != nil {
			minute += *event.Time.Extra
		}

		side := provider.SideAway
		if event.Team.ID == homeTeamID {
			side = provider.SideHome
		}
		if event.Detail == "Own Goal" {
			if side == provider.SideHome {
				side = provider.SideAway
			} else {
				side = provider.SideHome
			}
		}

		goals = append(goals, provider.GoalEventData{Minute: minute, Side: side})
	}

	sort.SliceStable(goals, func(i, j int) bool {
		return goals[i].Minute < goals[j].Minute
	})

	return goals, nil
}

type oddValuePayload struct {
	Value    string  `json:"value"`
	Odd      string  `json:"odd"`
	Handicap *string `json:"handicap"`
	Main     *bool   `json:"main"`
}

type oddsPayload struct {
	Bookmakers []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		Bets []struct {
			ID     int64             `json:"id"`
			Name   string            `json:"name"`
			Values []oddValuePayload `json:"values"`
		} `json:"bets"`
	} `json:"bookmakers"`
}

func (c *Client) MatchOdds(ctx context.Context, externalID int64) (*provider.OddsData, error) {
	params := url.Values{}
	params.Set("fixture", strconv.FormatInt(externalID, 10))
	params.Set("bookmaker", strconv.FormatInt(c.bookmakerID, 10))

	var payload []oddsPayload
	if err := c.do(ctx, "/odds", params, &payload); err != nil {
		if errors.Is(err, errNoContent) {
			return nil, nil
		}
		return nil, err
	}

	if len(payload) == 0 || len(payload[0].Bookmakers) == 0 {
		return nil, nil
	}

	odds := &provider.OddsData{}
	for _, bet := range payload[0].Bookmakers[0].Bets {
		for _, value := range bet.Values {
			if value.Main != nil && !*value.Main {
				continue
			}

			if err := mapOddValue(odds, bet.Name, value); err != nil {
				return nil, err
			}
		}
	}

	return odds, nil
}

func mapOddValue(odds *provider.OddsData, betName string, value oddValuePayload) error {
	switch {
	case betName == "Match Winner" && value.Value == "Home":
		return assignOdd(&odds.HomeWin, value.Odd, betName)
	case betName == "Match Winner" && value.Value == "Draw":
		return assignOdd(&odds.Draw, value.Odd, betName)
	case betName == "Match Winner" && value.Value == "Away":
		return assignOdd(&odds.AwayWin, value.Odd, betName)
	case betName == "Goals Over/Under" && value.Value == "Over" && value.Handicap != nil && *value.Handicap == "1.5":
		return assignOdd(&odds.Over15, value.Odd, betName)
	case betName == "Goals Over/Under" && value.Value == "Over" && value.Handicap != nil && *value.Handicap == "2.5":
		return assignOdd(&odds.Over25, value.Odd, betName)
	case betName == "Goals Over/Under" && value.Value == "Under" && value.Handicap != nil && *value.Handicap == "2.5":
		return assignOdd(&odds.Under25, value.Odd, betName)
	case betName == "Both Teams Score" && value.Value == "Yes":
		return assignOdd(&odds.BothTeamsToScore, value.Odd, betName)
	}
	return nil
}

func assignOdd(target **float64, odd string, betName string) error {
	parsed, err := strconv.ParseFloat(odd, 64)
	if err != nil {
		return fmt.Errorf("apifootball: invalid odd %q for %s: %w", odd, betName, err)
	}
	*target = &parsed
	return nil
}
