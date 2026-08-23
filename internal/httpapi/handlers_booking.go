package httpapi

import (
	"encoding/json"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"net/http"
	"time"
)

func (s *Server) createBooking(w http.ResponseWriter, r *http.Request) {
	var in struct {
		UserID         string `json:"user_id"`
		RouteID        string `json:"route_id"`
		CampID         string `json:"camp_id"`
		VehicleID      string `json:"vehicle_id"`
		IdempotencyKey string `json:"idempotency_key"`
		Guests         int    `json:"guests"`
		StartAt        string `json:"start_at"`
		EndAt          string `json:"end_at"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, 400, domain.ErrInvalidState)
		return
	}
	u, e := s.auth.Users.Get(r.Context(), in.UserID)
	if e != nil {
		writeError(w, 403, e)
		return
	}
	start, e1 := time.Parse(time.RFC3339, in.StartAt)
	end, e2 := time.Parse(time.RFC3339, in.EndAt)
	if e1 != nil || e2 != nil {
		writeError(w, 400, domain.ErrInvalidState)
		return
	}
	b, e := s.bookings.Create(r.Context(), u, in.RouteID, in.CampID, in.VehicleID, in.IdempotencyKey, in.Guests, start, end)
	if e != nil {
		writeError(w, 409, e)
		return
	}
	writeJSON(w, 201, b)
}
func (s *Server) confirmBooking(w http.ResponseWriter, r *http.Request) {
	u, e := s.auth.Users.Get(r.Context(), r.URL.Query().Get("actor"))
	if e != nil {
		writeError(w, 403, e)
		return
	}
	b, e := s.bookings.Confirm(r.Context(), r.PathValue("id"), u)
	if e != nil {
		writeError(w, 409, e)
		return
	}
	writeJSON(w, 200, b)
}
func (s *Server) cancelBooking(w http.ResponseWriter, r *http.Request) {
	u, e := s.auth.Users.Get(r.Context(), r.URL.Query().Get("actor"))
	if e != nil {
		writeError(w, 403, e)
		return
	}
	if e = s.bookings.Cancel(r.Context(), r.PathValue("id"), u); e != nil {
		writeError(w, 409, e)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "cancelled"})
}
