package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGreetingHandler(t *testing.T) {
	tests := []struct {
		name         string
		target       string
		wantGreeting string
	}{
		{
			name:         "custom name",
			target:       "/greet?name=Ada",
			wantGreeting: "Hello, Ada!",
		},
		{
			name:         "blank name uses default",
			target:       "/greet?name=%20%20",
			wantGreeting: "Hello, world!",
		},
		{
			name:         "HTML is escaped",
			target:       "/greet?name=%3Cscript%3Ealert%281%29%3C%2Fscript%3E",
			wantGreeting: "Hello, &lt;script&gt;alert(1)&lt;/script&gt;!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.target, nil)
			rec := httptest.NewRecorder()

			newHandler().ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
				t.Fatalf("Content-Type = %q, want text/html; charset=utf-8", got)
			}
			if !strings.Contains(rec.Body.String(), tt.wantGreeting) {
				t.Errorf("body %q does not contain %q", rec.Body.String(), tt.wantGreeting)
			}
			if tt.name == "HTML is escaped" && strings.Contains(rec.Body.String(), "<script>") {
				t.Errorf("unescaped script tag in response: %q", rec.Body.String())
			}
		})
	}
}

func TestGreetingHandlerRejectsOtherMethods(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/greet", nil)
	rec := httptest.NewRecorder()

	newHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if got := rec.Header().Get("Allow"); got != http.MethodGet {
		t.Errorf("Allow = %q, want %q", got, http.MethodGet)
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
