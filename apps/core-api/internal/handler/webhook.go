package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/proptech-gis/core-api/internal/crypto"
	"github.com/proptech-gis/core-api/internal/model"
	"github.com/proptech-gis/core-api/internal/repository"
	"github.com/proptech-gis/core-api/internal/service"
)

const webhookMaxSkew = 5 * time.Minute

func (s *Server) handleRegistryWebhook(w http.ResponseWriter, r *http.Request) {
	sig := r.Header.Get("X-Registry-Signature")
	ts := r.Header.Get("X-Registry-Timestamp")
	if sig == "" || ts == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing X-Registry-Signature or X-Registry-Timestamp")
		return
	}

	if err := crypto.ValidateTimestampWindow(ts, time.Now(), webhookMaxSkew); err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "invalid or expired webhook timestamp")
		return
	}

	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "failed to read request body")
		return
	}

	if !crypto.VerifyHMACSHA256(s.webhookSecret, ts, rawBody, sig) {
		writeError(w, http.StatusUnauthorized, "unauthorized", "invalid HMAC signature")
		return
	}

	h := sha256.New()
	h.Write([]byte(ts))
	h.Write([]byte{':'})
	h.Write([]byte(sig))
	h.Write([]byte{':'})
	h.Write(rawBody)
	replayKey := hex.EncodeToString(h.Sum(nil))
	claimed, err := s.svc.ClaimWebhookReplay(r.Context(), replayKey, webhookMaxSkew)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to verify webhook replay protection")
		return
	}
	if !claimed {
		writeError(w, http.StatusConflict, "webhook_replay", "duplicate webhook delivery within replay window")
		return
	}

	var req model.RegistryChangeWebhookRequest
	if err := json.Unmarshal(rawBody, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid webhook JSON payload")
		return
	}

	res, err := s.svc.ProcessRegistryWebhook(r.Context(), req)
	if err != nil {
		var valErr service.ValidationError
		switch {
		case errors.As(err, &valErr):
			writeError(w, http.StatusBadRequest, "validation_error", valErr.Message)
		case errors.Is(err, repository.ErrNotFound):
			writeError(w, http.StatusNotFound, "not_found", "property unit not found")
		default:
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, res)
}
