package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/proptech-gis/core-api/internal/crypto"
	"github.com/proptech-gis/core-api/internal/model"
	"github.com/proptech-gis/core-api/internal/repository"
	"github.com/proptech-gis/core-api/internal/service"
)

func setupTestServer() (http.Handler, *repository.MemoryStore) {
	mem := repository.NewMemoryStore()
	piiKey := bytes.Repeat([]byte("z"), 32)
	svc := service.NewCoreService(mem, mem, mem, piiKey, "")
	router := NewRouter(svc, "dev-registry-webhook-secret", "dev-jwt-secret", false, false)
	return router, mem
}

func TestHealthAndSpatialEndpoints(t *testing.T) {
	router, _ := setupTestServer()

	// 1. Health
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health = %d, want 200", rec.Code)
	}
	var h model.HealthResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &h)
	if h.Status != "ok" || h.DB != "in-memory" || h.Redis != "in-memory" {
		t.Fatalf("unexpected health: %+v", h)
	}

	// 2. Viewport zoom <= 11 (clusters)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/listings/viewport?sw_lat=36.5&sw_lng=127.3&ne_lat=36.8&ne_lng=127.6&zoom=11", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("viewport zoom 11 = %d", rec.Code)
	}
	var vp model.ViewportResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &vp)
	if vp.Mode != "clusters" || vp.Total == 0 {
		t.Fatalf("expected clusters mode with results, got %+v", vp)
	}

	// 3. Viewport zoom >= 12 (listings) + safety_only=true
	req = httptest.NewRequest(http.MethodGet, "/api/v1/listings/viewport?sw_lat=36.5&sw_lng=127.3&ne_lat=36.8&ne_lng=127.6&zoom=14&safety_only=true", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("viewport zoom 14 = %d", rec.Code)
	}
	vp = model.ViewportResponse{}
	_ = json.Unmarshal(rec.Body.Bytes(), &vp)
	if vp.Mode != "listings" || vp.Total != 5 {
		t.Fatalf("expected 5 non-DANGER listings, got %+v", vp)
	}

	// 4. Inverted bbox -> 400
	req = httptest.NewRequest(http.MethodGet, "/api/v1/listings/viewport?sw_lat=36.8&sw_lng=127.3&ne_lat=36.5&ne_lng=127.6&zoom=14", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on inverted bbox, got %d", rec.Code)
	}

	// 4b. Empty bbox at zoom=14 -> must serialize "listings": [] and omit "clusters"
	req = httptest.NewRequest(http.MethodGet, "/api/v1/listings/viewport?sw_lat=33.0&sw_lng=126.0&ne_lat=33.1&ne_lng=126.1&zoom=14", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("empty viewport zoom 14 = %d", rec.Code)
	}
	emptyBody := rec.Body.String()
	if !strings.Contains(emptyBody, `"listings":[]`) {
		t.Fatalf("expected \"listings\":[] in empty viewport response, got: %s", emptyBody)
	}
	if strings.Contains(emptyBody, `"clusters"`) {
		t.Fatalf("expected \"clusters\" to be omitted in listings mode, got: %s", emptyBody)
	}

	// 4c. Empty bbox at zoom=11 -> must serialize "clusters": [] and omit "listings"
	req = httptest.NewRequest(http.MethodGet, "/api/v1/listings/viewport?sw_lat=33.0&sw_lng=126.0&ne_lat=33.1&ne_lng=126.1&zoom=11", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("empty viewport zoom 11 = %d", rec.Code)
	}
	emptyClusterBody := rec.Body.String()
	if !strings.Contains(emptyClusterBody, `"clusters":[]`) {
		t.Fatalf("expected \"clusters\":[] in empty viewport response, got: %s", emptyClusterBody)
	}
	if strings.Contains(emptyClusterBody, `"listings"`) {
		t.Fatalf("expected \"listings\" to be omitted in clusters mode, got: %s", emptyClusterBody)
	}

	// 5. Radius search ordered by dist_m ASC
	req = httptest.NewRequest(http.MethodGet, "/api/v1/listings/radius?lat=36.7128&lng=127.4342&radius_m=1500", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("radius = %d", rec.Code)
	}
	var rad model.RadiusResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &rad)
	if rad.Total < 2 || rad.Listings[0].DistM == nil || *rad.Listings[0].DistM != 0 {
		t.Fatalf("expected closest listing at dist 0, got %+v", rad)
	}
}

func TestListingDetailRBACAndWebhook(t *testing.T) {
	router, mem := setupTestServer()

	// 1. Detail 200 + 404
	req := httptest.NewRequest(http.MethodGet, "/api/v1/listings/44444444-4444-4444-4444-444444444401", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET detail = %d", rec.Code)
	}
	var detail model.ListingDetailResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &detail)
	if detail.ID.String() != "44444444-4444-4444-4444-444444444401" || detail.Listing.ID != detail.ID || len(detail.RealTransactions) == 0 {
		t.Fatalf("unexpected detail response: %+v", detail)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/listings/99999999-9999-9999-9999-999999999999", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}

	// 2. RBAC on POST /api/v1/listings
	payload := `{"pnu":"4311425321105210099","dong_ho":"102동 303호","road_address":"오창읍 중심상업로 50","source_type":"B2B_AGENT","deal_type":"JEONSE","deposit_krw":240000000,"exclusive_area_sqm":84.5,"agency_license_no":"43114-2024-00011"}`

	// Unauthenticated -> 401
	req = httptest.NewRequest(http.MethodPost, "/api/v1/listings", bytes.NewBufferString(payload))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// BUYER -> 403
	req = httptest.NewRequest(http.MethodPost, "/api/v1/listings", bytes.NewBufferString(payload))
	req.Header.Set("Authorization", "Bearer e2e-token-BUYER-buyer1")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for BUYER, got %d", rec.Code)
	}

	// OWNER posting B2B_AGENT -> 403
	req = httptest.NewRequest(http.MethodPost, "/api/v1/listings", bytes.NewBufferString(payload))
	req.Header.Set("Authorization", "Bearer e2e-token-OWNER-owner1")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for OWNER posting B2B_AGENT, got %d: %s", rec.Code, rec.Body.String())
	}
	var errResp model.ErrorResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &errResp)
	if errResp.Error != "forbidden" || errResp.Message != "OWNER role cannot create B2B_AGENT listings" {
		t.Fatalf("unexpected 403 body for OWNER posting B2B_AGENT: %+v", errResp)
	}

	// OWNER posting C2C_OWNER -> 201
	c2cPayload := `{"pnu":"4311425321105210098","dong_ho":"101동 202호","road_address":"오창읍 중심상업로 51","source_type":"C2C_OWNER","deal_type":"JEONSE","deposit_krw":200000000,"exclusive_area_sqm":59.5}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/listings", bytes.NewBufferString(c2cPayload))
	req.Header.Set("Authorization", "Bearer e2e-token-OWNER-owner1")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for OWNER posting C2C_OWNER, got %d: %s", rec.Code, rec.Body.String())
	}

	// AGENT -> 201
	req = httptest.NewRequest(http.MethodPost, "/api/v1/listings", bytes.NewBufferString(payload))
	req.Header.Set("Authorization", "Bearer e2e-token-AGENT-agent1")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for AGENT, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Webhook HMAC verification & 5m replay window
	whBody := []byte(`{"pnu":"4311425321105210099","dong_ho":"102동 303호","change_type":"TRUST_REGISTERED","new_senior_debt_krw":0,"has_seizure_or_trust":true}`)
	nowTS := strconv.FormatInt(time.Now().Unix(), 10)
	sig := "sha256=" + crypto.ComputeHMACSHA256("dev-registry-webhook-secret", nowTS, whBody)

	req = httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/registry-change", bytes.NewReader(whBody))
	req.Header.Set("X-Registry-Timestamp", nowTS)
	req.Header.Set("X-Registry-Signature", sig)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid webhook, got %d: %s", rec.Code, rec.Body.String())
	}

	// Expired timestamp -> 401
	oldTS := strconv.FormatInt(time.Now().Add(-10*time.Minute).Unix(), 10)
	oldSig := "sha256=" + crypto.ComputeHMACSHA256("dev-registry-webhook-secret", oldTS, whBody)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/registry-change", bytes.NewReader(whBody))
	req.Header.Set("X-Registry-Timestamp", oldTS)
	req.Header.Set("X-Registry-Signature", oldSig)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on expired webhook timestamp, got %d", rec.Code)
	}

	// Verify stream events recorded
	if len(mem.Events()) < 3 {
		t.Fatalf("expected at least 3 stream events (created, verified, alert), got %d", len(mem.Events()))
	}
}

func TestLayersNLSearchAndLoanFee(t *testing.T) {
	router, _ := setupTestServer()

	// 1. GeoJSON layer
	req := httptest.NewRequest(http.MethodGet, "/api/v1/layers/poi", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/layers/poi = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/geo+json; charset=utf-8" {
		t.Fatalf("unexpected Content-Type: %s", ct)
	}

	// Unknown layer -> 400
	req = httptest.NewRequest(http.MethodGet, "/api/v1/layers/unknown", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown layer, got %d", rec.Code)
	}

	// 2. NL search
	req = httptest.NewRequest(http.MethodPost, "/api/v1/search/nl", bytes.NewBufferString(`{"query":"오창 안전한 전세 3억 이하"}`))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/search/nl = %d: %s", rec.Code, rec.Body.String())
	}
	var nlRes model.NLSearchResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &nlRes)
	if nlRes.Parsed.Region != "오창읍" || len(nlRes.Results) == 0 {
		t.Fatalf("unexpected NL search result: %+v", nlRes)
	}

	// 3. Loan & Fee calc
	req = httptest.NewRequest(http.MethodPost, "/api/v1/tools/loan-fee-calc", bytes.NewBufferString(`{"deal_type":"JEONSE","deposit_krw":280000000,"equity_krw":80000000,"annual_rate_pct":3.5,"term_years":30}`))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/tools/loan-fee-calc = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestSecurityAndValidationFixes(t *testing.T) {
	router, _ := setupTestServer()

	// 1. NaN / Inf spatial query params rejected with 400
	spatialBadURLs := []string{
		"/api/v1/listings/viewport?sw_lat=NaN&sw_lng=127.3&ne_lat=36.8&ne_lng=127.6&zoom=14",
		"/api/v1/listings/viewport?sw_lat=36.5&sw_lng=Inf&ne_lat=36.8&ne_lng=127.6&zoom=14",
		"/api/v1/listings/radius?lat=NaN&lng=127.43&radius_m=500",
		"/api/v1/listings/radius?lat=36.7128&lng=-Inf&radius_m=500",
		"/api/v1/listings/radius?lat=36.7128&lng=127.43&radius_m=Inf",
		"/api/v1/listings/radius?lat=36.7128&lng=127.43&radius_m=NaN",
	}
	for _, u := range spatialBadURLs {
		req := httptest.NewRequest(http.MethodGet, u, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("GET %s = %d, want 400: %s", u, rec.Code, rec.Body.String())
		}
	}

	// 2. POST /api/v1/listings coordinate & senior_debt_krw validation -> 400
	badCoordPayload := `{"pnu":"4311425321105210099","dong_ho":"105동 101호","road_address":"오창읍 중심상업로 55","lat":999,"lng":-999,"source_type":"B2B_AGENT","deal_type":"JEONSE","deposit_krw":240000000,"exclusive_area_sqm":84.5,"agency_license_no":"43114-2024-00015"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/listings", bytes.NewBufferString(badCoordPayload))
	req.Header.Set("Authorization", "Bearer e2e-token-AGENT-agent1")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for extreme lat/lng, got %d: %s", rec.Code, rec.Body.String())
	}

	badDebtPayload := `{"pnu":"4311425321105210099","dong_ho":"105동 102호","road_address":"오창읍 중심상업로 55","senior_debt_krw":-500000000,"source_type":"B2B_AGENT","deal_type":"JEONSE","deposit_krw":240000000,"exclusive_area_sqm":84.5,"agency_license_no":"43114-2024-00015"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/listings", bytes.NewBufferString(badDebtPayload))
	req.Header.Set("Authorization", "Bearer e2e-token-AGENT-agent1")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for negative senior_debt_krw, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. IDOR on PATCH /api/v1/listings/{id}/status
	validPayload := `{"pnu":"4311425321105210097","dong_ho":"106동 201호","road_address":"오창읍 중심상업로 60","source_type":"B2B_AGENT","deal_type":"JEONSE","deposit_krw":240000000,"exclusive_area_sqm":84.5,"agency_license_no":"43114-2024-00016"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/listings", bytes.NewBufferString(validPayload))
	req.Header.Set("X-User-Role", "AGENT")
	req.Header.Set("X-User-Id", "agent-victim-001")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var created model.CreateListingResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	// Attacker AGENT -> 403
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/listings/"+created.ID.String()+"/status", bytes.NewBufferString(`{"status":"SOLD"}`))
	req.Header.Set("X-User-Role", "AGENT")
	req.Header.Set("X-User-Id", "agent-attacker-999")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-agent IDOR, got %d: %s", rec.Code, rec.Body.String())
	}

	// Owner AGENT -> 200
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/listings/"+created.ID.String()+"/status", bytes.NewBufferString(`{"status":"RESERVED"}`))
	req.Header.Set("X-User-Role", "AGENT")
	req.Header.Set("X-User-Id", "agent-victim-001")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for owner status update, got %d: %s", rec.Code, rec.Body.String())
	}

	// ADMIN -> 200
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/listings/"+created.ID.String()+"/status", bytes.NewBufferString(`{"status":"SOLD"}`))
	req.Header.Set("X-User-Role", "ADMIN")
	req.Header.Set("X-User-Id", "admin-001")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for ADMIN status update, got %d: %s", rec.Code, rec.Body.String())
	}

	// 4. Webhook replay within 5-minute window -> 409 Conflict
	whBody := []byte(`{"pnu":"4311425321105210097","dong_ho":"106동 201호","change_type":"MORTGAGE_ADDED","new_senior_debt_krw":80000000,"has_seizure_or_trust":false}`)
	nowTS := strconv.FormatInt(time.Now().Unix(), 10)
	sig := "sha256=" + crypto.ComputeHMACSHA256("dev-registry-webhook-secret", nowTS, whBody)

	req = httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/registry-change", bytes.NewReader(whBody))
	req.Header.Set("X-Registry-Timestamp", nowTS)
	req.Header.Set("X-Registry-Signature", sig)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on first webhook delivery, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/registry-change", bytes.NewReader(whBody))
	req.Header.Set("X-Registry-Timestamp", nowTS)
	req.Header.Set("X-Registry-Signature", sig)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on replayed webhook delivery, got %d: %s", rec.Code, rec.Body.String())
	}
}
