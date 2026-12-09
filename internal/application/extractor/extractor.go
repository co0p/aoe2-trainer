// Package extractor orchestrates fetching, parsing, and writing a build order.
package extractor

import (
	"context"
	"fmt"
	"time"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
)

// Fetcher returns the page body for a URL.
type Fetcher interface {
	Fetch(ctx context.Context, url string) ([]byte, error)
}

// Parser turns a page body into a build order.
type Parser interface {
	Parse(page []byte, sourceURL string) (*buildorder.BuildOrder, error)
}

// Writer stores a build order and returns its location.
type Writer interface {
	Write(order *buildorder.BuildOrder) (string, error)
}

// Extractor wires the extraction steps together.
type Extractor struct {
	fetcher Fetcher
	parser  Parser
	writer  Writer
}

// New returns an Extractor with its dependencies injected.
func New(fetcher Fetcher, parser Parser, writer Writer) *Extractor {
	return &Extractor{fetcher: fetcher, parser: parser, writer: writer}
}

// Extract fetches url, parses it, writes the build order, and returns its path.
func (e *Extractor) Extract(ctx context.Context, url string) (string, error) {
	page, err := e.fetcher.Fetch(ctx, url)
	if err != nil {
		return "", fmt.Errorf("fetch: %w", err)
	}

	order, err := e.parser.Parse(page, url)
	if err != nil {
		return "", fmt.Errorf("parse: %w", err)
	}
	order.ExtractedAt = time.Now().UTC()

	path, err := e.writer.Write(order)
	if err != nil {
		return "", fmt.Errorf("write: %w", err)
	}
	return path, nil
}
