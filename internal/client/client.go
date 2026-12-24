package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"
)

// Client calls the solpraia-rust HTTP API.
type Client struct {
	baseURL    string
	httpClient *http.Client
	bearer     string
}

// New builds a client for baseURL (scheme + host + optional port, no trailing path).
func New(baseURL string, timeout time.Duration) (*Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return NewWithJar(baseURL, timeout, jar)
}

// NewWithJar allows sharing or isolating cookie sessions per agent.
func NewWithJar(baseURL string, timeout time.Duration, jar http.CookieJar) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("base URL is required")
	}

	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout:   timeout,
			Jar:       jar,
		},
	}, nil
}

// SetBearer sets Authorization for subsequent requests (clears when empty).
func (c *Client) SetBearer(token string) {
	c.bearer = strings.TrimSpace(token)
}

// Result holds one HTTP round-trip outcome.
type Result struct {
	StatusCode int
	Body       []byte
	Latency    time.Duration
}

// Do performs an HTTP request against path (must start with /).
func (c *Client) Do(method, path string, body any) (Result, error) {
	path = strings.TrimSpace(path)
	if !strings.HasPrefix(path, "/") {
		return Result{}, fmt.Errorf("path must start with /: %q", path)
	}

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return Result{}, err
		}
		reader = bytes.NewReader(raw)
	}

	start := time.Now()
	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearer)
	}

	resp, err := c.httpClient.Do(req)
	latency := time.Since(start)
	if err != nil {
		return Result{Latency: latency}, err
	}
	defer resp.Body.Close()

	data, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if readErr != nil {
		return Result{StatusCode: resp.StatusCode, Latency: latency}, readErr
	}

	return Result{
		StatusCode: resp.StatusCode,
		Body:       data,
		Latency:    latency,
	}, nil
}

// Get is a shorthand for GET without body.
func (c *Client) Get(path string) (Result, error) {
	return c.Do(http.MethodGet, path, nil)
}

// PostJSON posts a JSON body.
func (c *Client) PostJSON(path string, body any) (Result, error) {
	return c.Do(http.MethodPost, path, body)
}