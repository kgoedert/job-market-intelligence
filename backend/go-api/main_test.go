package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	getHealthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}

	body, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	expected := `{"status":"ok", "application":"job-market-intelligence"}`
	if string(body) != expected {
		t.Errorf("expected body %q, got %q", expected, string(body))
	}

}
