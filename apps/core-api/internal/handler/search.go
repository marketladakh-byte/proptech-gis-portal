package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/proptech-gis/core-api/internal/model"
	"github.com/proptech-gis/core-api/internal/service"
)

func (s *Server) handleNLSearch(w http.ResponseWriter, r *http.Request) {
	var req model.NLSearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	res, err := s.svc.SearchNL(r.Context(), req)
	if err != nil {
		var valErr service.ValidationError
		if errors.As(err, &valErr) {
			writeError(w, http.StatusBadRequest, "validation_error", valErr.Message)
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}
