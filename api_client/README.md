# Go HTTP and JSON practice
This folder is a standalone Go module for practicing Go packages, HTTP requests, JSON decoding, contexts, interfaces, and error handling.
The command-line client fetches todos from the public JSONPlaceholder test API. It supports filtering by user and completion status, limiting the number of results, and choosing text or JSON output. No API key is required.
## Run
Run these commands from this folder: `go test ./...`, `go vet ./...`, and `go run .`.
The tests use a local `httptest` server and do not call the public internet. Running the program against JSONPlaceholder requires an internet connection.
## CLI options
| Option | Default | Description |
| --- | --- | --- |
| `-user-id` | `1` | Fetch todos for this user ID. |
| `-completed` | `all` | Choose `all`, `true`, or `false`. |
| `-limit` | `0` | Maximum number of results. `0` means no limit. |
| `-format` | `text` | Choose `text` or `json` output. |
| `-sort-by` | `none` | Sort by `none`, `id`, or `title`. |
| `-order` | `asc` | Choose `asc` or `desc` when sorting. |
| `-timeout` | `5s` | Maximum time allowed for the request. |
| `-base-url` | `https://jsonplaceholder.typicode.com` | Base URL of the JSON API. |
A positive `-limit` is sent to JSONPlaceholder as the `_limit` query parameter.
## Examples
- Fetch all todos for the default user in text format: `go run .`
- Fetch up to three incomplete todos for user 7: `go run . -user-id 7 -completed false -limit 3`
- Print completed todos for user 7 as a JSON array: `go run . -user-id 7 -completed true -format json`
- Sort incomplete todos by title in descending order: `go run . -user-id 7 -completed false -limit 3 -sort-by title -order desc`
## Project structure
- `main.go` parses CLI options, applies the request timeout, and prints text or JSON output.
- `client/todo.go` defines `Todo`, the reusable HTTP client, and the `GetTodo`, `GetTodosByUserID`, and filtered `GetTodos` methods.
- `main_test.go` and `client/todo_test.go` test the CLI and client using local HTTP test servers.

## Pagination
The `-offset` option skips that many todos. A positive value is sent to JSONPlaceholder as `_start`; combine it with `-limit` to fetch a page of results.
Example: `go run . -user-id 7 -limit 3 -offset 3`
## Title filtering
`-title-contains TEXT` keeps todos whose titles contain the given text, ignoring letter case. The filter runs locally after the API returns the current page. Because `-limit` and `-offset` are applied by the API first, filtering may leave fewer than the requested `-limit` results.
Example: `go run . -user-id 7 -title-contains "AUT" -format json`
