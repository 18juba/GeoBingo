package handler

import (
	"GeoBingo/internal/models"
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type sessionService interface {
	GetResult(context.Context, string) (*models.GameResult, error)
	PublishResult(context.Context, string, models.PublishResultRequest) (*models.GameResult, error)
	Create(context.Context, string, models.SessionRequest) (*models.Session, error)
	Get(context.Context, string) (*models.Session, error)
	Guess(context.Context, string, models.Guess) (*models.SessionGuessResult, error)
	Submit(context.Context, string, models.BoardSubmission) (*models.SessionSubmitResult, error)
	Facts(context.Context, string, string, string) (*models.SessionFactsResponse, error)
	PreviewFacts(context.Context, string, string, string) (*models.SessionFactsResponse, error)
	Review(context.Context, string) (*models.SessionReviewResponse, error)
	CreateChallenge(context.Context, string, models.ChallengeRequest) (*models.ChallengeBoard, error)
	GetChallenge(context.Context, string, string, string) (*models.ChallengeBoard, error)
	JoinChallenge(context.Context, string, string, models.ChallengeJoinRequest, string) (*models.ChallengeBoard, error)
	StartChallenge(context.Context, string, string, string) (*models.ChallengeBoard, error)
	RematchChallenge(context.Context, string, string, string) (*models.ChallengeBoard, error)
	UpdateChallengeProgress(context.Context, string, string, string, int) error
	CreateLeague(context.Context, string, models.LeagueCreateRequest, string) (*models.League, error)
	GetLeague(context.Context, string, string) (*models.League, error)
	JoinLeague(context.Context, string, models.LeagueJoinRequest, string) (*models.League, error)
	RecordLeagueResult(context.Context, string, string, models.LeagueRecordRequest) (*models.League, error)
	RecordFunnelEvent(context.Context, models.FunnelEventRequest) error
	CreateBackup(context.Context, models.BackupPayload) (*models.BackupCreated, error)
	GetBackup(context.Context, string) (*models.BackupRecord, error)
}

const (
	challengeParticipantHeader = "X-Challenge-Participant"
	leagueMemberHeader         = "X-League-Member"
)

type SessionHandler struct{ service sessionService }

func NewSessionHandler(s sessionService) *SessionHandler { return &SessionHandler{s} }

func (h *SessionHandler) unavailable(w http.ResponseWriter) bool {
	if h == nil || h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "serviço de sessões não configurado")
		return true
	}
	return false
}

func requireJSONContentType(w http.ResponseWriter, r *http.Request) bool {
	mediaType := strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0])
	if !strings.EqualFold(mediaType, "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type deve ser application/json")
		return false
	}
	return true
}

func decodeSessionBody(w http.ResponseWriter, r *http.Request, target any) bool {
	return decodeJSONBodyWithLimit(w, r, target, maxJSONBodyBytes)
}

func decodeJSONBodyWithLimit(w http.ResponseWriter, r *http.Request, target any, limit int64) bool {
	if !requireJSONContentType(w, r) {
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, requestBodyErrorMessageWithLimit(err, limit, "corpo JSON inválido"))
		return false
	}
	if err := ensureSingleJSONValue(decoder); err != nil {
		writeError(w, http.StatusBadRequest, requestBodyErrorMessageWithLimit(err, limit, "o corpo deve conter um único objeto JSON"))
		return false
	}
	return true
}
func (h *SessionHandler) Create(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var request models.SessionRequest
	if !decodeSessionBody(w, r, &request) {
		return
	}
	request.ParticipantToken = strings.TrimSpace(r.Header.Get(challengeParticipantHeader))
	s, err := h.service.Create(r.Context(), r.PathValue("theme"), request)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, s)
}
func (h *SessionHandler) Get(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	s, err := h.service.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}
func (h *SessionHandler) Guess(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var guess models.Guess
	if !decodeSessionBody(w, r, &guess) {
		return
	}
	result, err := h.service.Guess(r.Context(), r.PathValue("id"), guess)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (h *SessionHandler) Submit(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var submission models.BoardSubmission
	if !decodeSessionBody(w, r, &submission) {
		return
	}
	result, err := h.service.Submit(r.Context(), r.PathValue("id"), submission)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) Result(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	result, err := h.service.GetResult(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func (h *SessionHandler) PublishResult(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var request models.PublishResultRequest
	if !decodeSessionBody(w, r, &request) {
		return
	}
	result, err := h.service.PublishResult(r.Context(), r.PathValue("id"), request)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) Facts(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	query := r.URL.Query()
	result, err := h.service.Facts(r.Context(), r.PathValue("id"), query.Get("locale"), query.Get("entity_id"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) PreviewFacts(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	query := r.URL.Query()
	result, err := h.service.PreviewFacts(r.Context(), r.PathValue("id"), query.Get("locale"), query.Get("entity_id"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) Review(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	result, err := h.service.Review(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) CreateChallenge(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var request models.ChallengeRequest
	if !decodeSessionBody(w, r, &request) {
		return
	}
	result, err := h.service.CreateChallenge(r.Context(), r.PathValue("theme"), request)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *SessionHandler) GetChallenge(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	participantToken := strings.TrimSpace(r.Header.Get(challengeParticipantHeader))
	result, err := h.service.GetChallenge(r.Context(), r.PathValue("theme"), r.PathValue("code"), participantToken)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) JoinChallenge(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var request models.ChallengeJoinRequest
	if !decodeSessionBody(w, r, &request) {
		return
	}
	participantToken := strings.TrimSpace(r.Header.Get(challengeParticipantHeader))
	result, err := h.service.JoinChallenge(r.Context(), r.PathValue("theme"), r.PathValue("code"), request, participantToken)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) StartChallenge(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	participantToken := strings.TrimSpace(r.Header.Get(challengeParticipantHeader))
	result, err := h.service.StartChallenge(r.Context(), r.PathValue("theme"), r.PathValue("code"), participantToken)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) RematchChallenge(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	participantToken := strings.TrimSpace(r.Header.Get(challengeParticipantHeader))
	result, err := h.service.RematchChallenge(r.Context(), r.PathValue("theme"), r.PathValue("code"), participantToken)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) CreateLeague(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var request models.LeagueCreateRequest
	if !decodeSessionBody(w, r, &request) {
		return
	}
	memberToken := strings.TrimSpace(r.Header.Get(leagueMemberHeader))
	result, err := h.service.CreateLeague(r.Context(), r.PathValue("theme"), request, memberToken)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *SessionHandler) GetLeague(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	memberToken := strings.TrimSpace(r.Header.Get(leagueMemberHeader))
	result, err := h.service.GetLeague(r.Context(), r.PathValue("code"), memberToken)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) JoinLeague(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var request models.LeagueJoinRequest
	if !decodeSessionBody(w, r, &request) {
		return
	}
	memberToken := strings.TrimSpace(r.Header.Get(leagueMemberHeader))
	result, err := h.service.JoinLeague(r.Context(), r.PathValue("code"), request, memberToken)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) RecordLeagueResult(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var request models.LeagueRecordRequest
	if !decodeSessionBody(w, r, &request) {
		return
	}
	memberToken := strings.TrimSpace(r.Header.Get(leagueMemberHeader))
	result, err := h.service.RecordLeagueResult(r.Context(), r.PathValue("code"), memberToken, request)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *SessionHandler) RecordFunnelEvent(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var request models.FunnelEventRequest
	if !decodeSessionBody(w, r, &request) {
		return
	}
	if err := h.service.RecordFunnelEvent(r.Context(), request); err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}

func (h *SessionHandler) UpdateChallengeProgress(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var request models.ChallengeProgressRequest
	if !decodeSessionBody(w, r, &request) {
		return
	}
	participantToken := strings.TrimSpace(r.Header.Get(challengeParticipantHeader))
	if err := h.service.UpdateChallengeProgress(r.Context(), r.PathValue("theme"), r.PathValue("code"), participantToken, request.FilledCount); err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "filled_count": request.FilledCount})
}

func (h *SessionHandler) CreateBackup(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	var payload models.BackupPayload
	if !decodeJSONBodyWithLimit(w, r, &payload, maxBackupBodyBytes) {
		return
	}
	created, err := h.service.CreateBackup(r.Context(), payload)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *SessionHandler) GetBackup(w http.ResponseWriter, r *http.Request) {
	if h.unavailable(w) {
		return
	}
	record, err := h.service.GetBackup(r.Context(), r.PathValue("code"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, record)
}
