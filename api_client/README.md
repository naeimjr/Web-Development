# Go HTTP and JSON practice
This folder is a standalone Go module for practicing Go packages, HTTP requests, JSON decoding, contexts, interfaces, and error handling.
The CLI fetches todos from the public JSONPlaceholder test API. It supports filtering, pagination, sorting, and text, table, JSON, NDJSON, CSV, or summary output. No API key is required.
## Run
Run these commands from this folder: `go test ./...`, `go vet ./...`, and `go run .`.
The tests use a local `httptest` server and do not call the public internet. Running the program against JSONPlaceholder requires an internet connection.
## CLI options
| Option | Default | Description |
| --- | --- | --- |
| `-user-id` | `1` | Fetch todos for this user ID. |
| `-completed` | `all` | Choose `all`, `true`, or `false`. |
| `-limit` | `0` | Maximum number of results. `0` means no limit. |
| `-offset` | `0` | Number of todos to skip; `0` starts at the beginning. |
| `-title-contains` | empty | Keep titles containing this text, ignoring case. |
| `-title-excludes` | empty | Exclude titles containing this text, ignoring case. |
| `-min-id` | `0` | Include IDs greater than or equal to this value; `0` disables the lower bound. |
| `-max-id` | `0` | Include IDs less than or equal to this value; `0` disables the upper bound. |
| `-format` | `text` | Choose `text`, `table`, `json`, `ndjson`, `csv`, or `summary`. |
| `-sort-by` | `none` | Sort by `none`, `id`, `title`, or `completed`. |
| `-order` | `asc` | Choose `asc` or `desc` when sorting. |
| `-timeout` | `5s` | Maximum time allowed for the request. |
| `-base-url` | `https://jsonplaceholder.typicode.com` | Base URL of the JSON API. |
| `-output-file` | empty | Write formatted output to this path instead of stdout; an existing file is replaced. |
A positive `-limit` is sent as `_limit`; a positive `-offset` is sent as `_start`. Title and ID range filters run locally after the API returns the requested page, so filtering may leave fewer than the requested `-limit` results.
## Examples
- Fetch all todos for the default user: `go run .`
- Fetch up to three incomplete todos for user 7: `go run . -user-id 7 -completed false -limit 3`
- Fetch three todos after skipping the first three: `go run . -user-id 7 -limit 3 -offset 3`
- Search titles case-insensitively: `go run . -user-id 7 -title-contains "AUT"`
- Exclude titles case-insensitively: `go run . -user-id 7 -title-excludes "aut"`
- Keep todos with IDs from 120 through 125: `go run . -user-id 7 -min-id 120 -max-id 125`
- Print todos as JSON: `go run . -user-id 7 -completed true -format json`
- Export todos as CSV: `go run . -user-id 7 -limit 3 -format csv`
- Save CSV output to a file: `go run . -user-id 7 -limit 3 -format csv -output-file todos.csv`
- Export todos as newline-delimited JSON: `go run . -user-id 7 -limit 3 -format ndjson`
- View todos in aligned columns: `go run . -user-id 7 -limit 3 -format table`
- Sort incomplete todos by title descending: `go run . -user-id 7 -completed false -limit 3 -sort-by title -order desc`
- Show completed todos first: `go run . -user-id 7 -sort-by completed -order desc`
CSV output starts with the columns `id`, `userId`, `title`, and `completed`. Titles containing commas are quoted correctly.
NDJSON output writes one todo object per line, without a surrounding array.
Table output uses aligned columns and replaces tabs or line breaks in titles with spaces.
## Retry behavior
The client retries HTTP statuses `429`, `500`, `502`, `503`, and `504` up to three total attempts, waiting `100ms` between attempts. The wait respects request-context cancellation; other non-success responses are returned as `HTTPStatusError`.

## Project structure
- `main.go` parses CLI options, applies filtering and sorting, and writes text, table, JSON, NDJSON, CSV, or summary output to stdout or `-output-file`.
- `client/todo.go` defines `Todo`, the reusable HTTP client, and the `GetTodo`, `GetTodosByUserID`, and filtered `GetTodos` methods. It exposes typed `HTTPStatusError` and `RequestError` values; `RequestError` unwraps the underlying request error.
- `main_test.go` and `client/todo_test.go` test the CLI and client using local HTTP test servers.

## Summary output

`-format summary` reports total, completed, and pending counts for the current results after filtering and pagination.

Example: `go run . -user-id 7 -limit 3 -format summary`








