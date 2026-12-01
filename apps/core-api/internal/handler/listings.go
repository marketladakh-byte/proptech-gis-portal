package handler

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/proptech-gis/core-api/internal/auth"
	"github.com/proptech-gis/core-api/internal/model"
	"github.com/proptech-gis/core-api/internal/repository"
	"github.com/proptech-gis/core-api/internal/service"
)

func parseRequiredFloat(val string) (float64, bool) {
	if strings.TrimSpace(val) == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(val, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func (s *Server) handleViewport(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	swLat, ok1 := parseRequiredFloat(q.Get("sw_lat"))
	swLng, ok2 := parseRequiredFloat(q.Get("sw_lng"))
	neLat, ok3 := parseRequiredFloat(q.Get("ne_lat"))
	neLng, ok4 := parseRequiredFloat(q.Get("ne_lng"))
	if !ok1 || !ok2 || !ok3 || !ok4 {
		writeError(w, http.StatusBadRequest, "invalid_bbox", "sw_lat, sw_lng, ne_lat, ne_lng are required valid numbers")
		return
	}
	if swLat < -90 || swLat > 90 || neLat < -90 || neLat > 90 || swLng < -180 || swLng > 180 || neLng < -180 || neLng > 180 {
		writeError(w, http.StatusBadRequest, "invalid_bbox", "coordinates out of WGS84 range")
		return
	}
	if swLat > neLat || swLng > neLng {
		writeError(w, http.StatusBadRequest, "invalid_bbox", "inverted bounding box: sw must be <= ne")
		return
	}

	zoomStr := strings.TrimSpace(q.Get("zoom"))
	zoom, err := strconv.Atoi(zoomStr)
	if zoomStr == "" || err != nil || zoom < 1 || zoom > 22 {
		writeError(w, http.StatusBadRequest, "invalid_zoom", "zoom must be an integer between 1 and 22")
		return
	}

	var dealType *model.DealType
	if dtRaw := strings.ToUpper(strings.TrimSpace(q.Get("deal_type"))); dtRaw != "" {
		dt := model.DealType(dtRaw)
		if !dt.IsValid() {
			writeError(w, http.StatusBadRequest, "invalid_deal_type", "deal_type must be SALE, JEONSE, or MONTHLY")
			return
		}
		dealType = &dt
	}

	var maxDeposit *int64
	if mdRaw := strings.TrimSpace(q.Get("max_deposit")); mdRaw != "" {
		md, err := strconv.ParseInt(mdRaw, 10, 64)
		if err != nil || md < 0 {
			writeError(w, http.StatusBadRequest, "invalid_max_deposit", "max_deposit must be a non-negative integer")
			return
		}
		maxDeposit = &md
	}

	safetyOnly := false
	if soRaw := strings.TrimSpace(q.Get("safety_only")); soRaw != "" {
		b, err := strconv.ParseBool(soRaw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_safety_only", "safety_only must be a boolean")
			return
		}
		safetyOnly = b
	}

	res, err := s.svc.Viewport(r.Context(), model.ViewportQuery{
		SWLat:      swLat,
		SWLng:      swLng,
		NELat:      neLat,
		NELng:      neLng,
		Zoom:       zoom,
		DealType:   dealType,
		MaxDeposit: maxDeposit,
		SafetyOnly: safetyOnly,
		Region:     q.Get("region"),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleRadius(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	lat, ok1 := parseRequiredFloat(q.Get("lat"))
	lng, ok2 := parseRequiredFloat(q.Get("lng"))
	if !ok1 || !ok2 || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		writeError(w, http.StatusBadRequest, "invalid_coordinates", "valid lat and lng are required")
		return
	}

	radiusM := 500.0
	if radRaw := strings.TrimSpace(q.Get("radius_m")); radRaw != "" {
		rad, err := strconv.ParseFloat(radRaw, 64)
		if err != nil || math.IsNaN(rad) || math.IsInf(rad, 0) || rad < 0 {
			writeError(w, http.StatusBadRequest, "invalid_radius", "radius_m must be a non-negative number")
			return
		}
		radiusM = rad
	}

	var dealType *model.DealType
	if dtRaw := strings.ToUpper(strings.TrimSpace(q.Get("deal_type"))); dtRaw != "" {
		dt := model.DealType(dtRaw)
		if !dt.IsValid() {
			writeError(w, http.StatusBadRequest, "invalid_deal_type", "deal_type must be SALE, JEONSE, or MONTHLY")
			return
		}
		dealType = &dt
	}

	safetyOnly := false
	if soRaw := strings.TrimSpace(q.Get("safety_only")); soRaw != "" {
		b, err := strconv.ParseBool(soRaw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_safety_only", "safety_only must be a boolean")
			return
		}
		safetyOnly = b
	}

	res, err := s.svc.Radius(r.Context(), model.RadiusQuery{
		Lat:        lat,
		Lng:        lng,
		RadiusM:    radiusM,
		DealType:   dealType,
		SafetyOnly: safetyOnly,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleGetListing(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "listing id must be a valid UUID")
		return
	}

	detail, err := s.svc.GetListingDetail(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "listing not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleCreateListing(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}

	var req model.CreateListingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	res, err := s.svc.CreateListing(r.Context(), principal, req)
	if err != nil {
		var forbErr service.ForbiddenError
		var valErr service.ValidationError
		switch {
		case errors.As(err, &forbErr):
			writeError(w, http.StatusForbidden, "forbidden", forbErr.Message)
		case errors.As(err, &valErr):
			writeError(w, http.StatusBadRequest, "validation_error", valErr.Message)
		default:
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) handleUpdateListingStatus(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}

	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "listing id must be a valid UUID")
		return
	}

	var req model.UpdateListingStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	res, err := s.svc.UpdateListingStatus(r.Context(), principal, id, req.Status)
	if err != nil {
		var forbErr service.ForbiddenError
		var valErr service.ValidationError
		switch {
		case errors.As(err, &forbErr):
			writeError(w, http.StatusForbidden, "forbidden", forbErr.Message)
		case errors.As(err, &valErr):
			writeError(w, http.StatusBadRequest, "validation_error", valErr.Message)
		case errors.Is(err, repository.ErrNotFound):
			writeError(w, http.StatusNotFound, "not_found", "listing not found")
		case errors.Is(err, repository.ErrInvalidTransition):
			writeError(w, http.StatusBadRequest, "invalid_transition", "invalid listing status transition")
		default:
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, res)
}
