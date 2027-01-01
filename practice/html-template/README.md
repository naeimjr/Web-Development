# HTML Template Practice

A small standard-library Go HTTP example that renders a greeting with `html/template`. It demonstrates query parameters, a default value, method handling, and automatic HTML escaping.

## Run the tests

From this folder:

```powershell
go test ./...
```

## Run the server

```powershell
go run .
```

The server listens on port `8083`.

- Open `http://localhost:8083/greet` for the default greeting.
- Open `http://localhost:8083/greet?name=Ada` for a personalized greeting.
- The `name` value is rendered through `html/template`, which escapes HTML markup.

The tests use `httptest`; no third-party packages or external network access are required.
