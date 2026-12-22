package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRequestDeadlineCancelsDownstreamWork(t *testing.T) {
	h := requestDeadline(time.Millisecond, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
		if !errors.Is(r.Context().Err(), context.DeadlineExceeded) {
			t.Fatal(r.Context().Err())
		}
		w.WriteHeader(http.StatusGatewayTimeout)
	}))
	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
	if response.Code != http.StatusGatewayTimeout {
		t.Fatal(response.Code)
	}
}

func TestRequestDeadlinePreservesEarlierCallerDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	want, _ := ctx.Deadline()
	h := requestDeadline(time.Minute, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got, _ := r.Context().Deadline()
		if !got.Equal(want) {
			t.Fatalf("deadline extended: %v", got)
		}
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil).WithContext(ctx))
}
