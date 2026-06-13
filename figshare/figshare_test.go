package figshare_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/figshare-cli/figshare"
)

func newTestClient(ts *httptest.Server) *figshare.Client {
	cfg := figshare.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return figshare.NewClient(cfg)
}

func TestSearchReturnsArticles(t *testing.T) {
	articles := []map[string]any{
		{
			"id":                int64(123),
			"title":             "Test Dataset",
			"doi":               "10.1234/test",
			"url_public_html":   "https://figshare.com/articles/123",
			"published_date":    "2024-01-01",
			"defined_type_name": "dataset",
			"authors":           []map[string]string{{"full_name": "Jane Doe"}},
			"tags":              []string{"science", "data"},
			"thumb":             "",
		},
		{
			"id":                int64(456),
			"title":             "Another Paper",
			"doi":               "10.1234/paper",
			"url_public_html":   "https://figshare.com/articles/456",
			"published_date":    "2024-02-01",
			"defined_type_name": "paper",
			"authors":           []map[string]string{{"full_name": "John Smith"}},
			"tags":              []string{"physics"},
			"thumb":             "",
		},
	}
	body, _ := json.Marshal(articles)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		if !strings.Contains(r.URL.RawQuery, "search_for") {
			t.Errorf("search_for param missing: %s", r.URL.RawQuery)
		}
		_, _ = w.Write(body)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	results, err := c.Search(context.Background(), "machine learning", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("want 2 results, got %d", len(results))
	}
	if results[0].Title != "Test Dataset" {
		t.Errorf("first title = %q", results[0].Title)
	}
	if results[0].Authors != "Jane Doe" {
		t.Errorf("authors = %q", results[0].Authors)
	}
	if results[0].Tags != "science, data" {
		t.Errorf("tags = %q", results[0].Tags)
	}
}

func TestSearchEmpty(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("[]"))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	results, err := c.Search(context.Background(), "zzznomatch", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Errorf("want 0 results, got %d", len(results))
	}
}

func TestGetArticleDetail(t *testing.T) {
	detail := map[string]any{
		"id":                int64(789),
		"title":             "My Dataset",
		"doi":               "10.6084/m9.figshare.789",
		"url_public_html":   "https://figshare.com/articles/789",
		"published_date":    "2024-03-01",
		"defined_type_name": "dataset",
		"authors":           []map[string]string{{"full_name": "Alice"}},
		"tags":              []string{"biology"},
		"thumb":             "",
		"description":       "<p>This is a <b>great</b> dataset.</p>",
		"citation":          "Alice (2024). My Dataset.",
		"license":           map[string]string{"name": "CC BY 4.0", "url": "https://creativecommons.org/licenses/by/4.0/"},
		"categories":        []map[string]any{{"id": 1, "title": "Biology", "parent_id": 0}},
		"files":             []map[string]any{{"id": int64(1), "name": "data.csv", "size": int64(1024), "download_url": "https://ndownloader.figshare.com/files/1"}},
	}
	body, _ := json.Marshal(detail)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	d, err := c.GetArticle(context.Background(), 789)
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "My Dataset" {
		t.Errorf("title = %q", d.Title)
	}
	// HTML tags should be stripped
	if strings.Contains(d.Description, "<p>") || strings.Contains(d.Description, "<b>") {
		t.Errorf("description still contains HTML: %q", d.Description)
	}
	if !strings.Contains(d.Description, "great") {
		t.Errorf("description lost content: %q", d.Description)
	}
	if d.License != "CC BY 4.0" {
		t.Errorf("license = %q", d.License)
	}
	if d.Categories != "Biology" {
		t.Errorf("categories = %q", d.Categories)
	}
	if d.Files != "data.csv" {
		t.Errorf("files = %q", d.Files)
	}
	if d.FileCount != 1 {
		t.Errorf("file_count = %d", d.FileCount)
	}
}

func TestGetArticle404(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.GetArticle(context.Background(), 999999)
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}

func TestTop(t *testing.T) {
	articles := []map[string]any{
		{
			"id":                int64(1),
			"title":             "Recent Article",
			"doi":               "",
			"url_public_html":   "https://figshare.com/articles/1",
			"published_date":    "2026-06-14",
			"defined_type_name": "figure",
			"authors":           []map[string]string{},
			"tags":              []string{},
			"thumb":             "",
		},
	}
	body, _ := json.Marshal(articles)

	var gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write(body)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	results, err := c.Top(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("want 1 result, got %d", len(results))
	}
	if !strings.Contains(gotQuery, "order=published_date") {
		t.Errorf("top did not request published_date order: %s", gotQuery)
	}
}

func TestCategories(t *testing.T) {
	cats := []map[string]any{
		{"id": 1, "title": "Biology", "parent_id": 0},
		{"id": 2, "title": "Physics", "parent_id": 0},
	}
	body, _ := json.Marshal(cats)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	results, err := c.Categories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("want 2 categories, got %d", len(results))
	}
	if results[0].Title != "Biology" {
		t.Errorf("first category = %q", results[0].Title)
	}
}

func TestRetryOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("[]"))
	}))
	defer ts.Close()

	cfg := figshare.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := figshare.NewClient(cfg)

	start := time.Now()
	_, err := c.Search(context.Background(), "test", 10)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestPacing(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("[]"))
	}))
	defer ts.Close()

	cfg := figshare.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 50 * time.Millisecond
	cfg.Retries = 0
	c := figshare.NewClient(cfg)

	start := time.Now()
	_, _ = c.Search(context.Background(), "a", 1)
	_, _ = c.Top(context.Background(), 1)
	if time.Since(start) < 50*time.Millisecond {
		t.Error("pacing did not delay between requests")
	}
}
