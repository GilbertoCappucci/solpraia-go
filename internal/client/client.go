package client

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client calls the solpraia-rust HTTP API.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// New builds a client for baseURL (scheme + host + optional port, no trailing path).
func New(baseURL string, timeout time.Duration) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("base URL is required")
	}

	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

// Result holds one HTTP round-trip outcome.
type Result struct {
	StatusCode int
	Body       []byte
	Latency    time.Duration
}

// Do performs an HTTP request against path (must start with /).
func (c *Client) Do(method, path string) (Result, error) {
	path = strings.TrimSpace(path)
	if !strings.HasPrefix(path, "/") {
		return Result{}, fmt.Errorf("path must start with /: %q", path)
	}

	start := time.Now()
	req, err := http.NewRequest(method, c.baseURL+path, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	latency := time.Since(start)
	if err != nil {
		return Result{Latency: latency}, err
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if readErr != nil {
		return Result{StatusCode: resp.StatusCode, Latency: latency}, readErr
	}

	return Result{
		StatusCode: resp.StatusCode,
		Body:       body,
		Latency:    latency,
	}, nil
}