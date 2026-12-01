package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/proptech-gis/core-api/internal/auth"
	"github.com/proptech-gis/core-api/internal/model"
	"github.com/proptech-gis/core-api/internal/service"
)

type Server struct {
	svc           *service.CoreService
	webhookSecret string
	jwtSecret     string
	hasPG         bool
	hasRedis      bool
}

func NewRouter(svc *service.CoreService, webhookSecret, jwtSecret string, hasPG, hasRedis bool) http.Handler {
	s := &Server{
		svc:           svc,
		webhookSecret: webhookSecret,
		jwtSecret:     jwtSecret,
		hasPG:         hasPG,
		hasRedis:      hasRedis,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)

	mux.HandleFunc("GET /api/v1/listings/viewport", s.handleViewport)
	mux.HandleFunc("GET /api/v1/listings/radius", s.handleRadius)
	mux.HandleFunc("GET /api/v1/listings/{id}", s.handleGetListing)
	mux.Handle("POST /api/v1/listings", s.requireRoles(http.HandlerFunc(s.handleCreateListing), auth.RoleAgent, auth.RoleOwner, auth.RoleAdmin))
	mux.Handle("PATCH /api/v1/listings/{id}/status", s.requireRoles(http.HandlerFunc(s.handleUpdateListingStatus), auth.RoleAgent, auth.RoleOwner, auth.RoleAdmin))

	mux.HandleFunc("POST /api/v1/search/nl", s.handleNLSearch)
	mux.HandleFunc("POST /api/v1/webhooks/registry-change", s.handleRegistryWebhook)
	mux.HandleFunc("GET /api/v1/layers/{layer}", s.handleSpatialLayer)
	mux.HandleFunc("POST /api/v1/tools/loan-fee-calc", s.handleLoanFeeCalc)

	return corsMiddleware(loggingMiddleware(mux))
}

func (s *Server) requireRoles(next http.Handler, allowed ...auth.Role) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, err := auth.AuthenticateRequest(r, s.jwtSecret)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "valid authentication credentials required")
			return
		}
		if !auth.HasRole(principal.Role, allowed...) {
			writeError(w, http.StatusForbidden, "forbidden", "role "+string(principal.Role)+" is not permitted for this action")
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), principal)))
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-User-Role, X-User-Id, X-Registry-Signature, X-Registry-Timestamp")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		// Never log query strings with sensitive data, headers, or request/response bodies (PII safety).
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, model.ErrorResponse{
		Error:   code,
		Message: message,
	})
}
