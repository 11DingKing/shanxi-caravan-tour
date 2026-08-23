package httpapi

import (
	"database/sql"
	"log/slog"
	"net/http/httptest"
	"testing"
)

func TestHealthAndReady(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	for _, path := range []string{"/healthz", "/readyz"} {
		rr := httptest.NewRecorder()
		s.Handler().ServeHTTP(rr, httptest.NewRequest("GET", path, nil))
		if rr.Code != 200 {
			t.Fatalf("%s %d", path, rr.Code)
		}
	}
	_ = sql.ErrNoRows
}
