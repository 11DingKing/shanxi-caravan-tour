package httpapi

import (
	"encoding/json"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"net/http"
	"time"
)

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID   string      `json:"id"`
		Name string      `json:"name"`
		Role domain.Role `json:"role"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, 400, domain.ErrInvalidState)
		return
	}
	u, e := s.auth.Register(r.Context(), in.ID, in.Name, in.Role)
	if e != nil {
		writeError(w, 400, e)
		return
	}
	writeJSON(w, 201, map[string]any{"user": u, "created_at": time.Now()})
}
