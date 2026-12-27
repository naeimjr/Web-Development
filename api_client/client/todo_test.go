package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestGetTodoDecodesJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/todos/1" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/todos/1")
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept header = %q, want application/json", got)
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"userId":7,"id":1,"title":"learn Go","completed":false}`)
	}))
	defer server.Close()

	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	got, err := api.GetTodo(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetTodo() error = %v", err)
	}

	if got.UserID != 7 || got.ID != 1 || got.Title != "learn Go" || got.Completed {
		t.Errorf("GetTodo() = %+v, unexpected fields", got)
	}
}

func TestGetTodosByUserIDDecodesJSONSlice(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/todos" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/todos")
		}
		if got := r.URL.Query().Get("userId"); got != "7" {
			t.Errorf("userId query = %q, want 7", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept header = %q, want application/json", got)
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `[
			{"userId":7,"id":1,"title":"learn Go","completed":false},
			{"userId":7,"id":2,"title":"write a test","completed":true}
		]`)
	}))
	defer server.Close()

	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	got, err := api.GetTodosByUserID(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetTodosByUserID() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("GetTodosByUserID() returned %d todos, want 2", len(got))
	}
	if got[0].ID != 1 || got[0].Title != "learn Go" || got[0].Completed {
		t.Errorf("first todo = %+v, unexpected fields", got[0])
	}
	if got[1].ID != 2 || got[1].Title != "write a test" || !got[1].Completed {
		t.Errorf("second todo = %+v, unexpected fields", got[1])
	}
}

func TestGetTodosByUserIDRejectsZero(t *testing.T) {
	api, err := New("http://unused.example", nil)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = api.GetTodosByUserID(context.Background(), 0)
	if err == nil || !strings.Contains(err.Error(), "user ID must be greater than zero") {
		t.Fatalf("GetTodosByUserID() error = %v, want a positive-ID validation error", err)
	}
}

func TestGetTodoReportsHTTPStatusError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = api.GetTodo(context.Background(), 1)
	if err == nil || !strings.Contains(err.Error(), "404 Not Found") {
		t.Fatalf("GetTodo() error = %v, want an HTTP 404 error", err)
	}
}

func TestGetTodoReportsInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, "this is not JSON")
	}))
	defer server.Close()

	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = api.GetTodo(context.Background(), 1)
	if err == nil || !strings.Contains(err.Error(), "decode JSON response") {
		t.Fatalf("GetTodo() error = %v, want a JSON decoding error", err)
	}
}

func TestGetTodoHonorsContextCancellation(t *testing.T) {
	requestStarted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(requestStarted)
		<-r.Context().Done()
	}))
	defer server.Close()

	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	result := make(chan error, 1)
	go func() {
		_, err := api.GetTodo(ctx, 1)
		result <- err
	}()

	select {
	case <-requestStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("server did not receive the request")
	}

	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("GetTodo() error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("request did not stop after context cancellation")
	}
}

func TestNewRejectsEmptyBaseURL(t *testing.T) {
	_, err := New("   ", nil)
	if err == nil {
		t.Fatal("New() error = nil, want an error for an empty base URL")
	}
}
func TestGetTodosAppliesOptionalFilters(t *testing.T) {
	tests := []struct {
		name      string
		completed bool
		want      string
	}{
		{name: "completed true", completed: true, want: "true"},
		{name: "completed false", completed: false, want: "false"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("userId"); got != "7" {
					t.Errorf("userId = %q, want 7", got)
				}
				if got := r.URL.Query().Get("completed"); got != test.want {
					t.Errorf("completed = %q, want %q", got, test.want)
				}
				fmt.Fprintln(w, `[]`)
			}))
			defer server.Close()
			api, err := New(server.URL, server.Client())
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			completed := test.completed
			todos, err := api.GetTodos(context.Background(), TodoFilter{
				UserID:    7,
				Completed: &completed,
			})
			if err != nil {
				t.Fatalf("GetTodos() error = %v", err)
			}
			if len(todos) != 0 {
				t.Errorf("GetTodos() returned %d todos, want 0", len(todos))
			}
		})
	}
}
func TestGetTodosWithoutFiltersFetchesAll(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.RawQuery; got != "" {
			t.Errorf("query = %q, want no query", got)
		}
		fmt.Fprintln(w, `[]`)
	}))
	defer server.Close()
	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	todos, err := api.GetTodos(context.Background(), TodoFilter{})
	if err != nil {
		t.Fatalf("GetTodos() error = %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("GetTodos() returned %d todos, want 0", len(todos))
	}
}
func TestGetTodosSendsLimit(t *testing.T) {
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
		fmt.Fprintln(w, `[]`)
	}))
	defer server.Close()
	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	completed := false
	todos, err := api.GetTodos(context.Background(), TodoFilter{
		UserID:    7,
		Completed: &completed,
		Limit:     3,
	})
	if err != nil {
		t.Fatalf("GetTodos() error = %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("GetTodos() returned %d todos, want 0", len(todos))
	}
}
func TestGetTodosRejectsNegativeLimit(t *testing.T) {
	api, err := New("http://unused.example", nil)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	_, err = api.GetTodos(context.Background(), TodoFilter{Limit: -1})
	if err == nil || !strings.Contains(err.Error(), "limit cannot be negative") {
		t.Fatalf("GetTodos() error = %v, want a negative-limit validation error", err)
	}
}
func TestGetTodosSendsOffset(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("userId"); got != "7" {
			t.Errorf("userId = %q, want 7", got)
		}
		if got := r.URL.Query().Get("_limit"); got != "3" {
			t.Errorf("_limit = %q, want 3", got)
		}
		if got := r.URL.Query().Get("_start"); got != "5" {
			t.Errorf("_start = %q, want 5", got)
		}
		fmt.Fprintln(w, `[]`)
	}))
	defer server.Close()
	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	todos, err := api.GetTodos(context.Background(), TodoFilter{
		UserID: 7,
		Limit:  3,
		Offset: 5,
	})
	if err != nil {
		t.Fatalf("GetTodos() error = %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("GetTodos() returned %d todos, want 0", len(todos))
	}
}
func TestGetTodosRejectsNegativeOffset(t *testing.T) {
	api, err := New("http://unused.example", nil)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	_, err = api.GetTodos(context.Background(), TodoFilter{Offset: -1})
	if err == nil || !strings.Contains(err.Error(), "offset cannot be negative") {
		t.Fatalf("GetTodos() error = %v, want a negative-offset validation error", err)
	}
}
func TestNewRejectsInvalidBaseURL(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		wantErr string
	}{
		{name: "missing scheme", baseURL: "example.com", wantErr: "base URL scheme must be http or https"},
		{name: "missing host", baseURL: "https:///todos", wantErr: "base URL must include a host"},
		{name: "unsupported scheme", baseURL: "ftp://example.com", wantErr: "base URL scheme must be http or https"},
		{name: "query string", baseURL: "https://example.com?user=1", wantErr: "base URL cannot include a query or fragment"},
		{name: "fragment", baseURL: "https://example.com/#top", wantErr: "base URL cannot include a query or fragment"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := New(test.baseURL, nil)
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("New() error = %v, want error containing %q", err, test.wantErr)
			}
		})
	}
}
func TestGetTodoSendsUserAgent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != "go-api-client-practice/1.0" {
			t.Errorf("User-Agent = %q, want go-api-client-practice/1.0", got)
		}
		fmt.Fprintln(w, `{"userId":7,"id":1,"title":"check user agent","completed":false}`)
	}))
	defer server.Close()
	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if _, err := api.GetTodo(context.Background(), 1); err != nil {
		t.Fatalf("GetTodo() error = %v", err)
	}
}
func TestGetTodoRejectsOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, strings.Repeat(" ", maxResponseBodyBytes+1))
	}))
	defer server.Close()
	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	_, err = api.GetTodo(context.Background(), 1)
	want := fmt.Sprintf("exceeds %d-byte limit", maxResponseBodyBytes)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("GetTodo() error = %v, want error containing %q", err, want)
	}
}

func TestGetTodoReturnsTypedHTTPStatusError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()
	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	_, err = api.GetTodo(context.Background(), 1)
	var statusErr *HTTPStatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("GetTodo() error = %v, want *HTTPStatusError", err)
	}
	if statusErr.StatusCode != http.StatusNotFound ||
		statusErr.Method != http.MethodGet ||
		statusErr.Path != "/todos/1" {
		t.Errorf("HTTPStatusError = %+v, want GET /todos/1 with status 404", statusErr)
	}
}

func TestGetTodoReturnsTypedRequestError(t *testing.T) {
	sentinel := errors.New("dial failed")
	api, err := New("https://example.test", requestErrorTestDoer{err: sentinel})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	_, err = api.GetTodo(context.Background(), 1)
	var requestErr *RequestError
	if !errors.As(err, &requestErr) {
		t.Fatalf("GetTodo() error = %v, want *RequestError", err)
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("errors.Is(%v, sentinel) = false, want true", err)
	}
	if requestErr.Method != http.MethodGet || requestErr.Path != "/todos/1" {
		t.Errorf("RequestError = %+v, want GET /todos/1", requestErr)
	}
	if got, want := err.Error(), "send GET request to /todos/1: dial failed"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
}

type requestErrorTestDoer struct {
	err error
}

func (d requestErrorTestDoer) Do(_ *http.Request) (*http.Response, error) {
	return nil, d.err
}

func TestIsRetryableStatusCode(t *testing.T) {
	tests := []struct {
		name string
		code int
		want bool
	}{
		{name: "too many requests", code: http.StatusTooManyRequests, want: true},
		{name: "internal server error", code: http.StatusInternalServerError, want: true},
		{name: "bad gateway", code: http.StatusBadGateway, want: true},
		{name: "service unavailable", code: http.StatusServiceUnavailable, want: true},
		{name: "gateway timeout", code: http.StatusGatewayTimeout, want: true},
		{name: "not found", code: http.StatusNotFound, want: false},
		{name: "success", code: http.StatusOK, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isRetryableStatusCode(test.code); got != test.want {
				t.Errorf("isRetryableStatusCode(%d) = %t, want %t", test.code, got, test.want)
			}
		})
	}
}
func TestGetTodoRetriesTransientStatus(t *testing.T) {
	var mu sync.Mutex
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		attempts++
		currentAttempt := attempts
		mu.Unlock()
		if currentAttempt < maxRequestAttempts {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"userId":7,"id":1,"title":"recovered","completed":false}`)
	}))
	defer server.Close()
	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	todo, err := api.GetTodo(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetTodo() error = %v", err)
	}
	if todo.ID != 1 {
		t.Errorf("todo ID = %d, want 1", todo.ID)
	}
	mu.Lock()
	gotAttempts := attempts
	mu.Unlock()
	if gotAttempts != maxRequestAttempts {
		t.Errorf("request attempts = %d, want %d", gotAttempts, maxRequestAttempts)
	}
}
func TestGetTodoStopsAfterRetryLimit(t *testing.T) {
	var mu sync.Mutex
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		attempts++
		mu.Unlock()
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	api, err := New(server.URL, server.Client())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	_, err = api.GetTodo(context.Background(), 1)
	var statusErr *HTTPStatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("GetTodo() error = %v, want *HTTPStatusError", err)
	}
	if statusErr.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status code = %d, want %d", statusErr.StatusCode, http.StatusServiceUnavailable)
	}
	mu.Lock()
	gotAttempts := attempts
	mu.Unlock()
	if gotAttempts != maxRequestAttempts {
		t.Errorf("request attempts = %d, want %d", gotAttempts, maxRequestAttempts)
	}
}
