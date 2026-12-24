# Go HTTP and JSON practice

This is a small, separate Go module I can use to practice packages, modules, structs, methods, interfaces, context cancellation, HTTP requests, JSON decoding, and error handling.

The program makes a read-only request to the public JSONPlaceholder test API at `/todos/1`, then decodes the JSON response into a `Todo` struct. It does not need an API key.

## Run it

Open PowerShell in this folder and run:

```powershell
go test ./...
go run .
```

The tests use Go's local `httptest` server, so they do not call the public internet. The actual program does need an internet connection.

## What to look for

- `go.mod` declares this folder as its own module.
- `client/todo.go` is a reusable Go package with a `Todo` struct, an interface, and a `GetTodo` method.
- `context.WithTimeout` in `main.go` puts a time limit on the request.
- `http.NewRequestWithContext` sends the request with that context.
- `json.NewDecoder` reads the JSON response into the struct.
- Errors are wrapped with context, and the tests cover HTTP errors, invalid JSON, and cancellation.
