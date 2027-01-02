package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBuildWindowUsesUTCAndIngestionLag(t *testing.T) {
	localZone := time.FixedZone("UTC+06", 6*60*60)
	now := time.Date(2026, 11, 13, 15, 0, 0, 0, localZone)

	window := buildWindow(now)

	wantEnd := time.Date(2026, 11, 13, 8, 55, 0, 0, time.UTC)
	wantStart := time.Date(2026, 11, 13, 8, 40, 0, 0, time.UTC)
	if !window.End.Equal(wantEnd) {
		t.Errorf("window end = %s, want %s", window.End.Format(time.RFC3339), wantEnd.Format(time.RFC3339))
	}
	if !window.Start.Equal(wantStart) {
		t.Errorf("window start = %s, want %s", window.Start.Format(time.RFC3339), wantStart.Format(time.RFC3339))
	}
	if window.Start.Location() != time.UTC || window.End.Location() != time.UTC {
		t.Errorf("window times must be UTC; got start=%s end=%s", window.Start.Location(), window.End.Location())
	}
}

func TestCollectCountFollowsSyntheticPages(t *testing.T) {
	var secondPageURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/page1":
			fmt.Fprintf(w, `{"value":[{"sample":"one"}],"@odata.nextLink":%q}`, secondPageURL)
		case "/page2":
			fmt.Fprint(w, `{"value":[{"sample":"two"},{"sample":"three"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	secondPageURL = server.URL + "/page2"

	stats, err := collectCount(context.Background(), server.Client(), server.URL+"/page1")
	if err != nil {
		t.Fatalf("collectCount returned an error: %v", err)
	}
	if stats.Pages != 2 {
		t.Errorf("pages = %d, want 2", stats.Pages)
	}
	if stats.Records != 3 {
		t.Errorf("records = %d, want 3", stats.Records)
	}
}

func TestCollectCountStopsOnHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "synthetic failure", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	stats, err := collectCount(context.Background(), server.Client(), server.URL+"/page")
	if err == nil {
		t.Fatal("collectCount returned no error for HTTP 503")
	}
	if stats.Pages != 0 || stats.Records != 0 {
		t.Errorf("stats = %+v, want zero counts on first-page error", stats)
	}
}

func TestCollectCountDetectsPaginationCycle(t *testing.T) {
	var pageURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"value":[{"sample":"only"}],"@odata.nextLink":%q}`, pageURL)
	}))
	defer server.Close()
	pageURL = server.URL + "/page"

	stats, err := collectCount(context.Background(), server.Client(), pageURL)
	if err == nil {
		t.Fatal("collectCount returned no error for a pagination cycle")
	}
	if stats.Pages != 1 || stats.Records != 1 {
		t.Errorf("stats = %+v, want one processed page and one record", stats)
	}
}

func TestCollectCountRequiresClientAndURL(t *testing.T) {
	if _, err := collectCount(context.Background(), nil, "http://example.invalid"); err == nil {
		t.Error("collectCount returned no error for a nil client")
	}
	if _, err := collectCount(context.Background(), http.DefaultClient, ""); err == nil {
		t.Error("collectCount returned no error for an empty URL")
	}
}
