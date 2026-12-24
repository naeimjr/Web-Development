# Go HTTP and JSON practice

This is a small, separate Go module I can use to practice packages, modules, structs, methods, interfaces, context cancellation, HTTP requests, JSON decoding, and error handling.

The program requests `/todos?userId=1` from the public JSONPlaceholder test API and decodes the JSON array into a slice of `Todo` values. It does not need an API key.

## Run it

Open PowerShell in this folder and run:

```powershell
go test ./...
go run .
```

The tests use Go's local `httptest` server, so they do not call the public internet. The actual program does need an internet connection.

## What to look for

- `go.mod` declares this folder as its own module.
- `client/todo.go` is a reusable Go package with `Todo`, an interface, and the `GetTodo` and `GetTodosByUserID` methods.
- `GetTodosByUserID` uses a query parameter and returns a slice (`[]Todo`).
- `context.WithTimeout` in `main.go` puts a time limit on the request.
- `http.NewRequestWithContext` sends the request with that context.
- `json.NewDecoder` decodes the JSON response into Go values.
- Errors are returned with context, and the tests cover HTTP errors, invalid JSON, and cancellation.
