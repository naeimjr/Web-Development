package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestContactFormGet(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/contact", nil)
	rec := httptest.NewRecorder()

	newHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want text/html; charset=utf-8", got)
	}
	if !strings.Contains(rec.Body.String(), `<form method="post" action="/contact">`) {
		t.Errorf("response does not contain the contact form: %q", rec.Body.String())
	}
}

func TestContactFormAcceptsValidPost(t *testing.T) {
	values := url.Values{
		"name":    {"Ada"},
		"message": {"Hello from the form"},
	}
	req := httptest.NewRequest(http.MethodPost, "/contact", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	newHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "Thanks, Ada!") {
		t.Errorf("response does not contain the thank-you message: %q", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Your message was received for this demo. It was not stored.") {
		t.Errorf("response does not explain the demo behavior: %q", rec.Body.String())
	}
}

func TestContactFormRequiresNameAndMessage(t *testing.T) {
	values := url.Values{
		"name":    {"   "},
		"message": {""},
	}
	req := httptest.NewRequest(http.MethodPost, "/contact", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	newHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if !strings.Contains(rec.Body.String(), "Name and message are required.") {
		t.Errorf("response does not show the validation error: %q", rec.Body.String())
	}
}

func TestContactFormEscapesUserHTML(t *testing.T) {
	values := url.Values{
		"name":    {"<script>alert(1)</script>"},
		"message": {"Hello"},
	}
	req := httptest.NewRequest(http.MethodPost, "/contact", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	newHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if strings.Contains(rec.Body.String(), "<script>") {
		t.Errorf("response contains unescaped script markup: %q", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Errorf("response does not contain escaped user input: %q", rec.Body.String())
	}
}

func TestContactFormRejectsOtherMethods(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/contact", nil)
	rec := httptest.NewRecorder()

	newHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if got := rec.Header().Get("Allow"); got != "GET, POST" {
		t.Errorf("Allow = %q, want GET, POST", got)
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
