package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/proptech-gis/core-api/internal/auth"
	"github.com/proptech-gis/core-api/internal/crypto"
	"github.com/proptech-gis/core-api/internal/model"
	"github.com/proptech-gis/core-api/internal/repository"
)

const registryCacheTTL = 24 * time.Hour

var (
	ErrValidation = errors.New("validation error")
	ErrForbidden  = errors.New("forbidden")
)

type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string { return e.Message }
func (e ValidationError) Unwrap() error { return ErrValidation }

type ForbiddenError struct {
	Message string
}

func (e ForbiddenError) Error() string { return e.Message }
func (e ForbiddenError) Unwrap() error { return ErrForbidden }

type CoreService struct {
	store      repository.Store
	cache      repository.CacheRepo
	streams    repository.StreamPublisher
	piiKey     []byte
	aiAPIURL   string
	httpClient *http.Client
}

func NewCoreService(
	store repository.Store,
	cache repository.CacheRepo,
	streams repository.StreamPublisher,
	piiKey []byte,
	aiAPIURL string,
) *CoreService {
	return &CoreService{
		store:      store,
		cache:      cache,
		streams:    streams,
		piiKey:     piiKey,
		aiAPIURL:   aiAPIURL,
		httpClient: &http.Client{Timeout: 3 * time.Second},
	}
}

func (s *CoreService) Health(ctx context.Context, hasPG, hasRedis bool) model.HealthResponse {
	dbStatus := "in-memory"
	if hasPG {
		if err := s.store.Ping(ctx); err != nil {
			dbStatus = "down"
		} else {
			dbStatus = "ok"
		}
	}

	redisStatus := "in-memory"
	if hasRedis {
		if err := s.cache.Ping(ctx); err != nil {
			redisStatus = "down"
		} else {
			redisStatus = "ok"
		}
	}

	return model.HealthResponse{
		Status: "ok",
		DB:     dbStatus,
		Redis:  redisStatus,
	}
}

func (s *CoreService) Viewport(ctx context.Context, q model.ViewportQuery) (model.ViewportResponse, error) {
	if q.Zoom <= 11 {
		clusters, err := s.store.GetViewportClusters(ctx, q)
		if err != nil {
			return model.ViewportResponse{}, err
		}
		if clusters == nil {
			clusters = []model.RegionCluster{}
		}
		return model.ViewportResponse{
			Mode:     "clusters",
			Clusters: &clusters,
			Total:    len(clusters),
		}, nil
	}

	listings, err := s.store.GetViewportListings(ctx, q, 500)
	if err != nil {
		return model.ViewportResponse{}, err
	}
	if listings == nil {
		listings = []model.ListingSummary{}
	}
	return model.ViewportResponse{
		Mode:     "listings",
		Listings: &listings,
		Total:    len(listings),
	}, nil
}

func (s *CoreService) Radius(ctx context.Context, q model.RadiusQuery) (model.RadiusResponse, error) {
	listings, err := s.store.GetRadiusListings(ctx, q)
	if err != nil {
		return model.RadiusResponse{}, err
	}
	return model.RadiusResponse{
		Total:    len(listings),
		Center:   model.LatLng{Lat: q.Lat, Lng: q.Lng},
		RadiusM:  q.RadiusM,
		Listings: listings,
	}, nil
}

func (s *CoreService) GetListingDetail(ctx context.Context, id uuid.UUID) (*model.ListingDetailResponse, error) {
	return s.store.GetListingDetail(ctx, id)
}

func isValidPNU(pnu string) bool {
	if len(pnu) != 19 {
		return false
	}
	for _, r := range pnu {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func (s *CoreService) CreateListing(ctx context.Context, principal auth.Principal, req model.CreateListingRequest) (*model.CreateListingResponse, error) {
	if principal.Role == auth.RoleOwner && req.SourceType == model.SourceB2BAgent {
		return nil, ForbiddenError{Message: "OWNER role cannot create B2B_AGENT listings"}
	}
	pnu := strings.TrimSpace(req.PNU)
	if !isValidPNU(pnu) {
		return nil, ValidationError{Message: "pnu must be exactly 19 numeric digits"}
	}
	dongHo := strings.TrimSpace(req.DongHo)
	if dongHo == "" {
		return nil, ValidationError{Message: "dong_ho is required"}
	}
	roadAddr := strings.TrimSpace(req.RoadAddress)
	if roadAddr == "" {
		return nil, ValidationError{Message: "road_address is required"}
	}
	if !req.SourceType.IsValid() {
		return nil, ValidationError{Message: "source_type must be B2B_AGENT or C2C_OWNER"}
	}
	if !req.DealType.IsValid() {
		return nil, ValidationError{Message: "deal_type must be SALE, JEONSE, or MONTHLY"}
	}
	if req.DepositKRW == nil || *req.DepositKRW < 0 {
		return nil, ValidationError{Message: "deposit_krw must be >= 0"}
	}
	if req.MonthlyRentKRW < 0 {
		return nil, ValidationError{Message: "monthly_rent_krw must be >= 0"}
	}
	if req.ExclusiveAreaSqm <= 0 {
		return nil, ValidationError{Message: "exclusive_area_sqm must be > 0"}
	}
	if math.IsNaN(req.Lat) || math.IsInf(req.Lat, 0) || req.Lat < -90 || req.Lat > 90 {
		return nil, ValidationError{Message: "lat must be between -90 and 90"}
	}
	if math.IsNaN(req.Lng) || math.IsInf(req.Lng, 0) || req.Lng < -180 || req.Lng > 180 {
		return nil, ValidationError{Message: "lng must be between -180 and 180"}
	}
	if req.SeniorDebtKRW < 0 {
		return nil, ValidationError{Message: "senior_debt_krw must be >= 0"}
	}
	if req.SourceType == model.SourceB2BAgent && strings.TrimSpace(req.AgencyLicenseNo) == "" {
		return nil, ValidationError{Message: "agency_license_no is mandatory for B2B_AGENT listings"}
	}

	ownerMatched := true
	if req.OwnerMatched != nil {
		ownerMatched = *req.OwnerMatched
	}

	// Check 24h Redis cache for registry verification
	cached, cacheHit, err := s.cache.GetRegistryCache(ctx, pnu, dongHo)
	if err != nil {
		cacheHit = false
	}

	seniorDebt := req.SeniorDebtKRW
	hasSeizure := req.HasSeizureOrTrust
	isIllegal := req.IsIllegalBuilding
	officialPrice := req.OfficialPriceKRW
	avmPrice := req.AVMEstimatedKRW

	if cacheHit && cached != nil {
		seniorDebt = cached.SeniorDebtKRW
		hasSeizure = cached.HasSeizureOrTrust
		ownerMatched = cached.OwnerMatched
		isIllegal = cached.IsIllegalBuilding
		if officialPrice == 0 {
			officialPrice = cached.OfficialPriceKRW
		}
		if avmPrice == 0 {
			avmPrice = cached.AVMEstimatedKRW
		}
	} else {
		if avmPrice == 0 {
			// Conservative baseline AVM fallback if caller did not supply AVM
			if *req.DepositKRW > 0 {
				avmPrice = int64(float64(*req.DepositKRW) * 1.45)
			} else {
				avmPrice = 300_000_000
			}
		}
		if officialPrice == 0 {
			officialPrice = int64(float64(avmPrice) * 0.70)
		}
		entry := model.RegistryCacheEntry{
			PNU:               pnu,
			DongHo:            dongHo,
			SeniorDebtKRW:     seniorDebt,
			HasSeizureOrTrust: hasSeizure,
			OwnerMatched:      ownerMatched,
			IsIllegalBuilding: isIllegal,
			OfficialPriceKRW:  officialPrice,
			AVMEstimatedKRW:   avmPrice,
			CachedAt:          time.Now().UTC(),
		}
		_ = s.cache.SetRegistryCache(ctx, entry, registryCacheTTL)
	}

	report := EvaluateSafety(SafetyInput{
		DealType:          req.DealType,
		DepositKRW:        *req.DepositKRW,
		SeniorDebtKRW:     seniorDebt,
		AVMEstimatedKRW:   avmPrice,
		OfficialPriceKRW:  officialPrice,
		IsIllegalBuilding: isIllegal,
		HasSeizureOrTrust: hasSeizure,
		OwnerMatched:      ownerMatched,
	})

	snapshotPayload, _ := json.Marshal(map[string]any{
		"pnu":                  pnu,
		"dong_ho":              dongHo,
		"senior_debt_krw":      seniorDebt,
		"has_seizure_or_trust": hasSeizure,
		"owner_matched":        ownerMatched,
		"is_illegal_building":  isIllegal,
		"verified_at":          report.VerifiedAt.Format(time.RFC3339),
	})
	encryptedSnapshot, err := crypto.EncryptAESGCM(s.piiKey, snapshotPayload)
	if err != nil {
		return nil, err
	}

	created, err := s.store.CreateListing(ctx, repository.CreateListingParams{
		UserID:            principal.UserID,
		UserRole:          string(principal.Role),
		PNU:               pnu,
		DongHo:            dongHo,
		RoadAddress:       roadAddr,
		BuildingName:      strings.TrimSpace(req.BuildingName),
		Sido:              strings.TrimSpace(req.Sido),
		Sigungu:           strings.TrimSpace(req.Sigungu),
		Eupmyeondong:      strings.TrimSpace(req.Eupmyeondong),
		Lat:               req.Lat,
		Lng:               req.Lng,
		SourceType:        req.SourceType,
		DealType:          req.DealType,
		DepositKRW:        *req.DepositKRW,
		MonthlyRentKRW:    req.MonthlyRentKRW,
		ExclusiveAreaSqm:  req.ExclusiveAreaSqm,
		Floor:             req.Floor,
		Title:             strings.TrimSpace(req.Title),
		Description:       strings.TrimSpace(req.Description),
		AgencyLicenseNo:   strings.TrimSpace(req.AgencyLicenseNo),
		OwnerName:         strings.TrimSpace(req.OwnerName),
		AVMEstimatedKRW:   avmPrice,
		OfficialPriceKRW:  officialPrice,
		IsIllegalBuilding: isIllegal,
		SafetyReport:      report,
		EncryptedSnapshot: encryptedSnapshot,
	})
	if err != nil {
		return nil, err
	}

	nowStr := time.Now().UTC().Format(time.RFC3339)
	unitOrderKey := pnu + "#" + dongHo
	_ = s.streams.Publish(ctx, "listing.created", map[string]any{
		"event_id":    uuid.New().String(),
		"unit_id":     unitOrderKey,
		"listing_id":  created.ListingID.String(),
		"pnu":         pnu,
		"dong_ho":     dongHo,
		"source_type": string(req.SourceType),
		"deal_type":   string(req.DealType),
		"deposit_krw": *req.DepositKRW,
		"occurred_at": nowStr,
	})
	_ = s.streams.Publish(ctx, "listing.verified", map[string]any{
		"event_id":     uuid.New().String(),
		"unit_id":      unitOrderKey,
		"listing_id":   created.ListingID.String(),
		"safety_grade": string(report.SafetyGrade),
		"cache_hit":    cacheHit,
		"verified_at":  nowStr,
	})

	dedupKey := pnu + "#" + dongHo + "#" + string(req.DealType)
	return &model.CreateListingResponse{
		ID:                 created.ListingID,
		UnitID:             created.UnitID,
		SourceType:         req.SourceType,
		Status:             created.Status,
		SafetyGrade:        report.SafetyGrade,
		CacheHit:           cacheHit,
		DedupKey:           dedupKey,
		DeduplicationGroup: dedupKey,
	}, nil
}

func (s *CoreService) UpdateListingStatus(ctx context.Context, principal auth.Principal, id uuid.UUID, newStatus model.ListingStatus) (*model.UpdateListingStatusResponse, error) {
	if !newStatus.IsValidTarget() {
		return nil, ValidationError{Message: "invalid target status"}
	}

	createdBy, err := s.store.GetListingCreatedBy(ctx, id)
	if err != nil {
		return nil, err
	}
	if principal.Role != auth.RoleAdmin && createdBy != uuid.Nil && createdBy != principal.UserID {
		return nil, ForbiddenError{Message: "only the listing owner or an ADMIN can update listing status"}
	}

	res, err := s.store.UpdateListingStatus(ctx, id, newStatus)
	if err != nil {
		return nil, err
	}

	_ = s.streams.Publish(ctx, "listing.status_changed", map[string]any{
		"event_id":        uuid.New().String(),
		"unit_id":         res.PNU + "#" + res.DongHo,
		"listing_id":      res.ListingID.String(),
		"previous_status": string(res.PreviousStatus),
		"new_status":      string(res.NewStatus),
		"occurred_at":     time.Now().UTC().Format(time.RFC3339),
	})

	return &model.UpdateListingStatusResponse{
		ID:                   res.ListingID,
		Status:               res.NewStatus,
		RegistryUnsubscribed: res.RegistryUnsubscribed,
	}, nil
}

func (s *CoreService) ClaimWebhookReplay(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return s.cache.ClaimWebhookReplay(ctx, key, ttl)
}

func (s *CoreService) ProcessRegistryWebhook(ctx context.Context, req model.RegistryChangeWebhookRequest) (*model.RegistryAlertResult, error) {
	pnu := strings.TrimSpace(req.PNU)
	dongHo := strings.TrimSpace(req.DongHo)
	changeType := strings.ToUpper(strings.TrimSpace(req.ChangeType))
	if !isValidPNU(pnu) || dongHo == "" || changeType == "" {
		return nil, ValidationError{Message: "pnu, dong_ho, and change_type are required"}
	}

	hasSeizure := req.HasSeizureOrTrust
	ownerMatched := true
	switch changeType {
	case "SEIZURE_ADDED", "SEIZURE_REGISTERED", "TRUST_REGISTERED":
		hasSeizure = true
	case "OWNER_CHANGED":
		ownerMatched = false
	case "CLEARED":
		hasSeizure = false
		ownerMatched = true
	case "MORTGAGE_ADDED":
		// use payload fields directly
	default:
		return nil, ValidationError{Message: "unsupported change_type"}
	}

	unitID, snaps, err := s.store.GetUnitListingsForWebhook(ctx, pnu, dongHo)
	if err != nil {
		return nil, err
	}

	worstGrade := model.SafetySafe
	reports := make([]model.SafetyReport, 0, len(snaps))
	affectedIDs := make([]string, 0, len(snaps))

	var lastOfficial, lastAVM int64
	var lastIllegal bool

	for _, snap := range snaps {
		lastOfficial = snap.OfficialPriceKRW
		lastAVM = snap.AVMEstimatedKRW
		lastIllegal = snap.IsIllegalBuilding

		r := EvaluateSafety(SafetyInput{
			DealType:          snap.DealType,
			DepositKRW:        snap.DepositKRW,
			SeniorDebtKRW:     req.NewSeniorDebtKRW,
			AVMEstimatedKRW:   snap.AVMEstimatedKRW,
			OfficialPriceKRW:  snap.OfficialPriceKRW,
			IsIllegalBuilding: snap.IsIllegalBuilding,
			HasSeizureOrTrust: hasSeizure,
			OwnerMatched:      ownerMatched,
		})
		r.ListingID = snap.ListingID
		reports = append(reports, r)
		affectedIDs = append(affectedIDs, snap.ListingID.String())

		if gradeSeverity(r.SafetyGrade) > gradeSeverity(worstGrade) {
			worstGrade = r.SafetyGrade
		}
	}

	snapshotPayload, _ := json.Marshal(map[string]any{
		"pnu":                  pnu,
		"dong_ho":              dongHo,
		"change_type":          changeType,
		"senior_debt_krw":      req.NewSeniorDebtKRW,
		"has_seizure_or_trust": hasSeizure,
		"owner_matched":        ownerMatched,
		"updated_at":           time.Now().UTC().Format(time.RFC3339),
	})
	encryptedSnapshot, err := crypto.EncryptAESGCM(s.piiKey, snapshotPayload)
	if err != nil {
		return nil, err
	}

	updatedCount, err := s.store.ApplyWebhookSafetyUpdate(ctx, unitID, reports, worstGrade, encryptedSnapshot)
	if err != nil {
		return nil, err
	}

	// Update/overwrite Redis cache so subsequent listing creations reflect updated registry state
	_ = s.cache.SetRegistryCache(ctx, model.RegistryCacheEntry{
		PNU:               pnu,
		DongHo:            dongHo,
		SeniorDebtKRW:     req.NewSeniorDebtKRW,
		HasSeizureOrTrust: hasSeizure,
		OwnerMatched:      ownerMatched,
		IsIllegalBuilding: lastIllegal,
		OfficialPriceKRW:  lastOfficial,
		AVMEstimatedKRW:   lastAVM,
		CachedAt:          time.Now().UTC(),
	}, registryCacheTTL)

	alertEmitted := worstGrade == model.SafetyDanger || hasSeizure || !ownerMatched
	if alertEmitted {
		_ = s.streams.Publish(ctx, "registry.alert.critical", map[string]any{
			"event_id":             uuid.New().String(),
			"unit_id":              pnu + "#" + dongHo,
			"pnu":                  pnu,
			"dong_ho":              dongHo,
			"change_type":          changeType,
			"new_safety_grade":     string(worstGrade),
			"affected_listing_ids": affectedIDs,
			"occurred_at":          time.Now().UTC().Format(time.RFC3339),
		})
	}

	return &model.RegistryAlertResult{
		UnitID:          unitID,
		UpdatedListings: updatedCount,
		NewSafetyGrade:  worstGrade,
		AlertEmitted:    alertEmitted,
	}, nil
}

func gradeSeverity(g model.SafetyGrade) int {
	switch g {
	case model.SafetyDanger:
		return 3
	case model.SafetyCaution:
		return 2
	default:
		return 1
	}
}

func (s *CoreService) SearchNL(ctx context.Context, req model.NLSearchRequest) (*model.NLSearchResponse, error) {
	if strings.TrimSpace(req.Query) == "" {
		return nil, ValidationError{Message: "query must not be empty"}
	}

	parsed := ParseNaturalQuery(ctx, s.aiAPIURL, s.httpClient, req)

	var dt *model.DealType
	if parsed.DealType != "" {
		d := model.DealType(parsed.DealType)
		if d.IsValid() {
			dt = &d
		}
	}
	var maxDep *int64
	if parsed.MaxDepositKRW > 0 {
		m := parsed.MaxDepositKRW
		maxDep = &m
	}

	radiusM := 5000.0
	regionFilter := parsed.Region
	if parsed.Region == "" || parsed.Region == "청주시" {
		radiusM = 20000.0
		regionFilter = ""
	}

	results, err := s.store.GetRadiusListings(ctx, model.RadiusQuery{
		Lat:        parsed.CenterLat,
		Lng:        parsed.CenterLng,
		RadiusM:    radiusM,
		DealType:   dt,
		MaxDeposit: maxDep,
		SafetyOnly: parsed.SafetyOnly,
		Region:     regionFilter,
	})
	if err != nil {
		return nil, err
	}

	return &model.NLSearchResponse{
		Parsed:  parsed,
		Results: results,
	}, nil
}
