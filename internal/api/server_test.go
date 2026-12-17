package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	response := httptest.NewRecorder()
	NewHandler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.Code)
	}
}

func TestSearchEndpoint(t *testing.T) {
	body := `{"width":3,"height":3,"start":{"x":0,"y":0},"goal":{"x":2,"y":2},"obstacles":[],"algorithm":"bfs"}`
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/search/run", strings.NewReader(body))
	NewHandler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"successful":true`) {
		t.Fatalf("expected successful search result, got %s", response.Body.String())
	}
}

func TestVacuumEndpointRejectsUnknownAgent(t *testing.T) {
	body := `{"dirt":{"A":true},"connections":{},"start_room":"A","agent":"unknown"}`
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/vacuum/run", strings.NewReader(body))
	NewHandler().ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
}

func TestDashboardLoads(t *testing.T) {
	response := httptest.NewRecorder()
	NewHandler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("expected dashboard status 200, got %d", response.Code)
	}
	if !strings.Contains(response.Body.String(), "Intelligent Agent Simulation System") {
		t.Fatal("dashboard content was not served")
	}
}
