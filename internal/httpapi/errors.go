package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, e error) {
	code := "internal_error"
	if errors.Is(e, domain.ErrNotFound) {
		status = 404
		code = "not_found"
	}
	if errors.Is(e, domain.ErrConflict) || errors.Is(e, domain.ErrCapacity) {
		status = 409
		code = "conflict"
	}
	if errors.Is(e, domain.ErrUnauthorized) {
		status = 403
		code = "forbidden"
	}
	writeJSON(w, status, map[string]any{"code": code, "message": e.Error()})
}
