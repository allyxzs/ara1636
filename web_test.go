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
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ara1636"`) { t.Fatalf("health %d %s", rec.Code, rec.Body) }
}
func TestDemoAndPost(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 { t.Fatalf("demo %d", rec.Code) }
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analyze", strings.NewReader(`{"magnitude": 6.2, "depth_km": 35, "distance_km": 120, "silica_pct": 62}`))
	handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "shaking_index") { t.Fatalf("post %d %s", rec.Code, rec.Body) }
}
func TestIndexTrilingual(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "I18N") { t.Fatalf("index %d", rec.Code) }
}
