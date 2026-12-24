// Package lesson0 contains small examples used by the main demo program.
package lesson0

import (
	"errors"
	"fmt"
	"strings"
)

// Event is a small record used by the slice and map examples.
type Event struct {
	ID     string
	Result string
}

// SuccessfulIDs returns the IDs of events whose result is "success".
func SuccessfulIDs(events []Event) []string {
	ids := make([]string, 0, len(events))
	for _, event := range events {
		if event.Result == "success" {
			ids = append(ids, event.ID)
		}
	}
	return ids
}

// CountByResult counts how many events have each result value.
func CountByResult(events []Event) map[string]int {
	counts := make(map[string]int)
	for _, event := range events {
		counts[event.Result]++
	}
	return counts
}

// HasResult reports whether result is a key in counts.
func HasResult(counts map[string]int, result string) bool {
	_, ok := counts[result]
	return ok
}

// Counter demonstrates a type with receiver methods.
type Counter struct {
	total int
}

// Add increases the counter by amount.
func (c *Counter) Add(amount int) {
	c.total += amount
}

// Total returns the current counter value.
func (c Counter) Total() int {
	return c.total
}

// EventSource provides events a page at a time.
type EventSource interface {
	NextPage() ([]Event, bool)
}

// FakeSource is a simple in-memory implementation of EventSource.
type FakeSource struct {
	Pages    [][]Event
	nextPage int
}

// NextPage returns the next page and true, or nil and false when no pages remain.
func (s *FakeSource) NextPage() ([]Event, bool) {
	if s == nil || s.nextPage >= len(s.Pages) {
		return nil, false
	}

	page := s.Pages[s.nextPage]
	s.nextPage++
	return page, true
}

// CollectAll reads every page from source and combines the events.
func CollectAll(source EventSource) []Event {
	if source == nil {
		return nil
	}

	var all []Event
	for {
		page, ok := source.NextPage()
		if !ok {
			return all
		}
		all = append(all, page...)
	}
}

var (
	// ErrEmptyID means an event does not have an ID.
	ErrEmptyID = errors.New("event ID is empty")
	// ErrPageTooLarge means a page contains more events than allowed.
	ErrPageTooLarge = errors.New("page is larger than the allowed maximum")
	// ErrInvalidPageSize means the maximum page size is not positive.
	ErrInvalidPageSize = errors.New("maximum page size must be greater than zero")
	// ErrWorkFailed is returned by DoWork when its failure example is selected.
	ErrWorkFailed = errors.New("simulated work failure")
)

// ValidatePage checks that max is positive, the page is within the limit,
// and every event has a non-empty ID.
func ValidatePage(events []Event, max int) error {
	if max <= 0 {
		return ErrInvalidPageSize
	}
	if len(events) > max {
		return fmt.Errorf("%w: got %d events, maximum is %d", ErrPageTooLarge, len(events), max)
	}
	for index, event := range events {
		if strings.TrimSpace(event.ID) == "" {
			return fmt.Errorf("%w at index %d", ErrEmptyID, index)
		}
	}
	return nil
}

// Describe turns a validation error into a short message for the demo.
func Describe(err error) string {
	if err == nil {
		return "valid"
	}
	return err.Error()
}

// Recorder stores steps so the demo can show that deferred cleanup runs.
type Recorder struct {
	Steps []string
}

// DoWork records work and cleanup steps. When fail is true it returns
// ErrWorkFailed, but the deferred cleanup step still runs.
func DoWork(recorder *Recorder, fail bool) error {
	if recorder == nil {
		return errors.New("recorder cannot be nil")
	}

	recorder.Steps = append(recorder.Steps, "started")
	defer func() {
		recorder.Steps = append(recorder.Steps, "cleanup")
	}()

	if fail {
		recorder.Steps = append(recorder.Steps, "failed")
		return ErrWorkFailed
	}

	recorder.Steps = append(recorder.Steps, "completed")
	return nil
}
