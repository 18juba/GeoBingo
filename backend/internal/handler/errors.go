package handler

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/game"
	"GeoBingo/internal/modules/boards"
	"GeoBingo/internal/modules/gameplay"
	"GeoBingo/internal/modules/reminders"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"io"
	"log/slog"
	"net/http"
)

const (
	maxJSONBodyBytes   = 4 << 10
	maxBackupBodyBytes = 64 << 10
)

func ensureSingleJSONValue(decoder *json.Decoder) error {
	var extra any
	err := decoder.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		return errors.New("valor JSON adicional")
	}
	return err
}

func requestBodyErrorMessage(err error, fallback string) string {
	return requestBodyErrorMessageWithLimit(err, maxJSONBodyBytes, fallback)
}

func requestBodyErrorMessageWithLimit(err error, limit int64, fallback string) string {
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		return fmt.Sprintf("o corpo da requisição excede o limite de %d bytes", limit)
	}
	return fallback
}

func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	var postgresError *pgconn.PgError
	switch {
	case errors.Is(err, context.Canceled):
		slog.DebugContext(r.Context(), "requisição cancelada pelo cliente", "route", r.Pattern)
		return
	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusGatewayTimeout, "tempo limite da operação excedido")
	case errors.As(err, &postgresError) && (postgresError.Code == "55P03" || postgresError.Code == "57014"):
		writeError(w, http.StatusServiceUnavailable, "banco temporariamente ocupado; tente novamente")
	case errors.Is(err, gameplay.ErrResultNotReady), errors.Is(err, gameplay.ErrResultPublished),
		errors.Is(err, gameplay.ErrFactsNotReady), errors.Is(err, gameplay.ErrReviewNotReady),
		errors.Is(err, gameplay.ErrChallengeNotStarted), errors.Is(err, gameplay.ErrChallengeNeedsPlayers),
		errors.Is(err, gameplay.ErrChallengeRoomFull), errors.Is(err, gameplay.ErrChallengeNotMember),
		errors.Is(err, gameplay.ErrChallengeHostOnly),
		errors.Is(err, gameplay.ErrResultNotOfficial),
		errors.Is(err, engine.ErrSessionFinished), errors.Is(err, engine.ErrSessionConflict):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, gameplay.ErrInvalidPlayerName), errors.Is(err, gameplay.ErrInvalidLeagueName), errors.Is(err, gameplay.ErrInvalidLeaguePeriod), errors.Is(err, gameplay.ErrInvalidFunnelEvent), errors.Is(err, gameplay.ErrPlayerRequired), errors.Is(err, reminders.ErrInvalidSubscription):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, engine.ErrNoValidBoard), errors.Is(err, engine.ErrInsufficientCategories), errors.Is(err, gameplay.ErrOffensiveName):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, engine.ErrInvalidAnswer), errors.Is(err, engine.ErrDuplicateAnswer), errors.Is(err, engine.ErrInvalidDifficulty),
		errors.Is(err, gameplay.ErrInvalidSessionRequest), errors.Is(err, gameplay.ErrInvalidBackup), errors.Is(err, engine.ErrUnsupportedTheme), errors.Is(err, game.ErrInvalidDate),
		errors.Is(err, game.ErrInvalidCell), errors.Is(err, game.ErrInvalidMatrix), errors.Is(err, game.ErrInvalidTheme):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, engine.ErrUnknownEntity), errors.Is(err, gameplay.ErrSessionNotFound),
		errors.Is(err, gameplay.ErrChallengeNotFound), errors.Is(err, gameplay.ErrLeagueNotFound),
		errors.Is(err, gameplay.ErrBackupNotFound), errors.Is(err, boards.ErrBoardNotFound), errors.Is(err, reminders.ErrDisabled):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		slog.ErrorContext(r.Context(), "falha interna ao processar requisição", "route", r.Pattern, "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno do servidor")
	}
}
