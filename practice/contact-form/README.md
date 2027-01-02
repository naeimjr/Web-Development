# Contact Form Practice

A small standard-library Go HTTP example that renders a server-side HTML form, parses URL-encoded form data, validates required fields, and safely renders user input with `html/template`.

This is a learning demo only: submitted messages are not saved or sent anywhere.

## Run the tests

From this folder:

```powershell
go test ./...
```

## Run the server

```powershell
go run .
```

The server listens on port `8084`. Open `http://localhost:8084/contact`, enter a name and message, and submit the form.

The tests use `httptest`; no third-party packages or external network access are required.
