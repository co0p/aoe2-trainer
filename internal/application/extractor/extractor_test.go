package extractor

import (
	"context"
	"errors"
	"testing"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
)

type fakeFetcher struct {
	page   []byte
	err    error
	gotURL string
}

func (f *fakeFetcher) Fetch(_ context.Context, url string) ([]byte, error) {
	f.gotURL = url
	return f.page, f.err
}

type fakeParser struct {
	order   *buildorder.BuildOrder
	err     error
	gotPage []byte
	gotURL  string
}

func (p *fakeParser) Parse(page []byte, sourceURL string) (*buildorder.BuildOrder, error) {
	p.gotPage = page
	p.gotURL = sourceURL
	return p.order, p.err
}

type fakeWriter struct {
	path string
	err  error
	got  *buildorder.BuildOrder
}

func (w *fakeWriter) Write(order *buildorder.BuildOrder) (string, error) {
	w.got = order
	return w.path, w.err
}

func TestExtract(t *testing.T) {
	const url = "https://example.com/build-orders/example"
	order := &buildorder.BuildOrder{ID: "example"}
	fetcher := &fakeFetcher{page: []byte("<html></html>")}
	parser := &fakeParser{order: order}
	writer := &fakeWriter{path: "example.json"}

	path, err := New(fetcher, parser, writer).Extract(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	if path != "example.json" {
		t.Errorf("path = %q", path)
	}
	if fetcher.gotURL != url {
		t.Errorf("fetch url = %q", fetcher.gotURL)
	}
	if string(parser.gotPage) != "<html></html>" {
		t.Errorf("parser page = %q", parser.gotPage)
	}
	if parser.gotURL != url {
		t.Errorf("parser url = %q", parser.gotURL)
	}
	if writer.got != order {
		t.Errorf("writer order = %+v", writer.got)
	}
	if writer.got.ExtractedAt.IsZero() {
		t.Error("extractedAt is zero")
	}
}

func TestExtractFetchError(t *testing.T) {
	fetchErr := errors.New("boom")
	parser := &fakeParser{}
	writer := &fakeWriter{}

	_, err := New(&fakeFetcher{err: fetchErr}, parser, writer).Extract(context.Background(), "https://example.com")
	if !errors.Is(err, fetchErr) {
		t.Fatalf("err = %v", err)
	}
	if parser.gotPage != nil {
		t.Error("parser should not be called")
	}
	if writer.got != nil {
		t.Error("writer should not be called")
	}
}
