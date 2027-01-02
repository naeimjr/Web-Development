# Embedded Static Files Practice

A small standard-library Go server that serves an HTML page and CSS from an embedded filesystem using `embed.FS` and `http.FileServer`.

## Run the tests

From this folder:

```powershell
go test ./...
```

## Run the server

```powershell
go run .
```

The server listens on port `8085`. Open `http://localhost:8085/` in a browser; the page loads its stylesheet from `/site.css`.

The assets are embedded at build time, so the server does not depend on the process working directory or external network resources. Tests use `httptest` and do not require internet access.
