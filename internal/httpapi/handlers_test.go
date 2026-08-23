package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func req(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var b bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&b).Encode(body)
	}
	r := httptest.NewRequest(method, path, &b)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestHTTPUserAndRouteFlow(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	h := s.Handler()
	w := req(t, h, "POST", "/v1/users", map[string]any{"id": "admin", "name": "Admin", "role": "admin"})
	if w.Code != 201 {
		t.Fatalf("user %d", w.Code)
	}
	w = req(t, h, "POST", "/v1/routes", map[string]any{"id": "r", "name": "Taihang", "region": "Shanxi", "actor_id": "admin"})
	if w.Code != 201 {
		t.Fatalf("route %d %s", w.Code, w.Body.String())
	}
	w = req(t, h, "GET", "/v1/routes?region=Shanxi", nil)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	w = req(t, h, "POST", "/v1/routes/r/publish?actor=admin", nil)
	if w.Code != 200 {
		t.Fatalf("publish %d", w.Code)
	}
}
func TestHTTPVehicleAndBookingFlow(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	h := s.Handler()
	req(t, h, "POST", "/v1/users", map[string]any{"id": "admin", "name": "Admin", "role": "admin"})
	req(t, h, "POST", "/v1/users", map[string]any{"id": "u", "name": "Traveler", "role": "traveler"})
	req(t, h, "POST", "/v1/routes", map[string]any{"id": "r", "name": "Route", "region": "Shanxi", "actor_id": "admin"})
	w := req(t, h, "POST", "/v1/vehicles", map[string]any{"id": "v", "plate": "晋A5001", "model": "RV"})
	if w.Code != 201 {
		t.Fatal(w.Code)
	}
	w = req(t, h, "GET", "/v1/vehicles", nil)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	db.Exec(`INSERT INTO camps(id,route_id,name,capacity,status,created_at) VALUES('c','r','Camp',4,'open',datetime('now'))`)
	start := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	end := time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)
	w = req(t, h, "POST", "/v1/bookings", map[string]any{"user_id": "u", "route_id": "r", "camp_id": "c", "vehicle_id": "v", "idempotency_key": "http-1", "guests": 2, "start_at": start, "end_at": end})
	if w.Code != 201 {
		t.Fatalf("booking %d %s", w.Code, w.Body.String())
	}
}
func TestHTTPErrorShape(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	w := req(t, s.Handler(), "POST", "/v1/users", map[string]any{"id": "", "name": "", "role": "traveler"})
	if w.Code == 201 {
		t.Fatal("invalid user accepted")
	}
	if w.Header().Get("Content-Type") == "" {
		t.Fatal("content type")
	}
}
func TestHTTPHealthHeaders(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	w := req(t, s.Handler(), "GET", "/healthz", nil)
	if w.Code != 200 || w.Header().Get("X-Request-ID") == "" {
		t.Fatal("headers")
	}
}
func TestHTTPReadyAfterDB(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	w := req(t, s.Handler(), "GET", "/readyz", nil)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestHTTPMissingRoute(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	w := req(t, s.Handler(), "POST", "/v1/routes/missing/publish?actor=x", nil)
	if w.Code == 200 {
		t.Fatal("missing route published")
	}
}
func TestHTTPListCamps(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	db.Exec(`INSERT INTO routes(id,name,region,status,created_at) VALUES('r','R','x','published',datetime('now'))`)
	w := req(t, s.Handler(), "GET", "/v1/routes/r/camps", nil)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestHTTPInvalidJSON(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	r := httptest.NewRequest("POST", "/v1/users", bytes.NewBufferString("{"))
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code == 201 {
		t.Fatal("invalid json")
	}
}
func TestHTTPRequestIDReuse(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	r := httptest.NewRequest("GET", "/healthz", nil)
	r.Header.Set("X-Request-ID", "fixed")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Header().Get("X-Request-ID") != "fixed" {
		t.Fatal("id")
	}
}
func TestHTTPMethodNotAllowed(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	w := req(t, s.Handler(), "DELETE", "/healthz", nil)
	if w.Code == 200 {
		t.Fatal("delete health")
	}
}
func TestHTTPBookingBadTimes(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	req(t, s.Handler(), "POST", "/v1/users", map[string]any{"id": "u", "name": "U", "role": "traveler"})
	w := req(t, s.Handler(), "POST", "/v1/bookings", map[string]any{"user_id": "u", "route_id": "r", "camp_id": "c", "idempotency_key": "bad", "guests": 1, "start_at": "bad", "end_at": "bad"})
	if w.Code == 201 {
		t.Fatal("bad times")
	}
}
func TestHTTPVehicleListEmpty(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	w := req(t, s.Handler(), "GET", "/v1/vehicles", nil)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestHTTPRouteFilter(t *testing.T) {
	db := testDB(t)
	s := New(db, slog.Default())
	w := req(t, s.Handler(), "GET", "/v1/routes?region=Unknown", nil)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
