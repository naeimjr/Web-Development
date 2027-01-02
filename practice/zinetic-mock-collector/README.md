# Zinetic Mock Collector Practice

A standalone Go practice module focused on Zinetic-style collection basics:

- Build a deterministic UTC window with a 15-minute lookback and a 5-minute ingestion lag.
- Follow synthetic paginated JSON responses and return only page/record counts.
- Stop on HTTP errors, repeated pagination links, oversized responses, or invalid JSON.

All HTTP tests use `httptest` with synthetic data. This module does not call Microsoft Graph, Zinetic services, or any external API, and it contains no real tenant data or credentials.

## Run tests

From this folder:

```powershell
go test ./...
```

## Run the demo

```powershell
go run .
```

The demo prints the calculated window in UTC. The paginated collector behavior is exercised only against the local mock test server.
