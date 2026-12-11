package apifootball

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/opinedajr/stats-central-api/internal/shared/config"
	"github.com/opinedajr/stats-central-api/internal/shared/provider"
)

const (
	requestTimeout     = 15 * time.Second
	minRequestInterval = 200 * time.Millisecond
	roundPrefix        = "Regular Season - "
)

var errNoContent = errors.New("apifootball: no content")

var _ provider.Provider = (*Client)(nil)

type Client struct {
	apiKey      string
	baseURL     string
	bookmakerID int64
	httpClient  *http.Client
	limiter     requestLimiter
	minInterval time.Duration
}

func NewClient(cfg config.ProviderConfig) (*Client, error) {
	if cfg.APIFootballKey == "" {
		return nil, errors.New("apifootball: api key is required")
	}

	return &Client{
		apiKey:      cfg.APIFootballKey,
		baseURL:     cfg.APIFootballBaseURL,
		bookmakerID: int64(cfg.OddsBookmakerID),
		httpClient:  &http.Client{Timeout: requestTimeout},
		minInterval: minRequestInterval,
	}, nil
}

type apiEnvelope struct {
	Errors   json.RawMessage `json:"errors"`
	Response json.RawMessage `json:"response"`
}

func (c *Client) do(ctx context.Context, path string, params url.Values, out any) error {
	if err := c.limiter.wait(ctx, c.minInterval); err != nil {
		return fmt.Errorf("apifootball: request interrupted: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path+"?"+params.Encode(), nil)
	if err != nil {
		return fmt.Errorf("apifootball: failed to build request: %w", err)
	}
	req.Header.Set("x-apisports-key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("apifootball: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return errNoContent
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("apifootball: unexpected status %d", resp.StatusCode)
	}

	var envelope apiEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("apifootball: failed to decode response: %w", err)
	}
	if hasAPIErrors(envelope.Errors) {
		return fmt.Errorf("apifootball: api errors: %s", string(envelope.Errors))
	}
	if err := json.Unmarshal(envelope.Response, out); err != nil {
		return fmt.Errorf("apifootball: failed to decode response payload: %w", err)
	}

	return nil
}

func hasAPIErrors(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	switch string(raw) {
	case "[]", "{}", "null":
		return false
	}
	return true
}

type requestLimiter struct {
	mu   sync.Mutex
	last time.Time
}

func (l *requestLimiter) wait(ctx context.Context, minInterval time.Duration) error {
	l.mu.Lock()
	now := time.Now()
	next := l.last.Add(minInterval)
	if next.After(now) {
		l.last = next
		l.mu.Unlock()

		timer := time.NewTimer(next.Sub(now))
		defer timer.Stop()

		select {
		case <-timer.C:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	l.last = now
	l.mu.Unlock()
	return nil
}
