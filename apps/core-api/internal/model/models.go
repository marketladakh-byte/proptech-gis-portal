package model

import (
	"time"

	"github.com/google/uuid"
)

type DealType string

const (
	DealSale    DealType = "SALE"
	DealJeonse  DealType = "JEONSE"
	DealMonthly DealType = "MONTHLY"
)

func (d DealType) IsValid() bool {
	return d == DealSale || d == DealJeonse || d == DealMonthly
}

type SafetyGrade string

const (
	SafetySafe    SafetyGrade = "SAFE"
	SafetyCaution SafetyGrade = "CAUTION"
	SafetyDanger  SafetyGrade = "DANGER"
)

type SourceType string

const (
	SourceB2BAgent SourceType = "B2B_AGENT"
	SourceC2COwner SourceType = "C2C_OWNER"
)

func (s SourceType) IsValid() bool {
	return s == SourceB2BAgent || s == SourceC2COwner
}

type ListingStatus string

const (
	StatusVerifying ListingStatus = "VERIFYING"
	StatusActive    ListingStatus = "ACTIVE"
	StatusReserved  ListingStatus = "RESERVED"
	StatusSold      ListingStatus = "SOLD"
	StatusExpired   ListingStatus = "EXPIRED"
	StatusHidden    ListingStatus = "HIDDEN"
)

func (s ListingStatus) IsValidTarget() bool {
	switch s {
	case StatusActive, StatusReserved, StatusSold, StatusExpired, StatusHidden:
		return true
	default:
		return false
	}
}

func (s ListingStatus) IsActiveForWatch() bool {
	return s == StatusVerifying || s == StatusActive || s == StatusReserved
}

type WatchStatus string

const (
	WatchActive   WatchStatus = "ACTIVE"
	WatchPaused   WatchStatus = "PAUSED"
	WatchCanceled WatchStatus = "CANCELED"
)

// Domain entities

type User struct {
	ID              uuid.UUID
	Email           string
	Name            string
	Role            string
	PhoneEncrypted  []byte
	AgencyLicenseNo string
	CreatedAt       time.Time
}

type Building struct {
	ID                uuid.UUID `json:"id,omitempty"`
	PNU               string    `json:"pnu,omitempty"`
	Name              string    `json:"name"`
	RoadAddress       string    `json:"road_address,omitempty"`
	Sido              string    `json:"sido,omitempty"`
	Sigungu           string    `json:"sigungu,omitempty"`
	Eupmyeondong      string    `json:"eupmyeondong,omitempty"`
	Lat               float64   `json:"lat,omitempty"`
	Lng               float64   `json:"lng,omitempty"`
	BuiltYear         int       `json:"built_year"`
	TotalFloors       int       `json:"total_floors"`
	IsIllegalBuilding bool      `json:"is_illegal_building,omitempty"`
	OfficialPriceKRW  int64     `json:"official_price_krw"`
}

type PropertyUnit struct {
	ID                   uuid.UUID
	BuildingID           uuid.UUID
	DongHo               string
	ExclusiveAreaSqm     float64
	Floor                int
	AVMEstimatedPriceKRW int64
}

type RegistryWatch struct {
	UnitID                  uuid.UUID
	RegistryUniqueNo        string
	WatchStatus             WatchStatus
	EncryptedRightsSnapshot []byte
	LastCheckedAt           time.Time
	UpdatedAt               time.Time
}

// API DTOs

type HealthResponse struct {
	Status string `json:"status"`
	DB     string `json:"db"`
	Redis  string `json:"redis"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type RegionCluster struct {
	Sido          string  `json:"sido"`
	Sigungu       string  `json:"sigungu"`
	Eupmyeondong  string  `json:"eupmyeondong"`
	ListingCount  int     `json:"listing_count"`
	AvgDepositKRW int64   `json:"avg_deposit_krw"`
	Lat           float64 `json:"lat"`
	Lng           float64 `json:"lng"`
}

type ListingSummary struct {
	ID               uuid.UUID     `json:"id"`
	UnitID           uuid.UUID     `json:"unit_id"`
	PNU              string        `json:"pnu"`
	DongHo           string        `json:"dong_ho"`
	BuildingName     string        `json:"building_name"`
	RoadAddress      string        `json:"road_address"`
	Eupmyeondong     string        `json:"eupmyeondong"`
	Lat              float64       `json:"lat"`
	Lng              float64       `json:"lng"`
	SourceType       SourceType    `json:"source_type"`
	DealType         DealType      `json:"deal_type"`
	DepositKRW       int64         `json:"deposit_krw"`
	MonthlyRentKRW   int           `json:"monthly_rent_krw"`
	ExclusiveAreaSqm float64       `json:"exclusive_area_sqm"`
	Floor            int           `json:"floor"`
	SafetyGrade      SafetyGrade   `json:"safety_grade"`
	Status           ListingStatus `json:"status"`
	Title            string        `json:"title,omitempty"`
	Description      string        `json:"description,omitempty"`
	AgencyLicenseNo  string        `json:"agency_license_no,omitempty"`
	OwnerName        string        `json:"owner_name,omitempty"`
	DistM            *float64      `json:"dist_m,omitempty"`
}

type ViewportResponse struct {
	Mode     string            `json:"mode"`
	Clusters *[]RegionCluster  `json:"clusters,omitempty"`
	Listings *[]ListingSummary `json:"listings,omitempty"`
	Total    int               `json:"total"`
}

type LatLng struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type RadiusResponse struct {
	Total    int              `json:"total"`
	Center   LatLng           `json:"center"`
	RadiusM  float64          `json:"radius_m"`
	Listings []ListingSummary `json:"listings"`
}

type SafetyReport struct {
	ID                  uuid.UUID   `json:"id"`
	ListingID           uuid.UUID   `json:"listing_id"`
	TotalSeniorDebtKRW  int64       `json:"total_senior_debt_krw"`
	JeonseRatio         float64     `json:"jeonse_ratio"`
	RiskRatio           float64     `json:"risk_ratio"`
	OwnerMatched        bool        `json:"owner_matched"`
	HasSeizureOrTrust   bool        `json:"has_seizure_or_trust"`
	IsIllegalBuilding   bool        `json:"is_illegal_building"`
	HUGEligible         bool        `json:"hug_eligible"`
	HUGMaxDepositKRW    int64       `json:"hug_max_deposit_krw"`
	SafetyGrade         SafetyGrade `json:"safety_grade"`
	SummaryReason       string      `json:"summary_reason"`
	VerifiedAt          time.Time   `json:"verified_at"`
}

type BuildingDetail struct {
	Name                 string `json:"name"`
	BuiltYear            int    `json:"built_year"`
	TotalFloors          int    `json:"total_floors"`
	OfficialPriceKRW     int64  `json:"official_price_krw"`
	AVMEstimatedPriceKRW int64  `json:"avm_estimated_price_krw"`
}

type RealTransaction struct {
	ID               int64    `json:"id"`
	PNU              string   `json:"pnu"`
	DealType         DealType `json:"deal_type"`
	ExclusiveAreaSqm float64  `json:"exclusive_area_sqm"`
	PriceKRW         int64    `json:"price_krw"`
	ContractDate     string   `json:"contract_date"`
}

type ListingDetailResponse struct {
	ListingSummary
	Listing          ListingSummary    `json:"listing"`
	Building         BuildingDetail    `json:"building"`
	SafetyReport     SafetyReport      `json:"safety_report"`
	RealTransactions []RealTransaction `json:"real_transactions"`
}

type CreateListingRequest struct {
	PNU               string     `json:"pnu"`
	DongHo            string     `json:"dong_ho"`
	RoadAddress       string     `json:"road_address"`
	BuildingName      string     `json:"building_name"`
	Sido              string     `json:"sido"`
	Sigungu           string     `json:"sigungu"`
	Eupmyeondong      string     `json:"eupmyeondong"`
	Lat               float64    `json:"lat"`
	Lng               float64    `json:"lng"`
	SourceType        SourceType `json:"source_type"`
	DealType          DealType   `json:"deal_type"`
	DepositKRW        *int64     `json:"deposit_krw"`
	MonthlyRentKRW    int        `json:"monthly_rent_krw"`
	ExclusiveAreaSqm  float64    `json:"exclusive_area_sqm"`
	Floor             int        `json:"floor"`
	Title             string     `json:"title"`
	Description       string     `json:"description"`
	AgencyLicenseNo   string     `json:"agency_license_no"`
	OwnerName         string     `json:"owner_name"`
	SeniorDebtKRW     int64      `json:"senior_debt_krw"`
	AVMEstimatedKRW   int64      `json:"avm_estimated_krw"`
	OfficialPriceKRW  int64      `json:"official_price_krw"`
	IsIllegalBuilding bool       `json:"is_illegal_building"`
	HasSeizureOrTrust bool       `json:"has_seizure_or_trust"`
	OwnerMatched      *bool      `json:"owner_matched"`
}

type CreateListingResponse struct {
	ID                 uuid.UUID     `json:"id"`
	UnitID             uuid.UUID     `json:"unit_id"`
	SourceType         SourceType    `json:"source_type"`
	Status             ListingStatus `json:"status"`
	SafetyGrade        SafetyGrade   `json:"safety_grade"`
	CacheHit           bool          `json:"cache_hit"`
	DedupKey           string        `json:"dedup_key"`
	DeduplicationGroup string        `json:"deduplication_group"`
}

type UpdateListingStatusRequest struct {
	Status ListingStatus `json:"status"`
}

type UpdateListingStatusResponse struct {
	ID                   uuid.UUID     `json:"id"`
	Status               ListingStatus `json:"status"`
	RegistryUnsubscribed bool          `json:"registry_unsubscribed"`
}

type NLSearchRequest struct {
	Query         string `json:"query"`
	UserBudgetKRW int64  `json:"user_budget_krw,omitempty"`
}

type NLParsedQuery struct {
	Region        string  `json:"region"`
	DealType      string  `json:"deal_type"`
	MaxDepositKRW int64   `json:"max_deposit_krw"`
	SafetyOnly    bool    `json:"safety_only"`
	CenterLat     float64 `json:"center_lat"`
	CenterLng     float64 `json:"center_lng"`
	Engine        string  `json:"engine"`
}

type NLSearchResponse struct {
	Parsed  NLParsedQuery    `json:"parsed"`
	Results []ListingSummary `json:"results"`
}

type RegistryChangeWebhookRequest struct {
	PNU               string `json:"pnu"`
	DongHo            string `json:"dong_ho"`
	ChangeType        string `json:"change_type"`
	NewSeniorDebtKRW  int64  `json:"new_senior_debt_krw"`
	HasSeizureOrTrust bool   `json:"has_seizure_or_trust"`
}

type RegistryAlertResult struct {
	UnitID          uuid.UUID   `json:"unit_id"`
	UpdatedListings int         `json:"updated_listings"`
	NewSafetyGrade  SafetyGrade `json:"new_safety_grade"`
	AlertEmitted    bool        `json:"alert_emitted"`
}

type GeoJSONFeature struct {
	Type       string         `json:"type"`
	Geometry   any            `json:"geometry"`
	Properties map[string]any `json:"properties"`
}

type GeoJSONFeatureCollection struct {
	Type     string           `json:"type"`
	Features []GeoJSONFeature `json:"features"`
}

type LoanFeeCalcRequest struct {
	DealType           DealType `json:"deal_type"`
	DepositKRW         *int64   `json:"deposit_krw"`
	MonthlyRentKRW     int64    `json:"monthly_rent_krw"`
	EquityKRW          *int64   `json:"equity_krw"`
	LTVRatio           *float64 `json:"ltv_ratio"`
	AnnualRatePct      *float64 `json:"annual_rate_pct"`
	AnnualInterestRate *float64 `json:"annual_interest_rate"`
	TermYears          int      `json:"term_years"`
}

type LoanFeeCalcResponse struct {
	RequiredLoanKRW             int64   `json:"required_loan_krw"`
	MaxLoanKRW                  int64   `json:"max_loan_krw"`
	LTVPct                      float64 `json:"ltv_pct"`
	MonthlyPaymentKRW           int64   `json:"monthly_payment_krw"`
	MonthlyInterestKRW          int64   `json:"monthly_interest_krw"`
	EstimatedMonthlyInterestKRW int64   `json:"estimated_monthly_interest_krw"`
	BrokerageFeeKRW             int64   `json:"brokerage_fee_krw"`
	BrokerageRatePct            float64 `json:"brokerage_rate_pct"`
}

// RegistryCacheEntry is stored in Redis at registry:pnu:{pnu}:{dongHo} with 24h TTL.
type RegistryCacheEntry struct {
	PNU               string    `json:"pnu"`
	DongHo            string    `json:"dong_ho"`
	SeniorDebtKRW     int64     `json:"senior_debt_krw"`
	HasSeizureOrTrust bool      `json:"has_seizure_or_trust"`
	OwnerMatched      bool      `json:"owner_matched"`
	IsIllegalBuilding bool      `json:"is_illegal_building"`
	OfficialPriceKRW  int64     `json:"official_price_krw"`
	AVMEstimatedKRW   int64     `json:"avm_estimated_krw"`
	CachedAt          time.Time `json:"cached_at"`
}

// ViewportQuery filters viewport searches.
type ViewportQuery struct {
	SWLat      float64
	SWLng      float64
	NELat      float64
	NELng      float64
	Zoom       int
	DealType   *DealType
	MaxDeposit *int64
	SafetyOnly bool
	Region     string
}

// RadiusQuery filters geodesic radius searches.
type RadiusQuery struct {
	Lat        float64
	Lng        float64
	RadiusM    float64
	DealType   *DealType
	MaxDeposit *int64
	SafetyOnly bool
	Region     string
}
