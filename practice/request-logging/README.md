# Request Logging Middleware Practice

A small standard-library Go HTTP example that wraps a handler, records its response status and body byte count, then logs the request method, URL path, status, bytes, and elapsed time.

## Run the tests

From this folder:

```powershell
go test ./...
```

## Run the server

```powershell
go run .
```

The server listens on port `8082`. Try the route in PowerShell:

```powershell
Invoke-WebRequest 'http://localhost:8082/hello'
```

The request log is written to the terminal. The example uses only the Go standard library and `httptest`; it does not make external network requests.

This is an introductory middleware example for ordinary request/response handlers. A production wrapper should also preserve optional `http.ResponseWriter` interfaces needed by streaming or upgraded connections.
