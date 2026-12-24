package lesson0

import (
	"errors"
	"reflect"
	"testing"
)

func TestSuccessfulIDsAndCountByResult(t *testing.T) {
	events := []Event{
		{ID: "a", Result: "success"},
		{ID: "b", Result: "failure"},
		{ID: "c", Result: "success"},
	}

	if got, want := SuccessfulIDs(events), []string{"a", "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("SuccessfulIDs() = %v, want %v", got, want)
	}

	counts := CountByResult(events)
	if counts["success"] != 2 || counts["failure"] != 1 {
		t.Errorf("CountByResult() = %v, unexpected counts", counts)
	}
	if !HasResult(counts, "success") || HasResult(counts, "timeout") {
		t.Errorf("HasResult() returned unexpected values for %v", counts)
	}
}

func TestCounterMethods(t *testing.T) {
	var counter Counter
	counter.Add(2)
	counter.Add(3)

	if got, want := counter.Total(), 5; got != want {
		t.Errorf("Total() = %d, want %d", got, want)
	}
}

func TestCollectAllPages(t *testing.T) {
	firstPage := []Event{{ID: "a", Result: "success"}}
	secondPage := []Event{{ID: "b", Result: "failure"}, {ID: "c", Result: "success"}}
	source := &FakeSource{Pages: [][]Event{firstPage, secondPage}}

	got := CollectAll(source)
	want := []Event{
		{ID: "a", Result: "success"},
		{ID: "b", Result: "failure"},
		{ID: "c", Result: "success"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("CollectAll() = %v, want %v", got, want)
	}
}

func TestValidatePage(t *testing.T) {
	tests := []struct {
		name string
		page []Event
		max  int
		want error
	}{
		{
			name: "valid page",
			page: []Event{{ID: "a"}},
			max:  2,
		},
		{
			name: "empty ID",
			page: []Event{{ID: " "}},
			max:  2,
			want: ErrEmptyID,
		},
		{
			name: "page too large",
			page: []Event{{ID: "a"}, {ID: "b"}},
			max:  1,
			want: ErrPageTooLarge,
		},
		{
			name: "invalid maximum",
			page: []Event{{ID: "a"}},
			max:  0,
			want: ErrInvalidPageSize,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidatePage(test.page, test.max)
			if !errors.Is(err, test.want) {
				t.Errorf("ValidatePage() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestDoWorkAlwaysRunsDeferredCleanup(t *testing.T) {
	tests := []struct {
		name string
		fail bool
		want []string
		err  error
	}{
		{
			name: "success",
			want: []string{"started", "completed", "cleanup"},
		},
		{
			name: "failure",
			fail: true,
			want: []string{"started", "failed", "cleanup"},
			err:  ErrWorkFailed,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var recorder Recorder
			err := DoWork(&recorder, test.fail)
			if !errors.Is(err, test.err) {
				t.Errorf("DoWork() error = %v, want %v", err, test.err)
			}
			if !reflect.DeepEqual(recorder.Steps, test.want) {
				t.Errorf("DoWork() steps = %v, want %v", recorder.Steps, test.want)
			}
		})
	}
}
