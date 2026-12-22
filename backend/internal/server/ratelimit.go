package server

import (
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultMaxRateLimitBuckets = 10000
	defaultBucketIdleTTL       = 10 * time.Minute
)

type RateLimitTier struct {
	RPS   float64
	Burst int
}

type RateLimitConfig struct {
	Enabled       bool
	TrustProxy    bool
	General       RateLimitTier
	SessionCreate RateLimitTier
	SessionWrite  RateLimitTier
	MaxBuckets    int
	IdleTTL       time.Duration
}

func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		Enabled:       true,
		TrustProxy:    false,
		General:       RateLimitTier{RPS: 20, Burst: 60},
		SessionCreate: RateLimitTier{RPS: 0.5, Burst: 20},
		SessionWrite:  RateLimitTier{RPS: 2, Burst: 60},
		MaxBuckets:    defaultMaxRateLimitBuckets,
		IdleTTL:       defaultBucketIdleTTL,
	}
}

func RateLimitConfigFromEnv() RateLimitConfig {
	cfg := DefaultRateLimitConfig()
	if raw := strings.TrimSpace(os.Getenv("RATE_LIMIT_ENABLED")); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			cfg.Enabled = parsed
		}
	}
	if raw := strings.TrimSpace(os.Getenv("TRUST_PROXY")); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			cfg.TrustProxy = parsed
		}
	}
	if v := parsePositiveFloat("RATE_LIMIT_GENERAL_RPS"); v > 0 {
		cfg.General.RPS = v
	}
	if v := parsePositiveInt("RATE_LIMIT_GENERAL_BURST"); v > 0 {
		cfg.General.Burst = v
	}
	if v := parsePositiveFloat("RATE_LIMIT_SESSION_RPS"); v > 0 {
		cfg.SessionCreate.RPS = v
	}
	if v := parsePositiveInt("RATE_LIMIT_SESSION_BURST"); v > 0 {
		cfg.SessionCreate.Burst = v
	}
	if v := parsePositiveFloat("RATE_LIMIT_WRITE_RPS"); v > 0 {
		cfg.SessionWrite.RPS = v
	}
	if v := parsePositiveInt("RATE_LIMIT_WRITE_BURST"); v > 0 {
		cfg.SessionWrite.Burst = v
	}
	return cfg
}

func parsePositiveFloat(key string) float64 {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return 0
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return 0
	}
	return value
}

func parsePositiveInt(key string) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0
	}
	return value
}

type tokenBucket struct {
	tokens   float64
	lastSeen time.Time
}

type ipRateLimiter struct {
	mu      sync.Mutex
	cfg     RateLimitConfig
	buckets map[string]*tokenBucket
	now     func() time.Time
}

func newIPRateLimiter(cfg RateLimitConfig) *ipRateLimiter {
	if cfg.MaxBuckets <= 0 {
		cfg.MaxBuckets = defaultMaxRateLimitBuckets
	}
	if cfg.IdleTTL <= 0 {
		cfg.IdleTTL = defaultBucketIdleTTL
	}
	return &ipRateLimiter{
		cfg:     cfg,
		buckets: make(map[string]*tokenBucket),
		now:     time.Now,
	}
}

func (l *ipRateLimiter) allow(key string, tier RateLimitTier) (bool, int) {
	if l == nil || !l.cfg.Enabled || tier.RPS <= 0 || tier.Burst <= 0 {
		return true, 0
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	bucket, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= l.cfg.MaxBuckets {
			l.evictLocked(now)
		}
		bucket = &tokenBucket{
			tokens:   float64(tier.Burst),
			lastSeen: now,
		}
		l.buckets[key] = bucket
	} else {
		elapsed := now.Sub(bucket.lastSeen).Seconds()
		if elapsed > 0 {
			bucket.tokens = math.Min(float64(tier.Burst), bucket.tokens+elapsed*tier.RPS)
		}
		bucket.lastSeen = now
	}

	if bucket.tokens >= 1 {
		bucket.tokens -= 1
		return true, 0
	}
	retrySeconds := int(math.Ceil((1 - bucket.tokens) / tier.RPS))
	if retrySeconds < 1 {
		retrySeconds = 1
	}
	return false, retrySeconds
}

func (l *ipRateLimiter) evictLocked(now time.Time) {
	cutoff := now.Add(-l.cfg.IdleTTL)
	for key, bucket := range l.buckets {
		if bucket.lastSeen.Before(cutoff) {
			delete(l.buckets, key)
		}
	}
	if len(l.buckets) < l.cfg.MaxBuckets {
		return
	}
	var oldestKey string
	var oldestTime time.Time
	for key, bucket := range l.buckets {
		if oldestKey == "" || bucket.lastSeen.Before(oldestTime) {
			oldestKey = key
			oldestTime = bucket.lastSeen
		}
	}
	if oldestKey != "" {
		delete(l.buckets, oldestKey)
	}
}

func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
			if ip := net.ParseIP(realIP); ip != nil {
				return ip.String()
			}
		}
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			for i := len(parts) - 1; i >= 0; i-- {
				candidate := strings.TrimSpace(parts[i])
				if ip := net.ParseIP(candidate); ip != nil {
					return ip.String()
				}
			}
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}

func (l *ipRateLimiter) classify(r *http.Request) (string, RateLimitTier, bool) {
	path := r.URL.Path
	if path == "/health/live" || path == "/health/ready" {
		return "", RateLimitTier{}, false
	}
	if r.Method == http.MethodPost {
		if path == "/backups" {
			return "backup_create", l.cfg.SessionCreate, true
		}
		if strings.HasPrefix(path, "/themes/") && strings.HasSuffix(path, "/sessions") {
			return "session_create", l.cfg.SessionCreate, true
		}
		if strings.HasPrefix(path, "/sessions/") {
			return "session_write", l.cfg.SessionWrite, true
		}
	}
	return "general", l.cfg.General, true
}

func rateLimitMiddleware(limiter *ipRateLimiter, next http.Handler) http.Handler {
	if limiter == nil || !limiter.cfg.Enabled {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tierName, tier, limited := limiter.classify(r)
		if limited {
			key := tierName + ":" + clientIP(r, limiter.cfg.TrustProxy)
			if allowed, retryAfter := limiter.allow(key, tier); !allowed {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"muitas requisições; tente novamente em instantes"}`))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
