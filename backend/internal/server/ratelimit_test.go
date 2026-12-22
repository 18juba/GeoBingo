package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRateLimiterBlocksExcessAndExemptsHealth(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	limiter := newIPRateLimiter(RateLimitConfig{
		Enabled:       true,
		TrustProxy:    false,
		General:       RateLimitTier{RPS: 1, Burst: 2},
		SessionCreate: RateLimitTier{RPS: 0.1, Burst: 1},
		SessionWrite:  RateLimitTier{RPS: 1, Burst: 2},
		MaxBuckets:    2,
		IdleTTL:       time.Minute,
	})
	limiter.now = func() time.Time { return now }

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := rateLimitMiddleware(limiter, next)

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Fatalf("health não deveria sofrer rate limit, recebeu %d", res.Code)
		}
	}

	req1 := httptest.NewRequest(http.MethodPost, "/themes/geography/sessions", strings.NewReader(`{}`))
	req1.RemoteAddr = "10.0.0.1:1234"
	res1 := httptest.NewRecorder()
	handler.ServeHTTP(res1, req1)
	if res1.Code != http.StatusOK {
		t.Fatalf("primeira sessão deveria passar, recebeu %d", res1.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/themes/geography/sessions", strings.NewReader(`{}`))
	req2.RemoteAddr = "10.0.0.1:1234"
	res2 := httptest.NewRecorder()
	handler.ServeHTTP(res2, req2)
	if res2.Code != http.StatusTooManyRequests || res2.Header().Get("Retry-After") == "" {
		t.Fatalf("segunda sessão deveria retornar 429 com Retry-After, recebeu %d (%q)", res2.Code, res2.Header().Get("Retry-After"))
	}

	// Untrusted proxy header must not bypass rate limit.
	reqSpoof := httptest.NewRequest(http.MethodPost, "/themes/geography/sessions", strings.NewReader(`{}`))
	reqSpoof.RemoteAddr = "10.0.0.1:1234"
	reqSpoof.Header.Set("X-Forwarded-For", "203.0.113.99")
	resSpoof := httptest.NewRecorder()
	handler.ServeHTTP(resSpoof, reqSpoof)
	if resSpoof.Code != http.StatusTooManyRequests {
		t.Fatalf("X-Forwarded-For não confiável burlou o rate limit: %d", resSpoof.Code)
	}

	// Advancing time refills the bucket.
	now = now.Add(15 * time.Second)
	res3 := httptest.NewRecorder()
	handler.ServeHTTP(res3, req2)
	if res3.Code != http.StatusOK {
		t.Fatalf("esperava reposição do token bucket, recebeu %d", res3.Code)
	}
}

func TestClientIPUsesTrustedProxySafely(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "172.18.0.5:43210"
	req.Header.Set("X-Forwarded-For", "198.51.100.1, 203.0.113.7")

	if got := clientIP(req, false); got != "172.18.0.5" {
		t.Fatalf("proxy não confiável deveria usar RemoteAddr, recebeu %q", got)
	}
	// Rightmost valid entry avoids spoofing on the left when proxies append X-Forwarded-For.
	if got := clientIP(req, true); got != "203.0.113.7" {
		t.Fatalf("deveria usar o último IP válido em X-Forwarded-For, recebeu %q", got)
	}

	req.Header.Set("X-Real-IP", "198.51.100.42")
	if got := clientIP(req, true); got != "198.51.100.42" {
		t.Fatalf("deveria priorizar X-Real-IP válido, recebeu %q", got)
	}

	req.Header.Set("X-Real-IP", "not-an-ip")
	if got := clientIP(req, true); got != "203.0.113.7" {
		t.Fatalf("deveria ignorar X-Real-IP inválido e usar X-Forwarded-For, recebeu %q", got)
	}
}

func TestLegacyStatelessDailyValidationRoutesAreRemoved(t *testing.T) {
	httpServer := New("127.0.0.1:8080", Handlers{})
	for _, path := range []string{
		"/themes/geography/daily/2026-08-29/guesses",
		"/themes/geography/daily/2026-08-29/validate",
	} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		httpServer.Handler.ServeHTTP(res, req)
		if res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
			t.Fatalf("rota legada %s ainda respondeu %d", path, res.Code)
		}
	}
}
