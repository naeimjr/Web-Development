package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGreetingHandler(t *testing.T) {
	tests := []struct {
		name        string
		target      string
		method      string
		status      int
		wantMessage string
		wantError   string
		wantAllow   string
	}{
		{
			name:        "default greeting",
			target:      "/api/greeting",
			method:      http.MethodGet,
			status:      http.StatusOK,
			wantMessage: "Hello, world!",
		},
		{
			name:        "trimmed custom name",
			target:      "/api/greeting?name=%20Ada%20",
			method:      http.MethodGet,
			status:      http.StatusOK,
			wantMessage: "Hello, Ada!",
		},
		{
			name:      "unsupported method",
			target:    "/api/greeting",
			method:    http.MethodPost,
			status:    http.StatusMethodNotAllowed,
			wantError: "method not allowed",
			wantAllow: http.MethodGet,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.target, nil)
			rec := httptest.NewRecorder()

			newHandler().ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Fatalf("Content-Type = %q, want application/json; charset=utf-8", got)
			}
			if got := rec.Header().Get("Allow"); got != tt.wantAllow {
				t.Fatalf("Allow = %q, want %q", got, tt.wantAllow)
			}

			if tt.wantMessage != "" {
				var body greetingResponse
				if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
					t.Fatalf("decode greeting response: %v", err)
				}
				if body.Message != tt.wantMessage {
					t.Errorf("message = %q, want %q", body.Message, tt.wantMessage)
				}
			}

			if tt.wantError != "" {
				var body errorResponse
				if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
					t.Fatalf("decode error response: %v", err)
				}
				if body.Error != tt.wantError {
					t.Errorf("error = %q, want %q", body.Error, tt.wantError)
				}
			}
		})
	}
}

func TestUnknownPathReturnsNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	rec := httptest.NewRecorder()

	newHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
