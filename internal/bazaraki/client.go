// Package bazaraki fetches and parses search results from bazaraki.com.
package bazaraki

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Client struct {
	http     *http.Client
	maxPages int
}

func NewClient(maxPages int) *Client {
	return &Client{
		http:     &http.Client{Timeout: 20 * time.Second},
		maxPages: maxPages,
	}
}

type page struct {
	Listing  string `json:"listing"`
	LastPage bool   `json:"last_page"`
}

// Fetch returns the ads from up to maxPages pages of the search.
func (c *Client) Fetch(ctx context.Context, searchURL *url.URL) ([]Ad, error) {
	var ads []Ad

	for n := 1; n <= c.maxPages; n++ {
		if n > 1 {
			delay := 5*time.Second + rand.N(10*time.Second)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		p, err := c.fetchPage(ctx, searchURL, n)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", n, err)
		}

		pageAds, err := Parse(p.Listing)
		if err != nil {
			return nil, fmt.Errorf("page %d: parse: %w", n, err)
		}
		ads = append(ads, pageAds...)

		// last_page is not reliable: it stays false past the end.
		if p.LastPage || len(pageAds) == 0 {
			break
		}
	}

	return ads, nil
}

func (c *Client) fetchPage(ctx context.Context, searchURL *url.URL, n int) (*page, error) {
	u := *searchURL
	q := u.Query()
	q.Set("page", strconv.Itoa(n))
	u.RawQuery = q.Encode()

	body, err := c.get(ctx, u.String(), http.Header{
		"X-Requested-With": {"XMLHttpRequest"},
		"Accept":           {"application/json, text/javascript, */*; q=0.01"},
	})
	if err != nil {
		return nil, err
	}

	var p page
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return &p, nil
}

// Coordinates fetches the ad page at link and returns the map pin the
// seller set, or nil if the ad has none.
func (c *Client) Coordinates(ctx context.Context, link string) (*Coordinates, error) {
	body, err := c.get(ctx, link, http.Header{"Accept": {"text/html"}})
	if err != nil {
		return nil, err
	}
	return parseCoordinates(body)
}

const maxBodySize = 10 << 20

func (c *Client) get(ctx context.Context, rawURL string, header http.Header) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header = header
	req.Header.Set("User-Agent", "CERN-LineMode/2.15 libwww/2.17b3")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("bad status %d: %s", resp.StatusCode, body)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
}
