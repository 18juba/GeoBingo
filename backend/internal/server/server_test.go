package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthRoutesAreSeparated(t *testing.T) {
	httpServer := New("127.0.0.1:8080", Handlers{})

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "live", path: "/health/live", wantStatus: http.StatusOK},
		{name: "ready without dependencies", path: "/health/ready", wantStatus: http.StatusServiceUnavailable},
		{name: "legacy health removed", path: "/health", wantStatus: http.StatusNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()

			httpServer.Handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("esperava status %d, recebeu %d", test.wantStatus, response.Code)
			}
		})
	}
}
