package observability

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMetricsExposeApplicationLabelsAndValues(t *testing.T) {
	metrics := NewMetrics("api")
	metrics.ObserveGuess("geography", "correct")
	metrics.ObserveGuess("custom-mode", "incorrect")
	metrics.ObserveJobAttempt("board_generation", "geography", "cron")
	metrics.ObserveJobResult(JobEvent{
		Job:       "board_generation",
		GameMode:  "geography",
		Trigger:   "cron",
		Result:    "success",
		Duration:  time.Second,
		Attempts:  1,
		BoardDate: time.Date(2026, time.September, 19, 0, 0, 0, 0, time.UTC),
	})

	request := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	response := httptest.NewRecorder()
	metrics.Handler().ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("esperava status 200, recebeu %d", response.Code)
	}
	for _, expected := range []string{
		"geobingo_guesses_total",
		"game_mode=",
		"geobingo_board_generation_total",
		"service=",
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("métrica %q não encontrada em:\n%s", expected, body)
		}
	}
}

func TestHTTPMiddlewareAddsRequestIDAndRecordsRoute(t *testing.T) {
	metrics := NewMetrics("api")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /themes/{theme}/daily/today", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "bad request", http.StatusBadRequest)
	})
	handler := HTTPMiddleware(metrics, logger)(mux)

	request := httptest.NewRequest(http.MethodGet, "/themes/geography/daily/today", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	requestID := response.Header().Get("X-Request-ID")
	if !ValidRequestID(requestID) {
		t.Fatalf("request id inválido: %q", requestID)
	}
	metricsResponse := httptest.NewRecorder()
	metrics.Handler().ServeHTTP(metricsResponse, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := metricsResponse.Body.String()
	if !strings.Contains(body, "route=") {
		t.Fatalf("rota não encontrada nas métricas:\n%s", body)
	}
	if !strings.Contains(body, "status=") {
		t.Fatalf("status não encontrado nas métricas:\n%s", body)
	}
}

func TestValidRequestIDRejectsUnsafeValues(t *testing.T) {
	for _, value := range []string{"", "has spaces", strings.Repeat("a", 65), "id/with/slash"} {
		if ValidRequestID(value) {
			t.Fatalf("request id deveria ser rejeitado: %q", value)
		}
	}
	if !ValidRequestID("request-123_ok") {
		t.Fatal("request id válido foi rejeitado")
	}
}
