package garmin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	tokenPath = "/personalapitoken-service/personal-api/personal-api-key/token"
	dailyPath = "/usersummary-service/usersummary/daily"
)

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func New(baseURL string, timeout time.Duration) *Client {
	result := &Client{BaseURL: strings.TrimRight(baseURL, "/"), HTTP: &http.Client{Timeout: timeout}}
	return result
}

func (c *Client) call(req *http.Request) (string, error) {
	req.Header.Set("Accept", "*/*")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", errors.New("Garmin request failed: " + errorKind(err))
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", errors.New("Garmin request failed: read")
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("Garmin response status: %d", resp.StatusCode)
	}
	result := string(body)
	return result, nil
}

func errorKind(err error) string {
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Timeout() {
		return "timeout"
	}
	return "io"
}

func (c *Client) FetchAccessToken(ctx context.Context, apiKey string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+tokenPath, bytes.NewReader(nil))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "ApiKey "+apiKey)
	body, err := c.call(req)
	if err != nil {
		return "", err
	}
	text := strings.TrimSpace(body)
	if strings.HasPrefix(text, "{") {
		var parsed map[string]any
		if json.Unmarshal([]byte(text), &parsed) != nil {
			return "", errors.New("Garmin answer could not be read")
		}
		token, _ := parsed["access_token"].(string)
		text = strings.TrimSpace(token)
	}
	if text == "" {
		return "", errors.New("Garmin returned no access token")
	}
	return text, nil
}

func (c *Client) FetchDailySteps(ctx context.Context, accessToken string, date time.Time) (*int64, error) {
	u := c.BaseURL + dailyPath + "?calendarDate=" + date.Format(time.DateOnly)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	body, err := c.call(req)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(body) == "" {
		return nil, nil
	}
	var summary map[string]any
	if json.Unmarshal([]byte(body), &summary) != nil {
		return nil, errors.New("Garmin answer could not be read")
	}
	total, ok := summary["totalSteps"].(float64)
	if !ok {
		return nil, nil
	}
	value := int64(math.Max(math.Min(total, math.MaxInt32), math.MinInt32))
	return &value, nil
}
