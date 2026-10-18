package handler

import (
	"context"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDatabaseTimeoutResponses(t *testing.T) {
	for _, test := range []struct {
		err    error
		status int
	}{
		{context.DeadlineExceeded, http.StatusGatewayTimeout},
		{&pgconn.PgError{Code: "55P03"}, http.StatusServiceUnavailable},
		{&pgconn.PgError{Code: "57014"}, http.StatusServiceUnavailable},
	} {
		response := httptest.NewRecorder()
		writeServiceError(response, httptest.NewRequest("GET", "/", nil), test.err)
		if response.Code != test.status {
			t.Fatalf("%v: %d", test.err, response.Code)
		}
	}
}
