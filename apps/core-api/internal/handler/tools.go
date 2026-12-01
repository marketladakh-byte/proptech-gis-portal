package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/proptech-gis/core-api/internal/model"
	"github.com/proptech-gis/core-api/internal/service"
)

func (s *Server) handleLoanFeeCalc(w http.ResponseWriter, r *http.Request) {
	var req model.LoanFeeCalcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	res, err := service.CalculateLoanAndFee(req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCalcInput) {
			writeError(w, http.StatusBadRequest, "invalid_input", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}
