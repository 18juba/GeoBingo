package observability

import (
	"bytes"
	"context"
	"encoding/json"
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

func TestHTTPMiddlewareNormalizesArbitraryMethodsAndRecoversPanics(t *testing.T) {
	metrics := NewMetrics("api")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	handler := HTTPMiddleware(metrics, logger)(mux)

	weirdReq := httptest.NewRequest("ARBITRARYMETHOD", "/missing", nil)
	weirdRes := httptest.NewRecorder()
	handler.ServeHTTP(weirdRes, weirdReq)

	panicReq := httptest.NewRequest(http.MethodGet, "/panic", nil)
	panicRes := httptest.NewRecorder()
	handler.ServeHTTP(panicRes, panicReq)
	if panicRes.Code != http.StatusInternalServerError {
		t.Fatalf("esperava 500 após pânico, recebeu %d", panicRes.Code)
	}
	if !strings.Contains(panicRes.Body.String(), "erro interno") {
		t.Fatalf("corpo JSON 500 inesperado: %s", panicRes.Body.String())
	}

	metricsRes := httptest.NewRecorder()
	metrics.Handler().ServeHTTP(metricsRes, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := metricsRes.Body.String()
	if strings.Contains(body, "ARBITRARYMETHOD") {
		t.Fatalf("método arbitrário vazou para rótulos Prometheus:\n%s", body)
	}
	if !strings.Contains(body, `method="OTHER"`) {
		t.Fatalf("método desconhecido deveria ser normalizado como OTHER:\n%s", body)
	}
	if !strings.Contains(body, `status="500"`) {
		t.Fatalf("pânico recuperado deveria contabilizar status 500:\n%s", body)
	}
}

func TestRequestIDHandlerAutomaticallyAttachesContextRequestID(t *testing.T) {
	var buf bytes.Buffer
	base := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})
	logger := slog.New(requestIDHandler{Handler: base}).With(slog.String("service", "api"))

	ctx := WithRequestID(context.Background(), "req-abc-123")
	logger.InfoContext(ctx, "evento teste")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("log JSON inválido: %v (%s)", err, buf.String())
	}
	if entry["request_id"] != "req-abc-123" {
		t.Fatalf("esperava request_id='req-abc-123', recebeu %v", entry["request_id"])
	}

	buf.Reset()
	logger.InfoContext(ctx, "evento com override", "request_id", "explicit-id")
	if strings.Count(buf.String(), `"request_id"`) != 1 {
		t.Fatalf("request_id duplicado no log: %s", buf.String())
	}
}

func TestMetricsExposeGoRuntimeAndNormalizeModes(t *testing.T) {
	metrics := NewMetrics("api")
	metrics.ObserveGuess("history", "correct")
	metrics.ObserveGuess("football_brasileirao", "correct")
	metrics.ObserveValidation("football_conmebol", "win")

	rec := httptest.NewRecorder()
	metrics.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()
	for _, expected := range []string{
		"go_goroutines",
		`geobingo_guesses_total{game_mode="other",result="correct",service="api"} 1`,
		`geobingo_guesses_total{game_mode="football_brasileirao",result="correct",service="api"} 1`,
		`geobingo_board_validations_total{game_mode="football_conmebol",result="win",service="api"} 1`,
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("esperava %q nas métricas:\n%s", expected, body)
		}
	}
}
