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
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1400"`) || !strings.Contains(rec.Body.String(), `"porta":14000`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndOrbita(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Weather GEO") || !strings.Contains(rec.Body.String(), `"regime":"HEO"`) {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	body := `{"satellites":[{"name":"CubeSat","altitude_km":510,"inclination_deg":97.4,"eccentricity":0.001}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/orbita", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"regime":"LEO"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/orbita", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/orbita", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET orbita should 405")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1400") {
		t.Fatal("page")
	}
}
