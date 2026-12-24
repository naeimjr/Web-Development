# Web Development

This is my personal learning repo. I’m using it to practice web development, mostly with Go. It has small examples and exercises rather than one finished application.

I’ve started putting the examples into separate folders to keep things easier to find. So far, I’ve been practicing things like structs, methods, interfaces, slices, maps, and error handling. There’s also a small HTTP server using Go’s `net/http` package.

## Repository layout

| Path | What’s inside |
|---|---|
| `api_client/` | A standalone Go module that requests todos from JSONPlaceholder, decodes a JSON array, and uses context timeouts. |
| `inter/` | A small interface example. |
| `str/` | A simple `net/http` server with `/hello` and `/about` routes. |
| `main/` | Earlier slice, map, method, interface, and error-handling examples. This currently imports a `lesson0` package that is not included, so it needs cleanup before it can run. |
| `Learn/`, `Poin/`, `naeim/`, `new/`, `practice/` | Older Go practice snippets that I’m gradually organizing. |
| `.github/workflows/` | GitHub Actions checks for the `api_client` module. |

## Try the HTTP example

If you have Go installed, run this from the repository root:

```powershell
go run .\str\str.go
```

Then open these URLs in your browser:

- `http://localhost:3000/hello`
- `http://localhost:3000/about`

Press `Ctrl+C` in the terminal to stop the server.

## Go HTTP and JSON practice

The `api_client/` folder is a separate Go module. It requests a list of todos from the JSONPlaceholder test API and decodes the response into Go structs.

From the repository root in PowerShell, run:

```powershell
cd .\api_client
go test ./...
go run .
```

The tests use a local test server and do not need internet access. Running the sample program does.

## A note about the examples

This repo is still a work in progress. The examples are for learning, and some may need extra files or setup before they run. I’ll keep adding to it and organizing things as I learn more.
