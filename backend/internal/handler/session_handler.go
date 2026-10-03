package handler

import (
	"GeoBingo/internal/models"
	"context"
	"encoding/json"
	"net/http"
)

type sessionService interface {
	Create(context.Context, string, models.SessionRequest) (*models.Session, error)
	Get(context.Context, string) (*models.Session, error)
	Guess(context.Context, string, models.Guess) (*models.SessionGuessResult, error)
}
type SessionHandler struct{ service sessionService }

func NewSessionHandler(s sessionService) *SessionHandler { return &SessionHandler{s} }
func decodeSessionBody(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, 400, requestBodyErrorMessage(err, "corpo JSON inválido"))
		return false
	}
	if err := ensureSingleJSONValue(decoder); err != nil {
		writeError(w, 400, "o corpo deve conter um único objeto JSON")
		return false
	}
	return true
}
func (h *SessionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request models.SessionRequest
	if !decodeSessionBody(w, r, &request) {
		return
	}
	s, err := h.service.Create(r.Context(), r.PathValue("theme"), request)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 201, s)
}
func (h *SessionHandler) Get(w http.ResponseWriter, r *http.Request) {
	s, err := h.service.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, 200, s)
}
func (h *SessionHandler) Guess(w http.ResponseWriter, r *http.Request) {
	var guess models.Guess
	if !decodeSessionBody(w, r, &guess) {
		return
	}
	result, err := h.service.Guess(r.Context(), r.PathValue("id"), guess)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, 200, result)
}
