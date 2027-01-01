package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFeedbackHandler(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		contentType string
		body        string
		status      int
		wantName    string
		wantError   string
		wantAllow   string
	}{
		{
			name:        "accepts and trims feedback",
			method:      http.MethodPost,
			contentType: "application/json; charset=utf-8",
			body:        `{"name":" Ada ","message":" Hello there "}`,
			status:      http.StatusCreated,
			wantName:    "Ada",
		},
		{
			name:        "requires name",
			method:      http.MethodPost,
			contentType: "application/json",
			body:        `{"name":"  ","message":"A note"}`,
			status:      http.StatusBadRequest,
			wantError:   "name is required",
		},
		{
			name:        "requires message",
			method:      http.MethodPost,
			contentType: "application/json",
			body:        `{"name":"Ada","message":"  "}`,
			status:      http.StatusBadRequest,
			wantError:   "message is required",
		},
		{
			name:        "rejects malformed JSON",
			method:      http.MethodPost,
			contentType: "application/json",
			body:        `{"name":`,
			status:      http.StatusBadRequest,
			wantError:   "invalid JSON body",
		},
		{
			name:        "rejects unknown fields",
			method:      http.MethodPost,
			contentType: "application/json",
			body:        `{"name":"Ada","message":"A note","extra":true}`,
			status:      http.StatusBadRequest,
			wantError:   "invalid JSON body",
		},
		{
			name:        "rejects a second JSON value",
			method:      http.MethodPost,
			contentType: "application/json",
			body:        `{"name":"Ada","message":"A note"} {"name":"Sam","message":"Another note"}`,
			status:      http.StatusBadRequest,
			wantError:   "request must contain one JSON object",
		},
		{
			name:        "requires JSON content type",
			method:      http.MethodPost,
			contentType: "text/plain",
			body:        `{"name":"Ada","message":"A note"}`,
			status:      http.StatusUnsupportedMediaType,
			wantError:   "content type must be application/json",
		},
		{
			name:      "rejects unsupported method",
			method:    http.MethodGet,
			status:    http.StatusMethodNotAllowed,
			wantError: "method not allowed",
			wantAllow: http.MethodPost,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/api/feedback", strings.NewReader(tt.body))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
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

			if tt.wantName != "" {
				var body feedbackReceipt
				if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
					t.Fatalf("decode receipt: %v", err)
				}
				if body.Status != "received" {
					t.Errorf("status field = %q, want received", body.Status)
				}
				if body.Name != tt.wantName {
					t.Errorf("name = %q, want %q", body.Name, tt.wantName)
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
	req := httptest.NewRequest(http.MethodPost, "/missing", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()

	newHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
