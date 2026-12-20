package site

import (
	"context"
	"testing"
)

// Run tests using `encore test`, which compiles the Encore app and then runs `go test`.
// It supports all the same flags that the `go test` command does.
// You automatically get tracing for tests in the local dev dash: http://localhost:9400
// Learn more: https://encore.dev/docs/go/develop/testing
func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "adds https scheme", in: "example.com", want: "https://example.com"},
		{name: "keeps http scheme", in: "http://example.com", want: "http://example.com"},
		{name: "trims whitespace", in: "  example.com/path  ", want: "https://example.com/path"},
		{name: "accepts uppercase scheme", in: "HTTPS://Example.com", want: "https://Example.com"},
		{name: "empty", in: "", wantErr: true},
		{name: "whitespace only", in: "   ", wantErr: true},
		{name: "unsupported scheme", in: "ftp://example.com", wantErr: true},
		{name: "missing host", in: "https:///path", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeURL(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("normalizeURL(%q) = %q, want error", tt.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("normalizeURL(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	svc, err := initService()
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	params := &AddParams{
		URL: "https://example.org",
	}
	site, err := svc.Add(ctx, params)
	if err != nil {
		t.Fatal(err)
	} else if site.URL != params.URL {
		t.Errorf("got site %+v, want %+v", *site, *params)
	} else if site.ID <= 0 {
		t.Errorf("got id %d, want positive integer", site.ID)
	}
}
