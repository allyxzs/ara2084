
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
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":20840`) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}
func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "max_cooling_k") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}
func TestScenarioPost(t *testing.T) {
	body := `{"scenarios":[{"name":"x","method":"mcb","forcing_wm2":0.5,"years":10,"ghg":"low","governance":"treaty","monitoring":8}]}`
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/scenario", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"count":1`) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}
func TestScenarioBad(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/scenario", strings.NewReader(`{"scenarios":[]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code=%d", rec.Code)
	}
}
