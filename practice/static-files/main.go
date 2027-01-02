package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
)

//go:embed static/*
var embeddedStaticFiles embed.FS

func newHandler() http.Handler {
	staticFiles, err := fs.Sub(embeddedStaticFiles, "static")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(staticFiles))
}

func main() {
	const addr = ":8085"
	log.Printf("Embedded static site listening on %s", addr)
	if err := http.ListenAndServe(addr, newHandler()); err != nil {
		log.Fatal(err)
	}
}
