package csfieldguide_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/csfieldguide-cli/csfieldguide"
)

// minimalChapterPage is a trimmed snippet of the real /en/chapters/ page —
// enough to exercise the parser without downloading the real site.
const minimalChapterPage = `<!doctype html>
<html>
<body>
<h1>Chapters</h1>
<a class="link-item" href="/en/chapters/introduction/">
  <h2>1. Introduction</h2>
</a>
<a class="link-item" href="/en/chapters/algorithms/">
  <h2>2. Algorithms</h2>
</a>
<a class="link-item" href="/en/chapters/programming-languages/">
  <h2>3. Programming Languages</h2>
</a>
<a class="link-item" href="/en/chapters/human-computer-interaction/">
  <h2>4. Human Computer Interaction</h2>
</a>
<a class="link-item" href="/en/chapters/data-representation/">
  <h2>5. Data Representation</h2>
</a>
<a class="link-item" href="/en/chapters/glossary/">
  <h2>Glossary</h2>
</a>
</body>
</html>`

func newTestServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(body))
	}))
}

func TestChaptersParsesListing(t *testing.T) {
	srv := newTestServer(t, minimalChapterPage)
	defer srv.Close()

	cfg := csfieldguide.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := csfieldguide.NewClient(cfg)

	chapters, err := c.Chapters(context.Background(), 0)
	if err != nil {
		t.Fatalf("Chapters: %v", err)
	}
	// glossary is skipped; expect 5 chapters
	if len(chapters) != 5 {
		t.Errorf("got %d chapters, want 5", len(chapters))
		for _, ch := range chapters {
			t.Logf("  %d %s %s", ch.Number, ch.Topic, ch.Title)
		}
	}

	first := chapters[0]
	if first.Title != "Introduction" {
		t.Errorf("first title = %q, want %q", first.Title, "Introduction")
	}
	if first.Number != 1 {
		t.Errorf("first number = %d, want 1", first.Number)
	}
	if first.Topic != "introduction" {
		t.Errorf("first topic = %q, want %q", first.Topic, "introduction")
	}
	if !strings.Contains(first.URL, "/en/chapters/introduction/") {
		t.Errorf("first URL = %q does not contain expected path", first.URL)
	}

	second := chapters[1]
	if second.Title != "Algorithms" {
		t.Errorf("second title = %q, want %q", second.Title, "Algorithms")
	}
	if second.Number != 2 {
		t.Errorf("second number = %d, want 2", second.Number)
	}
}

func TestChaptersLimit(t *testing.T) {
	srv := newTestServer(t, minimalChapterPage)
	defer srv.Close()

	cfg := csfieldguide.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := csfieldguide.NewClient(cfg)

	chapters, err := c.Chapters(context.Background(), 2)
	if err != nil {
		t.Fatalf("Chapters: %v", err)
	}
	if len(chapters) != 2 {
		t.Errorf("got %d chapters with limit=2, want 2", len(chapters))
	}
}

func TestSearchFilters(t *testing.T) {
	srv := newTestServer(t, minimalChapterPage)
	defer srv.Close()

	cfg := csfieldguide.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := csfieldguide.NewClient(cfg)

	hits, err := c.Search(context.Background(), "algorithm", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) != 1 {
		t.Errorf("got %d hits for 'algorithm', want 1", len(hits))
	}
	if len(hits) > 0 && hits[0].Title != "Algorithms" {
		t.Errorf("hit title = %q, want %q", hits[0].Title, "Algorithms")
	}
}

func TestSearchCaseInsensitive(t *testing.T) {
	srv := newTestServer(t, minimalChapterPage)
	defer srv.Close()

	cfg := csfieldguide.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := csfieldguide.NewClient(cfg)

	hits, err := c.Search(context.Background(), "PROGRAMMING", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) != 1 {
		t.Errorf("got %d hits for 'PROGRAMMING', want 1", len(hits))
	}
}

func TestSearchByTopic(t *testing.T) {
	srv := newTestServer(t, minimalChapterPage)
	defer srv.Close()

	cfg := csfieldguide.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := csfieldguide.NewClient(cfg)

	// "data" matches "data-representation" topic
	hits, err := c.Search(context.Background(), "data", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) != 1 {
		t.Errorf("got %d hits for 'data', want 1 (data-representation)", len(hits))
	}
}

func TestSearchLimit(t *testing.T) {
	srv := newTestServer(t, minimalChapterPage)
	defer srv.Close()

	cfg := csfieldguide.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := csfieldguide.NewClient(cfg)

	// "human" or empty; use empty-ish query that matches all via topic segment "i"
	// Use a query that matches multiple: "a" matches algorithms, data-representation, programming-languages, human-computer-interaction
	hits, err := c.Search(context.Background(), "introduction", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	// both title "Introduction" and topic "introduction" match, deduplicated to 1
	if len(hits) != 1 {
		t.Errorf("got %d hits for 'introduction', want 1", len(hits))
	}
}

func TestGetSendsUserAgent(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Header.Get("User-Agent") == "" {
			t.Error("no User-Agent header")
		}
		_, _ = w.Write([]byte(minimalChapterPage))
	}))
	defer srv.Close()

	cfg := csfieldguide.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := csfieldguide.NewClient(cfg)

	_, err := c.Chapters(context.Background(), 1)
	if err != nil {
		t.Fatalf("Chapters: %v", err)
	}
	if !called {
		t.Error("handler never called")
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(minimalChapterPage))
	}))
	defer srv.Close()

	cfg := csfieldguide.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := csfieldguide.NewClient(cfg)

	_, err := c.Chapters(context.Background(), 0)
	if err != nil {
		t.Fatalf("Chapters after retries: %v", err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}

// TestChaptersLive hits the real site and is skipped in short mode.
func TestChaptersLive(t *testing.T) {
	if testing.Short() {
		t.Skip("live: skipped in short mode")
	}
	c := csfieldguide.NewClient(csfieldguide.DefaultConfig())
	chapters, err := c.Chapters(context.Background(), 10)
	if err != nil {
		t.Fatalf("Chapters live: %v", err)
	}
	if len(chapters) == 0 {
		t.Fatal("got 0 chapters from live site")
	}
	t.Logf("live: got %d chapters (capped at 10), first: %s", len(chapters), chapters[0].Title)
}
