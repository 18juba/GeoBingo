package handler

import (
	"context"
	"net/http"

	"GeoBingo/internal/models"
)

type reminderService interface {
	PublicKey() (string, error)
	Subscribe(context.Context, string, string, int) error
	Unsubscribe(context.Context, string) error
}

type ReminderHandler struct{ service reminderService }

func NewReminderHandler(service reminderService) *ReminderHandler {
	return &ReminderHandler{service: service}
}

func (h *ReminderHandler) Key(w http.ResponseWriter, r *http.Request) {
	key, err := h.service.PublicKey()
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"public_key": key})
}

func (h *ReminderHandler) Subscribe(w http.ResponseWriter, r *http.Request) {
	var request models.ReminderRequest
	if !decodeSessionBody(w, r, &request) {
		return
	}
	if err := h.service.Subscribe(r.Context(), playerKey(r), request.Endpoint, request.HourUTC); err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *ReminderHandler) Unsubscribe(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Unsubscribe(r.Context(), playerKey(r)); err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
