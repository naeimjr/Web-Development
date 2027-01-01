package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestLoggingRecordsStatusAndBytes(t *testing.T) {
	var logs bytes.Buffer
	logger := log.New(&logs, "", 0)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Practice", "kept")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, "saved")
	})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/submit", strings.NewReader("input"))
	requestLogging(logger, next).ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	if got := recorder.Header().Get("X-Practice"); got != "kept" {
		t.Errorf("X-Practice = %q, want kept", got)
	}
	if got := recorder.Body.String(); got != "saved" {
		t.Errorf("body = %q, want saved", got)
	}
	for _, want := range []string{"POST /submit", "status=201", "bytes=5", "duration="} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log %q does not contain %q", logs.String(), want)
		}
	}
}

func TestRequestLoggingDefaultsToOKForImplicitWrite(t *testing.T) {
	var logs bytes.Buffer
	logger := log.New(&logs, "", 0)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok")
	})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/hello", nil)
	requestLogging(logger, next).ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	for _, want := range []string{"status=200", "bytes=2"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log %q does not contain %q", logs.String(), want)
		}
	}
}

func TestStatusRecorderKeepsFirstStatus(t *testing.T) {
	var logs bytes.Buffer
	logger := log.New(&logs, "", 0)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, "ok")
	})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/double-status", nil)
	requestLogging(logger, next).ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	if !strings.Contains(logs.String(), "status=201") {
		t.Errorf("log %q does not contain the first status", logs.String())
	}
}

func TestRequestLoggingDefaultsToOKForEmptyResponse(t *testing.T) {
	var logs bytes.Buffer
	logger := log.New(&logs, "", 0)
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/empty", nil)
	requestLogging(logger, next).ServeHTTP(recorder, req)

	if !strings.Contains(logs.String(), "status=200 bytes=0") {
		t.Errorf("log = %q, want default status and zero bytes", logs.String())
	}
}

func TestNewHandlerLogsRequest(t *testing.T) {
	var logs bytes.Buffer
	logger := log.New(&logs, "", 0)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/hello", nil)

	newHandler(logger).ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !strings.Contains(recorder.Body.String(), "Hello from the request-logging practice!") {
		t.Errorf("unexpected response body: %q", recorder.Body.String())
	}
	if !strings.Contains(logs.String(), "GET /hello status=200") {
		t.Errorf("log = %q, want GET /hello with status 200", logs.String())
	}
}
