package httpapi

import (
	"encoding/json"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"net/http"
)

func (s *Server) listRoutes(w http.ResponseWriter, r *http.Request) {
	xs, e := s.routes.List(r.Context(), r.URL.Query().Get("region"))
	if e != nil {
		writeError(w, 500, e)
		return
	}
	writeJSON(w, 200, map[string]any{"routes": xs})
}
func (s *Server) createRoute(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Region  string `json:"region"`
		ActorID string `json:"actor_id"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, 400, domain.ErrInvalidState)
		return
	}
	actor, e := s.auth.Users.Get(r.Context(), in.ActorID)
	if e != nil {
		writeError(w, 403, e)
		return
	}
	x, e := s.routes.Create(r.Context(), in.ID, in.Name, in.Region, actor)
	if e != nil {
		writeError(w, 400, e)
		return
	}
	writeJSON(w, 201, x)
}
func (s *Server) publishRoute(w http.ResponseWriter, r *http.Request) {
	actor, e := s.auth.Users.Get(r.Context(), r.URL.Query().Get("actor"))
	if e != nil {
		writeError(w, 403, e)
		return
	}
	if e = s.routes.Publish(r.Context(), r.PathValue("id"), actor); e != nil {
		writeError(w, 409, e)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "published"})
}
func (s *Server) listCamps(w http.ResponseWriter, r *http.Request) {
	xs, e := s.routes.CampsForRoute(r.Context(), r.PathValue("id"))
	if e != nil {
		writeError(w, 500, e)
		return
	}
	writeJSON(w, 200, map[string]any{"camps": xs})
}
