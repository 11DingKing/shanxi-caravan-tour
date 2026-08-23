package httpapi

import (
	"encoding/json"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"net/http"
)

func (s *Server) createVehicle(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID    string `json:"id"`
		Plate string `json:"plate"`
		Model string `json:"model"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, 400, domain.ErrInvalidState)
		return
	}
	x, e := s.fleet.Register(r.Context(), in.ID, in.Plate, in.Model)
	if e != nil {
		writeError(w, 400, e)
		return
	}
	writeJSON(w, 201, x)
}
func (s *Server) listVehicles(w http.ResponseWriter, r *http.Request) {
	xs, e := s.fleet.Available(r.Context())
	if e != nil {
		writeError(w, 500, e)
		return
	}
	writeJSON(w, 200, map[string]any{"vehicles": xs})
}
