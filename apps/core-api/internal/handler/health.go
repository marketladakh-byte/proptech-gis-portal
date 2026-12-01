package handler

import (
	"net/http"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	res := s.svc.Health(r.Context(), s.hasPG, s.hasRedis)
	writeJSON(w, http.StatusOK, res)
}
