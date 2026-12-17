package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":10000`) {
		t.Fatal(rec.Body.String())
	}
}
func TestDemoAndAnalyze(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Foz Serena") {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	body := `{"readings":[{"reach":"X","level_m":4.5,"flow_m3s":10,"turbidity_ntu":5,"rain_mm":1,"previous_level_m":4}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"alert"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
}
