package httpapi

import (
	"encoding/json"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"net/http"
	"strconv"
	"strings"
)

type envelope struct {
	Data      any       `json:"data,omitempty"`
	Error     *apiError `json:"error,omitempty"`
	RequestID string    `json:"request_id,omitempty"`
}
type apiError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
}

func writeData(w http.ResponseWriter, r *http.Request, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	writeJSON(w, status, envelope{Data: data, RequestID: idFrom(r)})
}
func writeProblem(w http.ResponseWriter, r *http.Request, status int, code, message string, retryable bool) {
	w.Header().Set("Content-Type", "application/json")
	writeJSON(w, status, envelope{Error: &apiError{Code: code, Message: message, Retryable: retryable}, RequestID: idFrom(r)})
}
func encodeError(err error) (int, string, bool) {
	if err == nil {
		return 500, "internal_error", false
	}
	switch {
	case strings.Contains(err.Error(), domain.ErrNotFound.Error()):
		return 404, "not_found", false
	case strings.Contains(err.Error(), domain.ErrConflict.Error()):
		return 409, "conflict", false
	case strings.Contains(err.Error(), domain.ErrCapacity.Error()):
		return 409, "capacity", false
	case strings.Contains(err.Error(), domain.ErrUnauthorized.Error()):
		return 403, "forbidden", false
	case strings.Contains(err.Error(), "context deadline"):
		return 504, "timeout", true
	default:
		return 500, "internal_error", true
	}
}
func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	status, code, retryable := encodeError(err)
	writeProblem(w, r, status, code, err.Error(), retryable)
}
func decodeBody(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
func requireHeader(r *http.Request, name string) (string, error) {
	value := strings.TrimSpace(r.Header.Get(name))
	if value == "" {
		return "", domain.ErrInvalidState
	}
	return value, nil
}
func parseLimit(raw string, fallback, maximum int) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		n = fallback
	}
	if n > maximum {
		n = maximum
	}
	return n
}
