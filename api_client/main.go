package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"example.com/learning/go-api-client/client"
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

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("api_client", flag.ContinueOnError)
	flags.SetOutput(stderr)

	userID := flags.Int("user-id", 1, "user ID whose todos to fetch")
	timeout := flags.Duration("timeout", 5*time.Second, "request timeout")
	baseURL := flags.String("base-url", apiBaseURL, "JSON API base URL")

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

	api, err := client.New(*baseURL, &http.Client{Timeout: 8 * time.Second})
	if err != nil {
		return fmt.Errorf("create API client: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	todos, err := api.GetTodosByUserID(ctx, *userID)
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
