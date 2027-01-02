package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

const (
	lookback         = 15 * time.Minute
	ingestionLag     = 5 * time.Minute
	maxPages         = 50
	maxResponseBytes = 1 << 20
)

type Window struct {
	Start time.Time
	End   time.Time
}

type CollectionStats struct {
	Pages   int
	Records int
}

type responsePage struct {
	Value    []json.RawMessage `json:"value"`
	NextLink string            `json:"@odata.nextLink"`
}

func buildWindow(now time.Time) Window {
	end := now.UTC().Add(-ingestionLag)
	start := end.Add(-lookback)
	return Window{Start: start, End: end}
}

func collectCount(ctx context.Context, client *http.Client, firstURL string) (CollectionStats, error) {
	var stats CollectionStats
	if client == nil {
		return stats, errors.New("HTTP client is required")
	}
	if firstURL == "" {
		return stats, errors.New("first page URL is required")
	}

	nextURL := firstURL
	visited := make(map[string]struct{})
	for nextURL != "" {
		if stats.Pages >= maxPages {
			return stats, fmt.Errorf("page limit exceeded (%d)", maxPages)
		}
		if _, exists := visited[nextURL]; exists {
			return stats, errors.New("pagination link cycle detected")
		}
		visited[nextURL] = struct{}{}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, nextURL, nil)
		if err != nil {
			return stats, errors.New("invalid page URL")
		}
		resp, err := client.Do(req)
		if err != nil {
			return stats, fmt.Errorf("request for page %d failed", stats.Pages+1)
		}

		if resp.StatusCode != http.StatusOK {
			_ = resp.Body.Close()
			return stats, fmt.Errorf("page %d returned HTTP %d", stats.Pages+1, resp.StatusCode)
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
		_ = resp.Body.Close()
		if readErr != nil {
			return stats, fmt.Errorf("could not read page %d", stats.Pages+1)
		}
		if len(body) > maxResponseBytes {
			return stats, fmt.Errorf("page %d exceeded the response size limit", stats.Pages+1)
		}

		var page responsePage
		if err := json.Unmarshal(body, &page); err != nil {
			return stats, fmt.Errorf("page %d contained invalid JSON", stats.Pages+1)
		}

		stats.Pages++
		stats.Records += len(page.Value)
		nextURL = page.NextLink
	}

	return stats, nil
}

func main() {
	window := buildWindow(time.Now())
	log.Printf("window_start=%s", window.Start.Format(time.RFC3339))
	log.Printf("window_end=%s", window.End.Format(time.RFC3339))
	log.Printf("lookback=%s ingestion_lag=%s", lookback, ingestionLag)
	log.Printf("mode=mock-only; run go test ./... to exercise synthetic paginated responses")
}
