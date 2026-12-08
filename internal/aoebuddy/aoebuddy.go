// Package aoebuddy extracts build orders from aoebuddy.com.
package aoebuddy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/net/html"

	"github.com/juliangodesa/aoe2-trainer/internal/buildorder"
)

const maxPageSize = 10 << 20

var client = &http.Client{Timeout: 30 * time.Second}

// Extract fetches the page at rawURL and returns its build order.
func Extract(ctx context.Context, rawURL string) (*buildorder.BuildOrder, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("unsupported url scheme %q", u.Scheme)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "aoe2-trainer/0.1 build-order-extract")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch page: unexpected status %s", resp.Status)
	}

	doc, err := html.Parse(io.LimitReader(resp.Body, maxPageSize))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	return parse(doc, u)
}
