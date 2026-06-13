// Package figshare is the library behind the figshare command: the HTTP client,
// request shaping, and the typed data models for figshare.com.
//
// The public REST API v2 is open; read-only browsing requires no authentication.
package figshare

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrNotFound is returned when an article ID is not found (HTTP 404).
var ErrNotFound = errors.New("not found")

// DefaultUserAgent identifies the client to figshare.
const DefaultUserAgent = "figshare/dev (+https://github.com/tamnd/figshare-cli)"

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://api.figshare.com",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   15 * time.Second,
	}
}

// Client talks to the figshare API.
type Client struct {
	httpClient *http.Client
	baseURL    string
	userAgent  string
	rate       time.Duration
	retries    int
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: cfg.Timeout},
		baseURL:    cfg.BaseURL,
		userAgent:  cfg.UserAgent,
		rate:       cfg.Rate,
		retries:    cfg.Retries,
	}
}

// get fetches a URL with pacing and retries.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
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

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, false, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rate <= 0 {
		return
	}
	if wait := c.rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

func (c *Client) getJSON(ctx context.Context, rawURL string, v any) error {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return err
	}
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "null" {
		return ErrNotFound
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("decode %s: %w", rawURL, err)
	}
	return nil
}

// Search returns articles matching query q.
func (c *Client) Search(ctx context.Context, q string, limit int) ([]Article, error) {
	if limit <= 0 {
		limit = 20
	}
	params := url.Values{}
	params.Set("search_for", q)
	params.Set("page_size", strconv.Itoa(limit))
	params.Set("page", "1")
	params.Set("order", "relevance")
	params.Set("order_direction", "desc")

	rawURL := c.baseURL + "/v2/articles?" + params.Encode()
	var wire []wireArticle
	if err := c.getJSON(ctx, rawURL, &wire); err != nil {
		return nil, err
	}
	out := make([]Article, len(wire))
	for i, w := range wire {
		out[i] = wireToArticle(w)
	}
	return out, nil
}

// GetArticle returns full detail for a single article by ID.
func (c *Client) GetArticle(ctx context.Context, id int64) (ArticleDetail, error) {
	rawURL := fmt.Sprintf("%s/v2/articles/%d", c.baseURL, id)
	var wire wireArticleDetail
	if err := c.getJSON(ctx, rawURL, &wire); err != nil {
		return ArticleDetail{}, err
	}
	return wireToArticleDetail(wire), nil
}

// Top returns the most recently published articles.
func (c *Client) Top(ctx context.Context, limit int) ([]Article, error) {
	if limit <= 0 {
		limit = 20
	}
	params := url.Values{}
	params.Set("page_size", strconv.Itoa(limit))
	params.Set("page", "1")
	params.Set("order", "published_date")
	params.Set("order_direction", "desc")

	rawURL := c.baseURL + "/v2/articles?" + params.Encode()
	var wire []wireArticle
	if err := c.getJSON(ctx, rawURL, &wire); err != nil {
		return nil, err
	}
	out := make([]Article, len(wire))
	for i, w := range wire {
		out[i] = wireToArticle(w)
	}
	return out, nil
}

// Categories returns all article categories.
func (c *Client) Categories(ctx context.Context) ([]Category, error) {
	rawURL := c.baseURL + "/v2/categories"
	var wire []wireCategory
	if err := c.getJSON(ctx, rawURL, &wire); err != nil {
		return nil, err
	}
	out := make([]Category, len(wire))
	for i, w := range wire {
		out[i] = wireToCategory(w)
	}
	return out, nil
}
