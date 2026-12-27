package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"example.com/learning/go-api-client/client"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

const apiBaseURL = "https://jsonplaceholder.typicode.com"

func main() {
	err := run(os.Args[1:], os.Stdout, os.Stderr)
	if err == nil || errors.Is(err, flag.ErrHelp) {
		return
	}
	fmt.Fprintf(os.Stderr, "api client: %v\n", err)
	os.Exit(1)
}
func run(args []string, stdout, stderr io.Writer) (runErr error) {
	flags := flag.NewFlagSet("api_client", flag.ContinueOnError)
	flags.SetOutput(stderr)
	userID := flags.Int("user-id", 1, "user ID whose todos to fetch")
	completedValue := flags.String("completed", "all", "filter todos: all, true, or false")
	outputFormat := flags.String("format", "text", "output format: text, table, json, ndjson, csv, or summary")
	sortBy := flags.String("sort-by", "none", "sort todos: none, id, title, or completed")
	titleContains := flags.String("title-contains", "", "case-insensitive substring to match in todo titles")
	titleExcludes := flags.String("title-excludes", "", "exclude titles containing this text, ignoring case")
	minID := flags.Int("min-id", 0, "minimum todo ID to include (0 disables)")
	maxID := flags.Int("max-id", 0, "maximum todo ID to include (0 disables)")
	sortOrder := flags.String("order", "asc", "sort order: asc or desc")
	limit := flags.Int("limit", 0, "maximum todos to fetch (0 means no limit)")
	offset := flags.Int("offset", 0, "number of todos to skip (0 starts at the beginning)")
	timeout := flags.Duration("timeout", 5*time.Second, "request timeout")
	baseURL := flags.String("base-url", apiBaseURL, "JSON API base URL")
	outputFile := flags.String("output-file", "", "write output to a file instead of stdout")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected positional argument: %q", flags.Arg(0))
	}
	if *userID < 1 {
		return fmt.Errorf("user ID must be greater than zero: %d", *userID)
	}
	if *timeout <= 0 {
		return fmt.Errorf("timeout must be greater than zero")
	}
	if *limit < 0 {
		return fmt.Errorf("limit cannot be negative: %d", *limit)
	}
	if *offset < 0 {
		return fmt.Errorf("offset cannot be negative: %d", *offset)
	}
	if *minID < 0 {
		return fmt.Errorf("min ID cannot be negative: %d", *minID)
	}
	if *maxID < 0 {
		return fmt.Errorf("max ID cannot be negative: %d", *maxID)
	}
	if *minID > 0 && *maxID > 0 && *minID > *maxID {
		return fmt.Errorf("min ID cannot exceed max ID: %d > %d", *minID, *maxID)
	}
	if *outputFormat != "text" && *outputFormat != "table" && *outputFormat != "json" && *outputFormat != "ndjson" && *outputFormat != "csv" && *outputFormat != "summary" {
		return fmt.Errorf("format must be text, table, json, ndjson, csv, or summary")
	}
	if *sortBy != "none" && *sortBy != "id" && *sortBy != "title" && *sortBy != "completed" {
		return fmt.Errorf("sort-by must be none, id, title, or completed")
	}
	if *sortOrder != "asc" && *sortOrder != "desc" {
		return fmt.Errorf("order must be asc or desc")
	}
	completed, err := parseCompletedFilter(*completedValue)
	if err != nil {
		return err
	}
	api, err := client.New(*baseURL, &http.Client{Timeout: 8 * time.Second})
	if err != nil {
		return fmt.Errorf("create API client: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	todos, err := api.GetTodos(ctx, client.TodoFilter{
		UserID:    *userID,
		Completed: completed,
		Limit:     *limit,
		Offset:    *offset,
	})
	if err != nil {
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			return fmt.Errorf("request timed out: %w", err)
		case errors.Is(err, context.Canceled):
			return fmt.Errorf("request was canceled: %w", err)
		default:
			return fmt.Errorf("get todos: %w", err)
		}
	}
	if *titleContains != "" {
		needle := strings.ToLower(*titleContains)
		filtered := make([]client.Todo, 0, len(todos))
		for _, todo := range todos {
			if strings.Contains(strings.ToLower(todo.Title), needle) {
				filtered = append(filtered, todo)
			}
		}
		todos = filtered
	}
	if *titleExcludes != "" {
		needle := strings.ToLower(*titleExcludes)
		filtered := make([]client.Todo, 0, len(todos))
		for _, todo := range todos {
			if !strings.Contains(strings.ToLower(todo.Title), needle) {
				filtered = append(filtered, todo)
			}
		}
		todos = filtered
	}
	if *minID > 0 || *maxID > 0 {
		filtered := make([]client.Todo, 0, len(todos))
		for _, todo := range todos {
			if *minID > 0 && todo.ID < *minID {
				continue
			}
			if *maxID > 0 && todo.ID > *maxID {
				continue
			}
			filtered = append(filtered, todo)
		}
		todos = filtered
	}
	switch *sortBy {
	case "completed":
		sort.SliceStable(todos, func(i, j int) bool {
			if *sortOrder == "desc" {
				return todos[i].Completed && !todos[j].Completed
			}
			return !todos[i].Completed && todos[j].Completed
		})
	case "id":
		sort.SliceStable(todos, func(i, j int) bool {
			if *sortOrder == "desc" {
				return todos[i].ID > todos[j].ID
			}
			return todos[i].ID < todos[j].ID
		})
	case "title":
		sort.SliceStable(todos, func(i, j int) bool {
			left := strings.ToLower(todos[i].Title)
			right := strings.ToLower(todos[j].Title)
			if *sortOrder == "desc" {
				return left > right
			}
			return left < right
		})
	}
	if *outputFile != "" {
		file, err := os.Create(*outputFile)
		if err != nil {
			return fmt.Errorf("create output file %q: %w", *outputFile, err)
		}
		defer func() {
			if closeErr := file.Close(); closeErr != nil && runErr == nil {
				runErr = fmt.Errorf("close output file %q: %w", *outputFile, closeErr)
			}
		}()
		stdout = file
	}
	if *outputFormat == "summary" {
		if err := writeTodosSummary(stdout, todos); err != nil {
			return err
		}
		return nil
	}
	if *outputFormat == "csv" {
		if err := writeTodosCSV(stdout, todos); err != nil {
			return err
		}
		return nil
	}
	if *outputFormat == "table" {
		if err := writeTodosTable(stdout, todos); err != nil {
			return err
		}
		return nil
	}
	if *outputFormat == "ndjson" {
		encoder := json.NewEncoder(stdout)
		for _, todo := range todos {
			if err := encoder.Encode(todo); err != nil {
				return fmt.Errorf("write NDJSON output: %w", err)
			}
		}
		return nil
	}
	if *outputFormat == "json" {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(todos); err != nil {
			return fmt.Errorf("write JSON output: %w", err)
		}
		return nil
	}
	if _, err := fmt.Fprintf(stdout, "Found %d todos for user %d\n", len(todos), *userID); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	for _, todo := range todos {
		if _, err := fmt.Fprintf(
			stdout,
			"- #%d: %s (completed: %t)\n",
			todo.ID,
			todo.Title,
			todo.Completed,
		); err != nil {
			return fmt.Errorf("write output: %w", err)
		}
	}
	return nil
}
func parseCompletedFilter(value string) (*bool, error) {
	switch value {
	case "all":
		return nil, nil
	case "true":
		completed := true
		return &completed, nil
	case "false":
		completed := false
		return &completed, nil
	default:
		return nil, fmt.Errorf("completed must be all, true, or false")
	}
}

func writeTodosCSV(stdout io.Writer, todos []client.Todo) error {
	writer := csv.NewWriter(stdout)
	if err := writer.Write([]string{"id", "userId", "title", "completed"}); err != nil {
		return fmt.Errorf("write CSV header: %w", err)
	}
	for _, todo := range todos {
		record := []string{
			strconv.Itoa(todo.ID),
			strconv.Itoa(todo.UserID),
			todo.Title,
			strconv.FormatBool(todo.Completed),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("write CSV todo: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("write CSV output: %w", err)
	}
	return nil
}

func writeTodosTable(stdout io.Writer, todos []client.Todo) error {
	writer := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(writer, "ID\tUSER ID\tCOMPLETED\tTITLE"); err != nil {
		return fmt.Errorf("write table header: %w", err)
	}
	replaceWhitespace := strings.NewReplacer("\t", " ", "\r", " ", "\n", " ")
	for _, todo := range todos {
		title := replaceWhitespace.Replace(todo.Title)
		if _, err := fmt.Fprintf(writer, "%d\t%d\t%t\t%s\n", todo.ID, todo.UserID, todo.Completed, title); err != nil {
			return fmt.Errorf("write table row: %w", err)
		}
	}
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("flush table output: %w", err)
	}
	return nil
}

func writeTodosSummary(stdout io.Writer, todos []client.Todo) error {
	completed := 0
	for _, todo := range todos {
		if todo.Completed {
			completed++
		}
	}
	pending := len(todos) - completed
	if _, err := fmt.Fprintf(
		stdout,
		"Total: %d\nCompleted: %d\nPending: %d\n",
		len(todos),
		completed,
		pending,
	); err != nil {
		return fmt.Errorf("write summary: %w", err)
	}
	return nil
}
