package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORSPreflightAllowsAuthorizationHeader(t *testing.T) {
	const origin = "http://localhost:5173"
	handler := withCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	request := httptest.NewRequest(http.MethodOptions, "/dashboard", nil)
	request.Header.Set("Origin", origin)
	request.Header.Set("Access-Control-Request-Method", http.MethodGet)
	request.Header.Set("Access-Control-Request-Headers", "authorization")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	allowedOrigin := response.Header().Get("Access-Control-Allow-Origin")
	allowedHeaders := strings.ToLower(response.Header().Get("Access-Control-Allow-Headers"))
	if allowedOrigin == "" || !strings.Contains(allowedHeaders, "authorization") {
		t.Fatalf("preflight rejected Authorization: status %d, allow-origin %q, allow-headers %q", response.Code, allowedOrigin, allowedHeaders)
	}
}
