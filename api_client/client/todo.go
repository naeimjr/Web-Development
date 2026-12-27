package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const maxResponseBodyBytes = 4 << 20

const (
	maxRequestAttempts = 3
	requestRetryDelay  = 100 * time.Millisecond
)

// Todo is one task returned by the JSONPlaceholder test API.
type Todo struct {
	UserID    int    `json:"userId"`
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// HTTPDoer is implemented by http.Client. Using an interface makes the
// client easy to test with a local httptest server.
type HTTPDoer interface {
	Do(*http.Request) (*http.Response, error)
}

// Client sends requests to a JSON API.
type Client struct {
	baseURL    string
	httpClient HTTPDoer
}

// HTTPStatusError contains details about a non-success HTTP response.
type HTTPStatusError struct {
	Method     string
	Path       string
	StatusCode int
	Status     string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("%s %s returned unexpected status: %s", e.Method, e.Path, e.Status)
}

// RequestError contains details about a request that could not be sent.
type RequestError struct {
	Method string
	Path   string
	Err    error
}

func (e *RequestError) Error() string {
	return fmt.Sprintf("send %s request to %s: %v", e.Method, e.Path, e.Err)
}
func (e *RequestError) Unwrap() error {
	return e.Err
}

// New creates a client for baseURL. If httpClient is nil, http.DefaultClient is used.
func New(baseURL string, httpClient HTTPDoer) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("base URL cannot be empty")
	}
	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}
	if !strings.EqualFold(parsedURL.Scheme, "http") &&
		!strings.EqualFold(parsedURL.Scheme, "https") {
		return nil, fmt.Errorf("base URL scheme must be http or https")
	}
	if parsedURL.Host == "" {
		return nil, fmt.Errorf("base URL must include a host")
	}
	if parsedURL.RawQuery != "" || parsedURL.ForceQuery || parsedURL.Fragment != "" {
		return nil, fmt.Errorf("base URL cannot include a query or fragment")
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{
		baseURL:    baseURL,
		httpClient: httpClient,
	}, nil
}

// GetTodo requests one todo and decodes the JSON response into a Todo value.
func (c *Client) GetTodo(ctx context.Context, id int) (Todo, error) {
	if id < 1 {
		return Todo{}, fmt.Errorf("todo ID must be greater than zero: %d", id)
	}

	var todo Todo
	path := fmt.Sprintf("/todos/%d", id)
	if err := c.getJSON(ctx, path, &todo); err != nil {
		return Todo{}, err
	}

	return todo, nil
}

// GetTodosByUserID requests all todos for one user and decodes the JSON array.
func (c *Client) GetTodosByUserID(ctx context.Context, userID int) ([]Todo, error) {
	if userID < 1 {
		return nil, fmt.Errorf("user ID must be greater than zero: %d", userID)
	}

	query := url.Values{}
	query.Set("userId", strconv.Itoa(userID))
	path := "/todos?" + query.Encode()

	var todos []Todo
	if err := c.getJSON(ctx, path, &todos); err != nil {
		return nil, err
	}

	return todos, nil
}

// isRetryableStatusCode reports whether a response status may succeed on retry.
func isRetryableStatusCode(statusCode int) bool {
	switch statusCode {
	case http.StatusTooManyRequests,
		http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}
func waitForRetry(ctx context.Context) error {
	timer := time.NewTimer(requestRetryDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// getJSON sends a GET request and decodes a successful JSON response into dst.
func (c *Client) getJSON(ctx context.Context, path string, dst any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("create GET request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "go-api-client-practice/1.0")

	var response *http.Response
	for attempt := 1; attempt <= maxRequestAttempts; attempt++ {
		response, err = c.httpClient.Do(request.Clone(ctx))
		if err != nil {
			return &RequestError{Method: request.Method, Path: path, Err: err}
		}
		if isRetryableStatusCode(response.StatusCode) && attempt < maxRequestAttempts {
			_ = response.Body.Close()
			if err := waitForRetry(ctx); err != nil {
				return &RequestError{Method: request.Method, Path: path, Err: err}
			}
			continue
		}
		break
	}
	if response == nil {
		return fmt.Errorf("request attempts exhausted for %s %s", request.Method, path)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return &HTTPStatusError{Method: http.MethodGet, Path: path, StatusCode: response.StatusCode, Status: response.Status}
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBodyBytes+1))
	if err != nil {
		return fmt.Errorf("read JSON response from %s: %w", path, err)
	}
	if len(body) > maxResponseBodyBytes {
		return fmt.Errorf("JSON response from %s exceeds %d-byte limit", path, maxResponseBodyBytes)
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return fmt.Errorf("decode JSON response from %s: %w", path, err)
	}

	return nil
}

// TodoFilter selects which todos GetTodos returns.
// UserID 0, Completed nil, and Limit 0 add no filter; Offset 0 starts at the first todo.
type TodoFilter struct {
	UserID    int
	Completed *bool
	Limit     int
	Offset    int
}

// GetTodos returns todos matching the supplied filters.
func (c *Client) GetTodos(ctx context.Context, filter TodoFilter) ([]Todo, error) {
	if filter.UserID < 0 {
		return nil, fmt.Errorf("user ID cannot be negative: %d", filter.UserID)
	}
	if filter.Limit < 0 {
		return nil, fmt.Errorf("limit cannot be negative: %d", filter.Limit)
	}
	if filter.Offset < 0 {
		return nil, fmt.Errorf("offset cannot be negative: %d", filter.Offset)
	}
	query := url.Values{}
	if filter.UserID > 0 {
		query.Set("userId", strconv.Itoa(filter.UserID))
	}
	if filter.Completed != nil {
		query.Set("completed", strconv.FormatBool(*filter.Completed))
	}
	if filter.Limit > 0 {
		query.Set("_limit", strconv.Itoa(filter.Limit))
	}
	if filter.Offset > 0 {
		query.Set("_start", strconv.Itoa(filter.Offset))
	}
	path := "/todos"
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var todos []Todo
	if err := c.getJSON(ctx, path, &todos); err != nil {
		return nil, err
	}
	return todos, nil
}
