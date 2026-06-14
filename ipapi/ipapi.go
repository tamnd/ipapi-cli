// Package ipapi is the library behind the ipapi command line:
// the HTTP client, request shaping, and the typed data models for the
// ip-api.com IP geolocation API.
//
// No API key or authentication is required. The free tier is limited to
// 45 requests per minute. Note: the free tier uses HTTP (not HTTPS).
package ipapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	// DefaultUserAgent identifies the client to the server.
	DefaultUserAgent = "ipapi-cli/dev (+https://github.com/tamnd/ipapi-cli)"

	// Host is the site this client talks to.
	Host = "ip-api.com"
)

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with sensible defaults for the ip-api.com API.
// Note: the free tier uses HTTP (not HTTPS) and is rate-limited to 45 req/min.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "http://ip-api.com",
		UserAgent: DefaultUserAgent,
		Rate:      1500 * time.Millisecond,
		Timeout:   10 * time.Second,
		Retries:   2,
	}
}

// Client talks to the ip-api.com API over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Lookup fetches geolocation data for the given IP address.
// If ip is empty, the API returns data for the caller's own public IP.
// Returns an error if the API responds with status "fail".
func (c *Client) Lookup(ctx context.Context, ip string) (IPInfo, error) {
	var u string
	if ip == "" {
		u = fmt.Sprintf("%s/json/", c.cfg.BaseURL)
	} else {
		u = fmt.Sprintf("%s/json/%s", c.cfg.BaseURL, ip)
	}
	body, err := c.get(ctx, u)
	if err != nil {
		return IPInfo{}, err
	}
	var raw rawIPInfo
	if err := json.Unmarshal(body, &raw); err != nil {
		return IPInfo{}, fmt.Errorf("decode ip info: %w", err)
	}
	if raw.Status == "fail" {
		return IPInfo{}, fmt.Errorf("ip-api: %s", raw.Message)
	}
	return IPInfo{
		IP:          raw.Query,
		Status:      raw.Status,
		Country:     raw.Country,
		CountryCode: raw.CountryCode,
		Region:      raw.Region,
		RegionName:  raw.RegionName,
		City:        raw.City,
		ZIP:         raw.Zip,
		Lat:         raw.Lat,
		Lon:         raw.Lon,
		Timezone:    raw.Timezone,
		ISP:         raw.ISP,
		Org:         raw.Org,
		AS:          raw.As,
	}, nil
}

// Batch fetches geolocation data for a slice of IP addresses in one POST request.
// The batch endpoint is documented to accept up to 100 IPs per call.
func (c *Client) Batch(ctx context.Context, ips []string) ([]IPInfo, error) {
	type batchQuery struct {
		Query string `json:"query"`
	}
	queries := make([]batchQuery, len(ips))
	for i, ip := range ips {
		queries[i] = batchQuery{Query: ip}
	}
	payload, err := json.Marshal(queries)
	if err != nil {
		return nil, fmt.Errorf("encode batch request: %w", err)
	}
	body, err := c.post(ctx, c.cfg.BaseURL+"/batch", payload)
	if err != nil {
		return nil, err
	}
	var raws []rawIPInfo
	if err := json.Unmarshal(body, &raws); err != nil {
		return nil, fmt.Errorf("decode batch response: %w", err)
	}
	results := make([]IPInfo, 0, len(raws))
	for _, raw := range raws {
		if raw.Status == "fail" {
			// include a minimal entry so callers can see which IP failed
			results = append(results, IPInfo{IP: raw.Query, Status: "fail"})
			continue
		}
		results = append(results, IPInfo{
			IP:          raw.Query,
			Status:      raw.Status,
			Country:     raw.Country,
			CountryCode: raw.CountryCode,
			Region:      raw.Region,
			RegionName:  raw.RegionName,
			City:        raw.City,
			ZIP:         raw.Zip,
			Lat:         raw.Lat,
			Lon:         raw.Lon,
			Timezone:    raw.Timezone,
			ISP:         raw.ISP,
			Org:         raw.Org,
			AS:          raw.As,
		})
	}
	return results, nil
}

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) post(ctx context.Context, rawURL string, payload []byte) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.doPost(ctx, rawURL, payload)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("post %s: %w", rawURL, lastErr)
}

func (c *Client) doPost(ctx context.Context, rawURL string, payload []byte) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rawURL, bytes.NewReader(payload))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	return min(time.Duration(attempt)*500*time.Millisecond, 5*time.Second)
}
