package observability

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"time"
)

func normalizeHTTPMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions:
		return method
	default:
		return "OTHER"
	}
}

func HTTPMiddleware(metrics *Metrics, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get("X-Request-ID")
			if !ValidRequestID(requestID) {
				requestID = NewRequestID()
			}
			w.Header().Set("X-Request-ID", requestID)

			ctx := WithRequestID(r.Context(), requestID)
			r = r.WithContext(ctx)
			startedAt := time.Now()
			if metrics != nil {
				metrics.HTTPInFlight.Inc()
				defer metrics.HTTPInFlight.Dec()
			}

			recorder := &responseRecorder{ResponseWriter: w}
			panicked := false
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						panicked = true
						logTarget := logger
						if logTarget == nil {
							logTarget = slog.Default()
						}
						logTarget.ErrorContext(ctx, "pânico recuperado no handler HTTP",
							"request_id", requestID,
							"method", normalizeHTTPMethod(r.Method),
							"route", r.Pattern,
							"panic", recovered,
							"stack", string(debug.Stack()),
						)
						if recorder.status == 0 {
							recorder.Header().Set("Content-Type", "application/json")
							recorder.WriteHeader(http.StatusInternalServerError)
							_, _ = recorder.Write([]byte(`{"error":"erro interno do servidor"}`))
						}
					}
				}()
				next.ServeHTTP(recorder, r)
			}()

			route := r.Pattern
			if route == "" {
				route = "unknown"
			}
			method := normalizeHTTPMethod(r.Method)
			status := recorder.statusCode()
			if panicked && status < http.StatusInternalServerError {
				status = http.StatusInternalServerError
			}
			if metrics != nil {
				metrics.HTTPRequests.WithLabelValues(route, method, strconv.Itoa(status)).Inc()
				metrics.HTTPDuration.WithLabelValues(route, method).Observe(time.Since(startedAt).Seconds())
			}

			if logger == nil || (isHealthRoute(r.URL.Path) && status < http.StatusBadRequest) {
				return
			}

			level := slog.LevelInfo
			if status >= http.StatusInternalServerError {
				level = slog.LevelError
			} else if status >= http.StatusBadRequest {
				level = slog.LevelWarn
			}
			logger.LogAttrs(ctx, level, "http request",
				slog.String("request_id", requestID),
				slog.String("method", method),
				slog.String("route", route),
				slog.Int("status", status),
				slog.Int64("duration_ms", time.Since(startedAt).Milliseconds()),
			)
		})
	}
}

type responseRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *responseRecorder) WriteHeader(status int) {
	if r.status != 0 {
		return
	}
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *responseRecorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}
	written, err := r.ResponseWriter.Write(body)
	r.bytes += written
	return written, err
}

func (r *responseRecorder) Flush() {
	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}
	if flusher, ok := r.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (r *responseRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (r *responseRecorder) statusCode() int {
	if r.status == 0 {
		return http.StatusOK
	}
	return r.status
}

func isHealthRoute(path string) bool {
	return path == "/health/live" || path == "/health/ready"
}
