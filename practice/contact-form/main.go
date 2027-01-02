package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
)

type pageData struct {
	Name      string
	Message   string
	Error     string
	Submitted bool
}

const contactPageSource = `<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>Contact form practice</title>
</head>
<body>
	<main>
		{{if .Submitted}}
			<h1>Thanks, {{.Name}}!</h1>
			<p>Your message was received for this demo. It was not stored.</p>
		{{else}}
			<h1>Contact form</h1>
			{{if .Error}}<p role="alert">{{.Error}}</p>{{end}}
			<form method="post" action="/contact">
				<label>Name <input type="text" name="name" value="{{.Name}}" required></label>
				<label>Message <textarea name="message" required>{{.Message}}</textarea></label>
				<button type="submit">Send</button>
			</form>
		{{end}}
	</main>
</body>
</html>
`

var contactPage = template.Must(template.New("contact").Parse(contactPageSource))

func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/contact", contactHandler)
	return mux
}

func contactHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		renderPage(w, http.StatusOK, pageData{})
	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			renderPage(w, http.StatusBadRequest, pageData{Error: "Invalid form data."})
			return
		}

		data := pageData{
			Name:    strings.TrimSpace(r.FormValue("name")),
			Message: strings.TrimSpace(r.FormValue("message")),
		}
		if data.Name == "" || data.Message == "" {
			data.Error = "Name and message are required."
			renderPage(w, http.StatusBadRequest, data)
			return
		}

		data.Submitted = true
		renderPage(w, http.StatusOK, data)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func renderPage(w http.ResponseWriter, status int, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := contactPage.Execute(w, data); err != nil {
		log.Printf("render contact page: %v", err)
	}
}

func main() {
	const addr = ":8084"
	log.Printf("Contact form practice server listening on %s", addr)
	if err := http.ListenAndServe(addr, newHandler()); err != nil {
		log.Fatal(err)
	}
}
