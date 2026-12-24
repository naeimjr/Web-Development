package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"example.com/learning/go-api-client/client"
)

const apiBaseURL = "https://jsonplaceholder.typicode.com"

func main() {
	httpClient := &http.Client{
		Timeout: 8 * time.Second,
	}

	api, err := client.New(apiBaseURL, httpClient)
	if err != nil {
		fmt.Println("create API client:", err)
		return
	}

	// The context stops the request if it takes longer than five seconds.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	todo, err := api.GetTodo(ctx, 1)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			fmt.Println("request timed out:", err)
			return
		}
		if errors.Is(err, context.Canceled) {
			fmt.Println("request was canceled:", err)
			return
		}

		fmt.Println("get todo:", err)
		return
	}

	fmt.Printf("TODO #%d\n", todo.ID)
	fmt.Printf("User ID: %d\n", todo.UserID)
	fmt.Printf("Title: %s\n", todo.Title)
	fmt.Printf("Completed: %t\n", todo.Completed)
}
