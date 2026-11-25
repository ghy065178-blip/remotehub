package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	newHandler("phase0-dev").ServeHTTP(response, request)

	if response.Code != http.StatusOK || response.Body.String() != "ok\n" {
		t.Fatalf("unexpected health response: %d %q", response.Code, response.Body.String())
	}
}

func TestVersionEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/version", nil)
	response := httptest.NewRecorder()

	newHandler("phase0-dev").ServeHTTP(response, request)

	if response.Code != http.StatusOK || response.Body.String() != "phase0-dev\n" {
		t.Fatalf("unexpected version response: %d %q", response.Code, response.Body.String())
	}
}

func TestUnknownEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/sessions", nil)
	response := httptest.NewRecorder()

	newHandler("phase0-dev").ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("unexpected status: %d", response.Code)
	}
}

