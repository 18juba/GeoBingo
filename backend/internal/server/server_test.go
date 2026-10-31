package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"GeoBingo/internal/observability"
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

func TestMetricsServerExposesPrometheusEndpoint(t *testing.T) {
	metrics := observability.NewMetrics("api")
	server := NewMetricsServer("127.0.0.1:9090", metrics)
	request := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	response := httptest.NewRecorder()
	server.Handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("esperava status 200, recebeu %d", response.Code)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("falha ao ler resposta: %v", err)
	}
	if !strings.Contains(string(body), "geobingo_http_in_flight_requests") {
		t.Fatalf("métrica HTTP não encontrada: %s", body)
	}
}
