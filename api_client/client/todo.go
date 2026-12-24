package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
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

// New creates a client for baseURL. If httpClient is nil, http.DefaultClient is used.
func New(baseURL string, httpClient HTTPDoer) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("base URL cannot be empty")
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

	url := fmt.Sprintf("%s/todos/%d", c.baseURL, id)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Todo{}, fmt.Errorf("create GET request: %w", err)
	}
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return Todo{}, fmt.Errorf("send GET request: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return Todo{}, fmt.Errorf("GET %s returned unexpected status: %s", request.URL.Path, response.Status)
	}

	var todo Todo
	if err := json.NewDecoder(response.Body).Decode(&todo); err != nil {
		return Todo{}, fmt.Errorf("decode todo JSON: %w", err)
	}

	return todo, nil
}
