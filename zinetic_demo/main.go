package main

import (
	"fmt"
	"time"
)

const (
	lookback     = 15 * time.Minute
	ingestionLag = 5 * time.Minute
)

type Window struct {
	Start time.Time
	End   time.Time
}

type StreamCount struct {
	Stream string
	Count  int
}

func buildWindow(now time.Time) Window {
	end := now.UTC().Add(-ingestionLag)
	start := end.Add(-lookback)

	return Window{
		Start: start,
		End:   end,
	}
}

func main() {
	window := buildWindow(time.Now())

	fmt.Printf("window_start=%s\n", window.Start.Format(time.RFC3339))
	fmt.Printf("window_end=%s\n", window.End.Format(time.RFC3339))

	// Practice values only—not real Graph results.
	sampleCounts := []StreamCount{
		{Stream: "sign-ins", Count: 3},
		{Stream: "directory-audits", Count: 1},
	}

	for _, result := range sampleCounts {
		fmt.Printf("sample_stream=%s sample_count=%d\n", result.Stream, result.Count)
	}
}
