package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRunUsesCLIOptions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want GET", r.Method)
		}
		if r.URL.Path != "/todos" {
			t.Errorf("path = %q, want /todos", r.URL.Path)
		}
		if got := r.URL.Query().Get("userId"); got != "7" {
			t.Errorf("userId = %q, want 7", got)
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `[{"userId":7,"id":21,"title":"practice CLI flags","completed":true}]`)
	}))
	defer server.Close()

	var stdout, stderr bytes.Buffer
	err := run(
		[]string{"-user-id", "7", "-base-url", server.URL, "-timeout", "2s"},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
	}

	const want = "Found 1 todos for user 7\n- #21: practice CLI flags (completed: true)\n"
	if got := stdout.String(); got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

func TestRunRejectsInvalidUserID(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-user-id", "0"}, &stdout, &stderr)

	if err == nil {
		t.Fatal("run() error = nil, want invalid user ID error")
	}
	if got := err.Error(); got != "user ID must be greater than zero: 0" {
		t.Errorf("error = %q, want invalid user ID message", got)
	}
}

func TestRunRejectsNonPositiveTimeout(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-timeout", "0s"}, &stdout, &stderr)

	if err == nil {
		t.Fatal("run() error = nil, want invalid timeout error")
	}
	if got := err.Error(); got != "timeout must be greater than zero" {
		t.Errorf("error = %q, want invalid timeout message", got)
	}
}
func TestParseCompletedFilter(t *testing.T) {
	trueValue := true
	falseValue := false
	tests := []struct {
		name    string
		value   string
		want    *bool
		wantErr bool
	}{
		{name: "all", value: "all", want: nil},
		{name: "true", value: "true", want: &trueValue},
		{name: "false", value: "false", want: &falseValue},
		{name: "invalid", value: "sometimes", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseCompletedFilter(test.value)
			if test.wantErr {
				if err == nil {
					t.Fatal("expected an error for invalid filter")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseCompletedFilter() error = %v", err)
			}
			if test.want == nil {
				if got != nil {
					t.Fatalf("got %v, want no filter", *got)
				}
			} else if got == nil || *got != *test.want {
				t.Fatalf("got %v, want %v", got, *test.want)
			}
		})
	}
}
func TestRunSendsCompletionFilter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("userId"); got != "7" {
			t.Errorf("userId = %q, want 7", got)
		}
		if got := r.URL.Query().Get("completed"); got != "false" {
			t.Errorf("completed = %q, want false", got)
		}
		fmt.Fprintln(w, `[]`)
	}))
	defer server.Close()
	var stdout, stderr bytes.Buffer
	err := run(
		[]string{"-user-id", "7", "-completed", "false", "-base-url", server.URL},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
	}
}

func TestRunWritesOutputFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `[{"userId":7,"id":21,"title":"save output","completed":true}]`)
	}))
	defer server.Close()
	outputPath := filepath.Join(t.TempDir(), "todos.json")
	args := []string{
		"-format", "json",
		"-base-url", server.URL,
		"-output-file", outputPath,
	}
	var stdout, stderr bytes.Buffer
	if err := run(args, &stdout, &stderr); err != nil {
		t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty when writing to a file", stdout.String())
	}
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	var got []struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("output file is not valid JSON: %v; data = %q", err, data)
	}
	if len(got) != 1 || got[0].ID != 21 {
		t.Errorf("file todos = %+v, want one todo with ID 21", got)
	}
}

func TestRunOutputsJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("userId"); got != "7" {
			t.Errorf("userId = %q, want 7", got)
		}
		if got := r.URL.Query().Get("completed"); got != "false" {
			t.Errorf("completed = %q, want false", got)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `[{"userId":7,"id":21,"title":"JSON output example","completed":false}]`)
	}))
	defer server.Close()
	var stdout, stderr bytes.Buffer
	err := run(
		[]string{"-user-id", "7", "-completed", "false", "-format", "json", "-base-url", server.URL},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
	}
	type outputTodo struct {
		UserID    int    `json:"userId"`
		ID        int    `json:"id"`
		Title     string `json:"title"`
		Completed bool   `json:"completed"`
	}
	var got []outputTodo
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not valid JSON: %v; output = %q", err, stdout.String())
	}
	if len(got) != 1 {
		t.Fatalf("got %d todos, want 1", len(got))
	}
	want := outputTodo{UserID: 7, ID: 21, Title: "JSON output example", Completed: false}
	if got[0] != want {
		t.Errorf("JSON todo = %+v, want %+v", got[0], want)
	}
}
func TestRunRejectsInvalidOutputFormat(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-format", "xml"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("run() error = nil, want invalid format error")
	}
	if got := err.Error(); got != "format must be text, table, json, ndjson, csv, or summary" {
		t.Errorf("error = %q, want invalid format message", got)
	}
}
func TestRunSendsLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("userId"); got != "7" {
			t.Errorf("userId = %q, want 7", got)
		}
		if got := r.URL.Query().Get("_limit"); got != "2" {
			t.Errorf("_limit = %q, want 2", got)
		}
		fmt.Fprintln(w, `[]`)
	}))
	defer server.Close()
	var stdout, stderr bytes.Buffer
	err := run(
		[]string{"-user-id", "7", "-limit", "2", "-base-url", server.URL},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
	}
}
func TestRunRejectsNegativeLimit(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-limit", "-1"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("run() error = nil, want negative-limit error")
	}
	if got := err.Error(); got != "limit cannot be negative: -1" {
		t.Errorf("error = %q, want negative-limit message", got)
	}
}
func TestRunSortsTodos(t *testing.T) {
	tests := []struct {
		name    string
		sortBy  string
		wantIDs []int
	}{
		{name: "default keeps API order", sortBy: "", wantIDs: []int{1, 2}},
		{name: "ID ascending", sortBy: "id", wantIDs: []int{1, 2}},
		{name: "title case-insensitive ascending", sortBy: "title", wantIDs: []int{2, 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintln(w, `[{"userId":1,"id":1,"title":"zeta","completed":false},{"userId":1,"id":2,"title":"Alpha","completed":true}]`)
			}))
			defer server.Close()
			args := []string{"-format", "json", "-base-url", server.URL}
			if test.sortBy != "" {
				args = append(args, "-sort-by", test.sortBy)
			}
			var stdout, stderr bytes.Buffer
			err := run(args, &stdout, &stderr)
			if err != nil {
				t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
			}
			var got []struct {
				ID int `json:"id"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
				t.Fatalf("stdout is not valid JSON: %v; output = %q", err, stdout.String())
			}
			if len(got) != len(test.wantIDs) {
				t.Fatalf("got %d todos, want %d", len(got), len(test.wantIDs))
			}
			for i, wantID := range test.wantIDs {
				if got[i].ID != wantID {
					t.Errorf("todo %d ID = %d, want %d", i, got[i].ID, wantID)
				}
			}
		})
	}
}
func TestRunRejectsInvalidSortBy(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-sort-by", "date"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("run() error = nil, want invalid sort option error")
	}
	if got := err.Error(); got != "sort-by must be none, id, title, or completed" {
		t.Errorf("error = %q, want invalid sort option message", got)
	}
}
func TestRunSortsTodosDescending(t *testing.T) {
	tests := []struct {
		name    string
		sortBy  string
		wantIDs []int
	}{
		{name: "ID descending", sortBy: "id", wantIDs: []int{2, 1}},
		{name: "title descending", sortBy: "title", wantIDs: []int{1, 2}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintln(w, `[{"userId":1,"id":1,"title":"zeta","completed":false},{"userId":1,"id":2,"title":"Alpha","completed":true}]`)
			}))
			defer server.Close()
			args := []string{
				"-format", "json",
				"-base-url", server.URL,
				"-sort-by", test.sortBy,
				"-order", "desc",
			}
			var stdout, stderr bytes.Buffer
			err := run(args, &stdout, &stderr)
			if err != nil {
				t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
			}
			var got []struct {
				ID int `json:"id"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
				t.Fatalf("stdout is not valid JSON: %v; output = %q", err, stdout.String())
			}
			if len(got) != len(test.wantIDs) {
				t.Fatalf("got %d todos, want %d", len(got), len(test.wantIDs))
			}
			for i, wantID := range test.wantIDs {
				if got[i].ID != wantID {
					t.Errorf("todo %d ID = %d, want %d", i, got[i].ID, wantID)
				}
			}
		})
	}
}
func TestRunRejectsInvalidSortOrder(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-order", "sideways"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("run() error = nil, want invalid order error")
	}
	if got := err.Error(); got != "order must be asc or desc" {
		t.Errorf("error = %q, want invalid order message", got)
	}
}
func TestRunSendsOffset(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("userId"); got != "7" {
			t.Errorf("userId = %q, want 7", got)
		}
		if got := r.URL.Query().Get("completed"); got != "false" {
			t.Errorf("completed = %q, want false", got)
		}
		if got := r.URL.Query().Get("_limit"); got != "3" {
			t.Errorf("_limit = %q, want 3", got)
		}
		if got := r.URL.Query().Get("_start"); got != "4" {
			t.Errorf("_start = %q, want 4", got)
		}
		fmt.Fprintln(w, `[]`)
	}))
	defer server.Close()
	var stdout, stderr bytes.Buffer
	err := run(
		[]string{"-user-id", "7", "-completed", "false", "-limit", "3", "-offset", "4", "-base-url", server.URL},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
	}
}
func TestRunRejectsNegativeOffset(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-offset", "-1"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("run() error = nil, want negative-offset error")
	}
	if got := err.Error(); got != "offset cannot be negative: -1" {
		t.Errorf("error = %q, want negative-offset message", got)
	}
}
func TestRunFiltersTitlesCaseInsensitively(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `[{"userId":1,"id":1,"title":"Learn Go","completed":false},{"userId":1,"id":2,"title":"write tests","completed":false},{"userId":1,"id":3,"title":"Go CLI","completed":true}]`)
	}))
	defer server.Close()
	var stdout, stderr bytes.Buffer
	err := run(
		[]string{"-title-contains", "go", "-format", "json", "-base-url", server.URL},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
	}
	var got []struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not valid JSON: %v; output = %q", err, stdout.String())
	}
	if len(got) != 2 {
		t.Fatalf("got %d todos, want 2", len(got))
	}
	if got[0].ID != 1 || got[1].ID != 3 {
		t.Errorf("matching todo IDs = [%d, %d], want [1, 3]", got[0].ID, got[1].ID)
	}
}

func TestRunFiltersTodosByIDRange(t *testing.T) {
	tests := []struct {
		name    string
		minID   string
		maxID   string
		wantIDs []int
	}{
		{name: "inclusive range", minID: "2", maxID: "8", wantIDs: []int{5}},
		{name: "equal bounds", minID: "5", maxID: "5", wantIDs: []int{5}},
		{name: "minimum only", minID: "6", wantIDs: []int{9}},
		{name: "maximum only", maxID: "4", wantIDs: []int{1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintln(w, `[{"userId":1,"id":1,"title":"first","completed":false},{"userId":1,"id":5,"title":"middle","completed":true},{"userId":1,"id":9,"title":"last","completed":false}]`)
			}))
			defer server.Close()
			args := []string{"-format", "json", "-base-url", server.URL}
			if test.minID != "" {
				args = append(args, "-min-id", test.minID)
			}
			if test.maxID != "" {
				args = append(args, "-max-id", test.maxID)
			}
			var stdout, stderr bytes.Buffer
			if err := run(args, &stdout, &stderr); err != nil {
				t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
			}
			var got []struct {
				ID int `json:"id"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
				t.Fatalf("stdout is not valid JSON: %v; output = %q", err, stdout.String())
			}
			if len(got) != len(test.wantIDs) {
				t.Fatalf("got %d todos, want %d", len(got), len(test.wantIDs))
			}
			for i, wantID := range test.wantIDs {
				if got[i].ID != wantID {
					t.Errorf("todo %d ID = %d, want %d", i, got[i].ID, wantID)
				}
			}
		})
	}
}
func TestRunRejectsInvalidIDRange(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "negative minimum", args: []string{"-min-id", "-1"}, want: "min ID cannot be negative: -1"},
		{name: "negative maximum", args: []string{"-max-id", "-1"}, want: "max ID cannot be negative: -1"},
		{name: "minimum exceeds maximum", args: []string{"-min-id", "9", "-max-id", "8"}, want: "min ID cannot exceed max ID: 9 > 8"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			err := run(test.args, &stdout, &stderr)
			if err == nil {
				t.Fatal("run() error = nil, want invalid ID-range error")
			}
			if err.Error() != test.want {
				t.Errorf("error = %q, want %q", err.Error(), test.want)
			}
		})
	}
}

func TestRunExcludesTitlesCaseInsensitively(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantIDs []int
	}{
		{name: "exclusion only", args: []string{"-title-excludes", "GO"}, wantIDs: []int{2}},
		{name: "include and exclude combine", args: []string{"-title-contains", "go", "-title-excludes", "CLI"}, wantIDs: []int{1, 4}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintln(w, `[{"userId":1,"id":1,"title":"Learn Go","completed":false},{"userId":1,"id":2,"title":"write tests","completed":false},{"userId":1,"id":3,"title":"Go CLI","completed":true},{"userId":1,"id":4,"title":"Go tooling","completed":false}]`)
			}))
			defer server.Close()
			args := append([]string{"-format", "json", "-base-url", server.URL}, test.args...)
			var stdout, stderr bytes.Buffer
			if err := run(args, &stdout, &stderr); err != nil {
				t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
			}
			var got []struct {
				ID int `json:"id"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
				t.Fatalf("stdout is not valid JSON: %v; output = %q", err, stdout.String())
			}
			if len(got) != len(test.wantIDs) {
				t.Fatalf("got %d todos, want %d", len(got), len(test.wantIDs))
			}
			for i, wantID := range test.wantIDs {
				if got[i].ID != wantID {
					t.Errorf("todo %d ID = %d, want %d", i, got[i].ID, wantID)
				}
			}
		})
	}
}

func TestRunOutputsCSV(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `[{"userId":7,"id":21,"title":"write, CSV output","completed":true}]`)
	}))
	defer server.Close()
	var stdout, stderr bytes.Buffer
	err := run(
		[]string{"-user-id", "7", "-format", "csv", "-base-url", server.URL},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
	}
	const want = "id,userId,title,completed\n21,7,\"write, CSV output\",true\n"
	if got := stdout.String(); got != want {
		t.Errorf("CSV output = %q, want %q", got, want)
	}
}

func TestRunOutputsNDJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `[{"userId":7,"id":21,"title":"learn NDJSON","completed":true},{"userId":7,"id":22,"title":"one object per line","completed":false}]`)
	}))
	defer server.Close()
	args := []string{"-format", "ndjson", "-base-url", server.URL}
	var stdout, stderr bytes.Buffer
	if err := run(args, &stdout, &stderr); err != nil {
		t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
	}
	lines := bytes.Split(bytes.TrimSpace(stdout.Bytes()), []byte("\n"))
	wantIDs := []int{21, 22}
	if len(lines) != len(wantIDs) {
		t.Fatalf("got %d JSON lines, want %d; output = %q", len(lines), len(wantIDs), stdout.String())
	}
	for i, line := range lines {
		var todo struct {
			ID int `json:"id"`
		}
		if err := json.Unmarshal(line, &todo); err != nil {
			t.Fatalf("line %d is not valid JSON: %v; line = %q", i, err, line)
		}
		if todo.ID != wantIDs[i] {
			t.Errorf("line %d has ID %d, want %d", i, todo.ID, wantIDs[i])
		}
	}
}

func TestRunOutputsTable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `[{"userId":7,"id":21,"title":"task\twith tab","completed":true},{"userId":7,"id":22,"title":"line\nbreak","completed":false}]`)
	}))
	defer server.Close()
	args := []string{"-format", "table", "-base-url", server.URL}
	var stdout, stderr bytes.Buffer
	if err := run(args, &stdout, &stderr); err != nil {
		t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
	}
	lines := bytes.Split(bytes.TrimSpace(stdout.Bytes()), []byte("\n"))
	if len(lines) != 3 {
		t.Fatalf("got %d table lines, want header plus 2 rows; output = %q", len(lines), stdout.String())
	}
	headers := [][]byte{[]byte("ID"), []byte("USER ID"), []byte("COMPLETED"), []byte("TITLE")}
	values := [][]byte{[]byte("21"), []byte("7"), []byte("true"), []byte("task with tab")}
	for i, header := range headers {
		headerIndex := bytes.Index(lines[0], header)
		valueIndex := bytes.Index(lines[1], values[i])
		if headerIndex < 0 || valueIndex != headerIndex {
			t.Errorf("column %q starts at %d in header and %d in row", header, headerIndex, valueIndex)
		}
	}
	if !bytes.Contains(lines[2], []byte("line break")) {
		t.Errorf("newline in title was not flattened to one line: %q", lines[2])
	}
}

func TestRunOutputsSummary(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `[{"userId":1,"id":1,"title":"first","completed":true},{"userId":1,"id":2,"title":"second","completed":false},{"userId":1,"id":3,"title":"third","completed":true}]`)
	}))
	defer server.Close()
	var stdout, stderr bytes.Buffer
	err := run(
		[]string{"-format", "summary", "-base-url", server.URL},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
	}
	const want = "Total: 3\nCompleted: 2\nPending: 1\n"
	if got := stdout.String(); got != want {
		t.Errorf("summary output = %q, want %q", got, want)
	}
}

func TestRunSortsTodosByCompleted(t *testing.T) {
	tests := []struct {
		name    string
		order   string
		wantIDs []int
	}{
		{name: "ascending puts pending first", order: "asc", wantIDs: []int{2, 1, 3}},
		{name: "descending puts completed first", order: "desc", wantIDs: []int{1, 3, 2}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintln(w, `[{"userId":1,"id":1,"title":"done one","completed":true},{"userId":1,"id":2,"title":"pending","completed":false},{"userId":1,"id":3,"title":"done two","completed":true}]`)
			}))
			defer server.Close()
			args := []string{
				"-format", "json",
				"-base-url", server.URL,
				"-sort-by", "completed",
				"-order", test.order,
			}
			var stdout, stderr bytes.Buffer
			if err := run(args, &stdout, &stderr); err != nil {
				t.Fatalf("run() error = %v; stderr = %s", err, stderr.String())
			}
			var got []struct {
				ID int `json:"id"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
				t.Fatalf("stdout is not valid JSON: %v; output = %q", err, stdout.String())
			}
			if len(got) != len(test.wantIDs) {
				t.Fatalf("got %d todos, want %d", len(got), len(test.wantIDs))
			}
			for i, wantID := range test.wantIDs {
				if got[i].ID != wantID {
					t.Errorf("todo %d ID = %d, want %d", i, got[i].ID, wantID)
				}
			}
		})
	}
}
