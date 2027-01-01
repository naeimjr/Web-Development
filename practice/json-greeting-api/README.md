# JSON Greeting API Practice

A small standard-library Go HTTP practice module. It serves a JSON greeting and demonstrates query parameters, method handling, and handler tests with `httptest`.

## Run the tests

From this folder:

```powershell
go test ./...
```

## Run the server

```powershell
go run .
```

The server listens on port `8080`.

- `GET /api/greeting` returns `{"message":"Hello, world!"}`.
- `GET /api/greeting?name=Ada` returns `{"message":"Hello, Ada!"}`.
- Other HTTP methods return status `405 Method Not Allowed` with an `Allow: GET` header.

Try it in PowerShell while the server is running:

```powershell
Invoke-RestMethod 'http://localhost:8080/api/greeting?name=Ada'
```

The tests use `httptest`; they do not require network access or third-party packages.
