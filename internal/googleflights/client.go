package googleflights

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"time"
)

const baseURL = "https://www.google.com/travel/flights"

// Google Flights serves an unsupported-browser page to Go's default user agent.
const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	Options    URLOptions
}

func NewClient(options URLOptions) *Client {
	return &Client{
		BaseURL:    baseURL,
		HTTPClient: &http.Client{Timeout: 20 * time.Second},
		Options:    options,
	}
}

func (c *Client) URL(q TFS) (string, error) {
	u, err := buildURL(c.BaseURL, q, c.Options)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

// Search retries transient failures within the caller's overall deadline.
func (c *Client) Search(ctx context.Context, url, date string) ([]FlightResult, int, error) {
	attempts := 0
	for {
		if ctx.Err() != nil {
			return nil, attempts, fmt.Errorf("%w: %w", ErrUpstream, ctx.Err())
		}
		attempts++
		body, err := c.fetch(ctx, url)
		var flights []FlightResult
		if err == nil {
			flights, err = ParseResults(body, date, c.Options.Currency)
		}
		if ctx.Err() != nil {
			return nil, attempts, fmt.Errorf("%w: %w", ErrUpstream, ctx.Err())
		}
		if attempts == 3 || (!errors.Is(err, ErrBlocked) && !errors.Is(err, ErrUpstream)) {
			return flights, attempts, err
		}
		delay := time.Duration(2*attempts-1)*time.Second + time.Duration(rand.IntN(401)-200)*time.Millisecond
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return nil, attempts, fmt.Errorf("%w: %w", ErrUpstream, ctx.Err())
		}
	}
}

func (c *Client) fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "text/html")
	req.Header.Set("User-Agent", userAgent)

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUpstream, err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500 {
		return nil, fmt.Errorf("%w: HTTP %s", ErrUpstream, res.Status)
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: HTTP %s", ErrUnrecognizedPage, res.Status)
	}
	const maxBodySize = 10 << 20 // 10MB
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBodySize+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUpstream, err)
	}
	if len(body) > maxBodySize {
		return nil, fmt.Errorf("%w: response exceeds %d bytes", ErrUnrecognizedPage, maxBodySize)
	}

	return body, nil
}
