package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
)

const greetingPageSource = `<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>Greeting</title>
</head>
<body>
	<main>
		<h1>Hello, {{.}}!</h1>
		<p>Try adding a <code>?name=...</code> query parameter.</p>
	</main>
</body>
</html>
`

var greetingPage = template.Must(template.New("greeting").Parse(greetingPageSource))

func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/greet", greetingHandler)
	return mux
}

func greetingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		name = "world"
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := greetingPage.Execute(w, name); err != nil {
		log.Printf("render greeting page: %v", err)
	}
}

func main() {
	const addr = ":8083"
	log.Printf("HTML template practice server listening on %s", addr)
	if err := http.ListenAndServe(addr, newHandler()); err != nil {
		log.Fatal(err)
	}
}
