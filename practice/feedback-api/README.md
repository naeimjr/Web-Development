# Feedback API Practice

A small standard-library Go HTTP module that practices accepting and validating a JSON `POST` request. It does not store submitted feedback.

## Run the tests

From this folder:

```powershell
go test ./...
```

## Run the server

```powershell
go run .
```

The server listens on port `8081`.

Send feedback with PowerShell:

```powershell
Invoke-RestMethod -Method Post `
  -ContentType 'application/json' `
  -Body '{"name":"Ada","message":"Great demo"}' `
  'http://localhost:8081/api/feedback'
```

`POST /api/feedback` requires an `application/json` body with non-empty `name` and `message` fields. It trims surrounding whitespace, rejects unknown fields and extra JSON values, and responds with `201 Created` and a small receipt. Invalid input receives a JSON error response; other methods receive `405 Method Not Allowed` with `Allow: POST`.

All tests use `httptest`; no third-party packages or network access are required.
