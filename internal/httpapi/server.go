package httpapi

import (
	"database/sql"
	"github.com/11DingKing/shanxi-caravan-tour/internal/service"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"log/slog"
	"net/http"
)

type Server struct {
	db       *sql.DB
	log      *slog.Logger
	routes   service.Routes
	bookings service.Bookings
	fleet    service.Fleet
	auth     service.Auth
}

func New(db *sql.DB, log *slog.Logger) *Server {
	tx := &store.TxRunner{DB: db}
	return &Server{db: db, log: log, routes: service.Routes{Repo: store.Routes{DB: db}, Camps: store.Camps{DB: db}}, bookings: service.Bookings{DB: tx, Bookings: store.Bookings{DB: db}, Camps: store.Camps{DB: db}, Vehicles: store.Vehicles{DB: db}, Payments: store.Payments{DB: db}, Jobs: store.Jobs{DB: db}}, fleet: service.Fleet{Repo: store.Vehicles{DB: db}, DB: tx}, auth: service.Auth{Users: store.Users{DB: db}}}
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("POST /v1/users", s.createUser)
	mux.HandleFunc("GET /v1/routes", s.listRoutes)
	mux.HandleFunc("POST /v1/routes", s.createRoute)
	mux.HandleFunc("POST /v1/routes/{id}/publish", s.publishRoute)
	mux.HandleFunc("GET /v1/routes/{id}/camps", s.listCamps)
	mux.HandleFunc("POST /v1/vehicles", s.createVehicle)
	mux.HandleFunc("GET /v1/vehicles", s.listVehicles)
	mux.HandleFunc("POST /v1/bookings", s.createBooking)
	mux.HandleFunc("POST /v1/bookings/{id}/confirm", s.confirmBooking)
	mux.HandleFunc("POST /v1/bookings/{id}/cancel", s.cancelBooking)
	return requestID(recoverer(mux, s.log))
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"status": "ok"})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if e := s.db.PingContext(r.Context()); e != nil {
		writeError(w, 503, e)
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ready"})
}
