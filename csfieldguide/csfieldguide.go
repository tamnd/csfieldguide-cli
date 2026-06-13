// Package csfieldguide is the library behind the csfg command line:
// the HTTP client, request shaping, and the typed data models for the
// CS Field Guide (https://www.csfieldguide.org.nz).
//
// The Client fetches the chapter listing page and parses chapter links,
// titles, and introductory text using only the standard library. No key
// or account is required.
package csfieldguide

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultUserAgent identifies the client to csfieldguide.org.nz.
const DefaultUserAgent = "csfg/dev (+https://github.com/tamnd/csfieldguide-cli)"

// Config holds constructor parameters for Client.
type Config struct {
	// BaseURL is the root of the CS Field Guide site. Override in tests.
	BaseURL   string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
	UserAgent string
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://www.csfieldguide.org.nz",
		Rate:      200 * time.Millisecond,
		Retries:   5,
		Timeout:   30 * time.Second,
		UserAgent: DefaultUserAgent,
	}
}

// Client talks to csfieldguide.org.nz over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultConfig().BaseURL
	}
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Chapter is one chapter listed on the CS Field Guide.
type Chapter struct {
	// Number is the 1-based chapter number derived from the title.
	Number  int    `json:"number"`
	Title   string `json:"title"`
	Topic   string `json:"topic"`
	URL     string `json:"url"`
	Summary string `json:"summary"`
}

// Chapters fetches the chapter listing page and returns all chapters.
// If limit > 0 at most that many results are returned.
func (c *Client) Chapters(ctx context.Context, limit int) ([]Chapter, error) {
	url := strings.TrimRight(c.cfg.BaseURL, "/") + "/en/chapters/"
	body, err := c.get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("fetch chapters: %w", err)
	}
	chapters := parseChapters(string(body), c.cfg.BaseURL)
	if limit > 0 && limit < len(chapters) {
		chapters = chapters[:limit]
	}
	return chapters, nil
}

// Search returns chapters whose title or topic contains query (case-insensitive).
// If limit > 0 at most that many matches are returned.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Chapter, error) {
	all, err := c.Chapters(ctx, 0)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(query)
	var out []Chapter
	for _, ch := range all {
		if strings.Contains(strings.ToLower(ch.Title), q) ||
			strings.Contains(strings.ToLower(ch.Topic), q) {
			out = append(out, ch)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

// parseChapters parses the /en/chapters/ HTML listing and returns Chapter records.
// It uses only stdlib string scanning — no external HTML parser.
// The page renders each chapter as:
//   <a class="link-item" href="/en/chapters/TOPIC/">
//     <h2>N. Title</h2>
//     ...
//   </a>
func parseChapters(html, baseURL string) []Chapter {
	base := strings.TrimRight(baseURL, "/")

	var chapters []Chapter
	rest := html

	for {
		// Find a link-item anchor
		const marker = `class="link-item" href="`
		idx := strings.Index(rest, marker)
		if idx < 0 {
			break
		}
		rest = rest[idx+len(marker):]

		// Extract href value
		end := strings.IndexByte(rest, '"')
		if end < 0 {
			break
		}
		href := rest[:end]
		rest = rest[end+1:]

		// Must be an /en/chapters/TOPIC/ path (not /en/chapters/glossary/ etc.)
		if !strings.HasPrefix(href, "/en/chapters/") {
			continue
		}
		topic := strings.TrimPrefix(href, "/en/chapters/")
		topic = strings.Trim(topic, "/")
		// glossary and other non-numbered pages have no slash inside the segment
		if strings.Contains(topic, "/") || topic == "glossary" || topic == "" {
			continue
		}

		// Find the closing </a> to bound the block
		closeA := strings.Index(rest, "</a>")
		if closeA < 0 {
			break
		}
		block := rest[:closeA]
		rest = rest[closeA+4:]

		// Extract <h2> text inside the block
		h2Start := strings.Index(block, "<h2")
		if h2Start < 0 {
			continue
		}
		h2End := strings.Index(block[h2Start:], "</h2>")
		if h2End < 0 {
			continue
		}
		rawH2 := block[h2Start : h2Start+h2End+5]
		title := stripTags(rawH2)

		// Parse the chapter number from the title prefix "N. Title"
		number := 0
		dotIdx := strings.Index(title, ". ")
		if dotIdx > 0 {
			num := title[:dotIdx]
			for _, r := range num {
				if r < '0' || r > '9' {
					num = ""
					break
				}
			}
			if num != "" {
				for _, r := range num {
					number = number*10 + int(r-'0')
				}
				title = strings.TrimSpace(title[dotIdx+2:])
			}
		}

		fullURL := base + href

		chapters = append(chapters, Chapter{
			Number:  number,
			Title:   title,
			Topic:   topic,
			URL:     fullURL,
			Summary: "", // summary requires a per-chapter fetch; omit for listing speed
		})
	}
	return chapters
}

// stripTags removes HTML tags from s and decodes common HTML entities.
func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	out := b.String()
	out = strings.ReplaceAll(out, "&amp;", "&")
	out = strings.ReplaceAll(out, "&lt;", "<")
	out = strings.ReplaceAll(out, "&gt;", ">")
	out = strings.ReplaceAll(out, "&quot;", `"`)
	out = strings.ReplaceAll(out, "&#39;", "'")
	out = strings.ReplaceAll(out, "&apos;", "'")
	out = strings.ReplaceAll(out, "&#x27;", "'")
	return strings.TrimSpace(out)
}

// ─── HTTP helpers ─────────────────────────────────────────────────────────────

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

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
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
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
