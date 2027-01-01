package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
	wroteHeader  bool
}

func newStatusRecorder(w http.ResponseWriter) *statusRecorder {
	return &statusRecorder{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

func (r *statusRecorder) WriteHeader(code int) {
	if r.wroteHeader {
		return
	}

	r.statusCode = code
	r.wroteHeader = true
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(p []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}

	n, err := r.ResponseWriter.Write(p)
	r.bytesWritten += n
	return n, err
}

func requestLogging(logger *log.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := newStatusRecorder(w)

		next.ServeHTTP(recorder, r)

		logger.Printf("%s %s status=%d bytes=%d duration=%s",
			r.Method,
			r.URL.Path,
			recorder.statusCode,
			recorder.bytesWritten,
			time.Since(started),
		)
	})
}

func newHandler(logger *log.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		_, _ = w.Write([]byte("Hello from the request-logging practice!\n"))
	})

	return requestLogging(logger, mux)
}

func main() {
	const addr = ":8082"
	logger := log.New(os.Stdout, "http ", log.LstdFlags)
	logger.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, newHandler(logger)); err != nil {
		logger.Fatal(err)
	}
}
